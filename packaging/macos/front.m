// Howie Studio native macOS Cocoa + CoreAudio frontend shell.
// Compiled separately per architecture (-arch arm64 for Apple Silicon, -arch x86_64 for Intel; never universal).
// Spawns Contents/Resources/studio, streams CoreAudio 48 kHz stereo audio over a dedicated pipe,
// and displays the software-rendered HiDPI framebuffer via CoreGraphics.

#import <Cocoa/Cocoa.h>
#import <AudioToolbox/AudioToolbox.h>
#import <CoreGraphics/CoreGraphics.h>
#include <fcntl.h>
#include <limits.h>
#include <pthread.h>
#include <signal.h>
#include <stdatomic.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <unistd.h>

enum {
    MSG_FRAME      = 1,
    MSG_OPEN_DLG   = 2,
    MSG_SAVE_DLG   = 3,
    MSG_QUIT       = 4,
    EV_MOUSE_MOVE  = 10,
    EV_MOUSE_DOWN  = 11,
    EV_MOUSE_UP    = 12,
    EV_SCROLL      = 13,
    EV_KEY_DOWN    = 14,
    EV_KEY_UP      = 15,
    EV_RESIZE      = 16,
    EV_DLG_RESULT  = 17,
};

#define FB_MAX_BYTES (3840 * 2160 * 4)
#define AUDIO_RING_SAMPLES (2048 * 2) // ~42ms stereo ring buffer for low-latency live keys

static int g_toGoFD = -1;
static int g_fromGoFD = -1;
static int g_audioReadFD = -1;
static pid_t g_childPID = -1;
static char g_fbPath[512] = {0};
static uint8_t *g_fbMmap = NULL;

static pthread_mutex_t g_writeMu = PTHREAD_MUTEX_INITIALIZER;
static pthread_mutex_t g_frameMu = PTHREAD_MUTEX_INITIALIZER;
static uint8_t *g_dispBuf = NULL;
static size_t g_dispCap = 0;
static uint32_t g_dispW = 0, g_dispH = 0;

// Lock-free SPSC ring buffer for CoreAudio
static float g_ring[AUDIO_RING_SAMPLES];
static _Atomic uint32_t g_ringWrite = 0;
static _Atomic uint32_t g_ringRead = 0;
static _Atomic int g_running = 1;
static AudioUnit g_audioUnit = NULL;

static int writeAll(int fd, const void *buf, size_t n) {
    const uint8_t *p = (const uint8_t *)buf;
    while (n > 0) {
        ssize_t w = write(fd, p, n);
        if (w <= 0) return -1;
        p += w;
        n -= (size_t)w;
    }
    return 0;
}

static int readAll(int fd, void *buf, size_t n) {
    uint8_t *p = (uint8_t *)buf;
    while (n > 0) {
        ssize_t r = read(fd, p, n);
        if (r <= 0) return -1;
        p += r;
        n -= (size_t)r;
    }
    return 0;
}

static void sendPacket(const void *buf, size_t n) {
    pthread_mutex_lock(&g_writeMu);
    if (g_toGoFD >= 0) {
        writeAll(g_toGoFD, buf, n);
    }
    pthread_mutex_unlock(&g_writeMu);
}

static uint8_t extractMods(NSEventModifierFlags flags) {
    uint8_t m = 0;
    if (flags & NSEventModifierFlagShift)   m |= 1;
    if (flags & NSEventModifierFlagCommand) m |= 2;
    if (flags & NSEventModifierFlagControl) m |= 2;
    if (flags & NSEventModifierFlagOption)  m |= 4;
    return m;
}

static NSString *normalizeKey(NSEvent *ev) {
    switch (ev.keyCode) {
        case 49: return @"space";
        case 36: case 76: return @"enter";
        case 53: return @"escape";
        case 51: return @"backspace";
        case 117: return @"delete";
        case 122: return @"f1";
        case 123: return @"left";
        case 124: return @"right";
        case 125: return @"down";
        case 126: return @"up";
    }
    NSString *chars = [ev.charactersIgnoringModifiers lowercaseString];
    if (chars.length == 1) {
        unichar ch = [chars characterAtIndex:0];
        if ((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')) {
            return chars;
        }
    }
    return @"";
}

// Dedicated thread reading stereo float32 PCM from Go audio pipe into CoreAudio ring buffer
static void *audioReaderThread(void *arg) {
    (void)arg;
    float tmp[512];
    while (atomic_load(&g_running) && g_audioReadFD >= 0) {
        if (readAll(g_audioReadFD, tmp, sizeof(tmp)) != 0) {
            break;
        }
        for (int i = 0; i < 512; i++) {
            uint32_t w = atomic_load_explicit(&g_ringWrite, memory_order_relaxed);
            uint32_t next = (w + 1) % AUDIO_RING_SAMPLES;
            int spin = 0;
            while (next == atomic_load_explicit(&g_ringRead, memory_order_acquire) &&
                   atomic_load(&g_running) && spin < 200) {
                usleep(500);
                spin++;
            }
            if (!atomic_load(&g_running)) return NULL;
            if (next == atomic_load_explicit(&g_ringRead, memory_order_acquire)) {
                // Output device stalled or absent; drop cleanly instead of corrupting indices
                continue;
            }
            g_ring[w] = tmp[i];
            atomic_store_explicit(&g_ringWrite, next, memory_order_release);
        }
    }
    return NULL;
}

static OSStatus coreAudioCallback(void *inRefCon,
                                  AudioUnitRenderActionFlags *ioActionFlags,
                                  const AudioTimeStamp *inTimeStamp,
                                  UInt32 inBusNumber,
                                  UInt32 inNumberFrames,
                                  AudioBufferList *ioData) {
    (void)inRefCon; (void)ioActionFlags; (void)inTimeStamp; (void)inBusNumber;
    if (!ioData || ioData->mNumberBuffers == 0) return noErr;
    float *out = (float *)ioData->mBuffers[0].mData;
    UInt32 samples = inNumberFrames * 2;
    uint32_t r = atomic_load_explicit(&g_ringRead, memory_order_relaxed);
    uint32_t w = atomic_load_explicit(&g_ringWrite, memory_order_acquire);
    for (UInt32 i = 0; i < samples; i++) {
        if (r != w) {
            out[i] = g_ring[r];
            r = (r + 1) % AUDIO_RING_SAMPLES;
        } else {
            out[i] = 0.0f;
        }
    }
    atomic_store_explicit(&g_ringRead, r, memory_order_release);
    return noErr;
}

static void startCoreAudio(void) {
    AudioComponentDescription desc = {0};
    desc.componentType = kAudioUnitType_Output;
    desc.componentSubType = kAudioUnitSubType_DefaultOutput;
    desc.componentManufacturer = kAudioUnitManufacturer_Apple;
    AudioComponent comp = AudioComponentFindNext(NULL, &desc);
    if (!comp) return;
    if (AudioComponentInstanceNew(comp, &g_audioUnit) != noErr) return;

    AudioStreamBasicDescription asbd = {0};
    asbd.mSampleRate = 48000.0;
    asbd.mFormatID = kAudioFormatLinearPCM;
    asbd.mFormatFlags = kAudioFormatFlagIsFloat | kAudioFormatFlagIsPacked;
    asbd.mBytesPerPacket = 8;
    asbd.mFramesPerPacket = 1;
    asbd.mBytesPerFrame = 8;
    asbd.mChannelsPerFrame = 2;
    asbd.mBitsPerChannel = 32;
    AudioUnitSetProperty(g_audioUnit, kAudioUnitProperty_StreamFormat,
                         kAudioUnitScope_Input, 0, &asbd, sizeof(asbd));

    AURenderCallbackStruct cb = {0};
    cb.inputProc = coreAudioCallback;
    AudioUnitSetProperty(g_audioUnit, kAudioUnitProperty_SetRenderCallback,
                         kAudioUnitScope_Input, 0, &cb, sizeof(cb));

    if (AudioUnitInitialize(g_audioUnit) == noErr) {
        AudioOutputUnitStart(g_audioUnit);
    }
}

@interface HowieView : NSView
@end

@implementation HowieView {
    NSTrackingArea *_track;
}

- (BOOL)acceptsFirstResponder { return YES; }
- (BOOL)isOpaque { return YES; }

- (void)updateTrackingAreas {
    [super updateTrackingAreas];
    if (_track) [self removeTrackingArea:_track];
    _track = [[NSTrackingArea alloc] initWithRect:self.bounds
                                          options:(NSTrackingMouseMoved | NSTrackingActiveInKeyWindow | NSTrackingInVisibleRect)
                                            owner:self
                                         userInfo:nil];
    [self addTrackingArea:_track];
}

- (void)sendResize {
    CGFloat sc = self.window.backingScaleFactor;
    if (sc <= 0) sc = 1.0;
    NSRect b = self.bounds;
    uint32_t pw = (uint32_t)(b.size.width * sc + 0.5);
    uint32_t ph = (uint32_t)(b.size.height * sc + 0.5);
    if (pw < 1 || ph < 1) return;
    if ((size_t)pw * ph * 4 > FB_MAX_BYTES) {
        sc = 1.0;
        pw = (uint32_t)b.size.width;
        ph = (uint32_t)b.size.height;
    }
    uint8_t pkt[13];
    pkt[0] = EV_RESIZE;
    memcpy(pkt + 1, &pw, 4);
    memcpy(pkt + 5, &ph, 4);
    float fsc = (float)sc;
    memcpy(pkt + 9, &fsc, 4);
    sendPacket(pkt, sizeof(pkt));
}

- (void)setFrameSize:(NSSize)newSize {
    [super setFrameSize:newSize];
    [self sendResize];
}

- (void)drawRect:(NSRect)dirtyRect {
    (void)dirtyRect;
    pthread_mutex_lock(&g_frameMu);
    if (!g_dispBuf || g_dispW == 0 || g_dispH == 0) {
        pthread_mutex_unlock(&g_frameMu);
        [[NSColor colorWithSRGBRed:0.08 green:0.09 blue:0.12 alpha:1.0] setFill];
        NSRectFill(self.bounds);
        return;
    }
    uint32_t w = g_dispW, h = g_dispH;
    size_t sz = (size_t)w * h * 4;
    NSData *copy = [NSData dataWithBytes:g_dispBuf length:sz];
    pthread_mutex_unlock(&g_frameMu);

    CGColorSpaceRef cs = CGColorSpaceCreateDeviceRGB();
    CGDataProviderRef prov = CGDataProviderCreateWithCFData((__bridge CFDataRef)copy);
    CGBitmapInfo bmi = (CGBitmapInfo)kCGBitmapByteOrder32Little | (CGBitmapInfo)kCGImageAlphaNoneSkipFirst;
    CGImageRef img = CGImageCreate(w, h, 8, 32, w * 4, cs,
                                   bmi, prov, NULL, false, kCGRenderingIntentDefault);
    if (img) {
        CGContextRef ctx = [[NSGraphicsContext currentContext] CGContext];
        CGContextSetInterpolationQuality(ctx, kCGInterpolationNone);
        CGContextDrawImage(ctx, self.bounds, img);
        CGImageRelease(img);
    }
    CGDataProviderRelease(prov);
    CGColorSpaceRelease(cs);
}

- (NSPoint)logicalPoint:(NSEvent *)ev {
    NSPoint p = [self convertPoint:ev.locationInWindow fromView:nil];
    return NSMakePoint(p.x, self.bounds.size.height - p.y);
}

- (void)mouseMoved:(NSEvent *)ev {
    NSPoint p = [self logicalPoint:ev];
    uint8_t pkt[9];
    pkt[0] = EV_MOUSE_MOVE;
    float fx = (float)p.x, fy = (float)p.y;
    memcpy(pkt + 1, &fx, 4);
    memcpy(pkt + 5, &fy, 4);
    sendPacket(pkt, sizeof(pkt));
}
- (void)mouseDragged:(NSEvent *)ev { [self mouseMoved:ev]; }
- (void)rightMouseDragged:(NSEvent *)ev { [self mouseMoved:ev]; }

- (void)sendMouse:(uint8_t)tag btn:(uint8_t)btn ev:(NSEvent *)ev {
    NSPoint p = [self logicalPoint:ev];
    uint8_t pkt[11];
    pkt[0] = tag;
    float fx = (float)p.x, fy = (float)p.y;
    memcpy(pkt + 1, &fx, 4);
    memcpy(pkt + 5, &fy, 4);
    pkt[9] = btn;
    pkt[10] = extractMods(ev.modifierFlags);
    sendPacket(pkt, sizeof(pkt));
}

- (void)mouseDown:(NSEvent *)ev      { [self sendMouse:EV_MOUSE_DOWN btn:1 ev:ev]; }
- (void)mouseUp:(NSEvent *)ev        { [self sendMouse:EV_MOUSE_UP   btn:1 ev:ev]; }
- (void)rightMouseDown:(NSEvent *)ev { [self sendMouse:EV_MOUSE_DOWN btn:2 ev:ev]; }
- (void)rightMouseUp:(NSEvent *)ev   { [self sendMouse:EV_MOUSE_UP   btn:2 ev:ev]; }

- (void)scrollWheel:(NSEvent *)ev {
    uint8_t pkt[9];
    pkt[0] = EV_SCROLL;
    float dx = (float)ev.scrollingDeltaX;
    float dy = (float)ev.scrollingDeltaY;
    if (ev.hasPreciseScrollingDeltas) {
        dx *= 0.1f;
        dy *= 0.1f;
    }
    memcpy(pkt + 1, &dx, 4);
    memcpy(pkt + 5, &dy, 4);
    sendPacket(pkt, sizeof(pkt));
}

- (void)sendKey:(uint8_t)tag ev:(NSEvent *)ev {
    NSString *k = normalizeKey(ev);
    if (k.length == 0) return;
    const char *utf = k.UTF8String;
    uint16_t len = (uint16_t)strlen(utf);
    uint8_t pkt[64];
    if (len + 4 > sizeof(pkt)) return;
    pkt[0] = tag;
    pkt[1] = extractMods(ev.modifierFlags);
    memcpy(pkt + 2, &len, 2);
    memcpy(pkt + 4, utf, len);
    sendPacket(pkt, 4 + len);
}

- (BOOL)performKeyEquivalent:(NSEvent *)ev {
    NSEventModifierFlags m = ev.modifierFlags & NSEventModifierFlagDeviceIndependentFlagsMask;
    if (m & NSEventModifierFlagCommand) {
        NSString *ch = [ev.charactersIgnoringModifiers lowercaseString];
        if ([ch isEqualToString:@"s"] || [ch isEqualToString:@"o"] || [ch isEqualToString:@"e"]) {
            [self sendKey:EV_KEY_DOWN ev:ev];
            return YES;
        }
    }
    return [super performKeyEquivalent:ev];
}

- (void)keyDown:(NSEvent *)ev {
    if (ev.isARepeat) return;
    [self sendKey:EV_KEY_DOWN ev:ev];
}
- (void)keyUp:(NSEvent *)ev {
    [self sendKey:EV_KEY_UP ev:ev];
}
@end

static HowieView *g_view = nil;
static NSWindow *g_window = nil;

static void sendDialogReply(BOOL ok, NSString *path) {
    const char *utf = (ok && path) ? path.UTF8String : "";
    uint16_t len = (uint16_t)strlen(utf);
    uint8_t *pkt = (uint8_t *)malloc(4 + len);
    pkt[0] = EV_DLG_RESULT;
    pkt[1] = ok ? 1 : 0;
    memcpy(pkt + 2, &len, 2);
    if (len > 0) memcpy(pkt + 4, utf, len);
    sendPacket(pkt, 4 + len);
    free(pkt);
}

static void *controlReaderThread(void *arg) {
    (void)arg;
    while (atomic_load(&g_running) && g_fromGoFD >= 0) {
        uint8_t tag = 0;
        if (readAll(g_fromGoFD, &tag, 1) != 0) break;
        if (tag == MSG_FRAME) {
            uint8_t hdr[12];
            if (readAll(g_fromGoFD, hdr, 12) != 0) break;
            uint32_t w = 0, h = 0;
            memcpy(&w, hdr, 4);
            memcpy(&h, hdr + 4, 4);
            size_t sz = (size_t)w * h * 4;
            if (sz > 0 && sz <= FB_MAX_BYTES && g_fbMmap) {
                pthread_mutex_lock(&g_frameMu);
                if (sz > g_dispCap) {
                    free(g_dispBuf);
                    g_dispBuf = (uint8_t *)malloc(sz);
                    g_dispCap = sz;
                }
                if (g_dispBuf) {
                    memcpy(g_dispBuf, g_fbMmap, sz);
                    g_dispW = w;
                    g_dispH = h;
                }
                pthread_mutex_unlock(&g_frameMu);
                dispatch_async(dispatch_get_main_queue(), ^{
                    [g_view setNeedsDisplay:YES];
                });
            }
        } else if (tag == MSG_OPEN_DLG) {
            uint16_t tlen = 0, elen = 0;
            if (readAll(g_fromGoFD, &tlen, 2) != 0) break;
            char *tbuf = calloc(1, tlen + 1);
            if (tlen > 0 && readAll(g_fromGoFD, tbuf, tlen) != 0) { free(tbuf); break; }
            if (readAll(g_fromGoFD, &elen, 2) != 0) { free(tbuf); break; }
            char *ebuf = calloc(1, elen + 1);
            if (elen > 0 && readAll(g_fromGoFD, ebuf, elen) != 0) { free(tbuf); free(ebuf); break; }
            NSString *title = [NSString stringWithUTF8String:tbuf];
            free(tbuf); free(ebuf);
            dispatch_async(dispatch_get_main_queue(), ^{
                NSOpenPanel *panel = [NSOpenPanel openPanel];
                panel.title = title;
                panel.canChooseFiles = YES;
                panel.canChooseDirectories = NO;
                NSModalResponse r = [panel runModal];
                sendDialogReply(r == NSModalResponseOK, panel.URL.path);
            });
        } else if (tag == MSG_SAVE_DLG) {
            uint16_t tlen = 0, dlen = 0, elen = 0;
            if (readAll(g_fromGoFD, &tlen, 2) != 0) break;
            char *tbuf = calloc(1, tlen + 1);
            if (tlen > 0 && readAll(g_fromGoFD, tbuf, tlen) != 0) { free(tbuf); break; }
            if (readAll(g_fromGoFD, &dlen, 2) != 0) { free(tbuf); break; }
            char *dbuf = calloc(1, dlen + 1);
            if (dlen > 0 && readAll(g_fromGoFD, dbuf, dlen) != 0) { free(tbuf); free(dbuf); break; }
            if (readAll(g_fromGoFD, &elen, 2) != 0) { free(tbuf); free(dbuf); break; }
            char *ebuf = calloc(1, elen + 1);
            if (elen > 0 && readAll(g_fromGoFD, ebuf, elen) != 0) { free(tbuf); free(dbuf); free(ebuf); break; }
            NSString *title = [NSString stringWithUTF8String:tbuf];
            NSString *defName = [NSString stringWithUTF8String:dbuf];
            free(tbuf); free(dbuf); free(ebuf);
            dispatch_async(dispatch_get_main_queue(), ^{
                NSSavePanel *panel = [NSSavePanel savePanel];
                panel.title = title;
                panel.nameFieldStringValue = defName;
                NSModalResponse r = [panel runModal];
                sendDialogReply(r == NSModalResponseOK, panel.URL.path);
            });
        } else if (tag == MSG_QUIT) {
            break;
        }
    }
    dispatch_async(dispatch_get_main_queue(), ^{
        [NSApp terminate:nil];
    });
    return NULL;
}

@interface HowieAppDelegate : NSObject <NSApplicationDelegate, NSWindowDelegate>
@end

@implementation HowieAppDelegate
- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)sender {
    (void)sender;
    return YES;
}
- (void)windowDidChangeBackingProperties:(NSNotification *)notification {
    (void)notification;
    [g_view sendResize];
}
- (void)applicationWillTerminate:(NSNotification *)notification {
    (void)notification;
    atomic_store(&g_running, 0);
    uint8_t q = MSG_QUIT;
    sendPacket(&q, 1);
    if (g_audioUnit) {
        AudioOutputUnitStop(g_audioUnit);
        AudioComponentInstanceDispose(g_audioUnit);
        g_audioUnit = NULL;
    }
    if (g_toGoFD >= 0) { close(g_toGoFD); g_toGoFD = -1; }
    if (g_fromGoFD >= 0) { close(g_fromGoFD); g_fromGoFD = -1; }
    if (g_audioReadFD >= 0) { close(g_audioReadFD); g_audioReadFD = -1; }
    if (g_childPID > 0) {
        usleep(80000);
        kill(g_childPID, SIGTERM);
        waitpid(g_childPID, NULL, WNOHANG);
    }
    if (g_fbPath[0]) unlink(g_fbPath);
}
@end

int main(int argc, const char *argv[]) {
    @autoreleasepool {
        signal(SIGPIPE, SIG_IGN);

        // Locate Contents/Resources/studio inside our .app bundle BEFORE fork()
        NSString *studioPath = [[NSBundle mainBundle] pathForResource:@"studio" ofType:nil];
        if (!studioPath) {
            NSString *exeDir = [[[NSString stringWithUTF8String:argv[0]] stringByDeletingLastPathComponent] stringByDeletingLastPathComponent];
            studioPath = [exeDir stringByAppendingPathComponent:@"Resources/studio"];
        }
        char studioPathBuf[PATH_MAX];
        if (!studioPath || strlcpy(studioPathBuf, studioPath.UTF8String, sizeof(studioPathBuf)) >= sizeof(studioPathBuf)) {
            fprintf(stderr, "Howie Studio: could not locate studio helper binary\n");
            return 1;
        }
        if (access(studioPathBuf, X_OK) != 0) {
            fprintf(stderr, "Howie Studio: studio helper not executable at %s\n", studioPathBuf);
            return 1;
        }

        // Create shared mmap framebuffer file
        const char *tmp = getenv("TMPDIR");
        if (!tmp || !tmp[0]) tmp = "/tmp";
        snprintf(g_fbPath, sizeof(g_fbPath), "%s/howie_fb_%d.raw", tmp, (int)getpid());
        int fbFD = open(g_fbPath, O_RDWR | O_CREAT | O_TRUNC, 0600);
        if (fbFD < 0 || ftruncate(fbFD, FB_MAX_BYTES) != 0) {
            fprintf(stderr, "Howie Studio: failed to allocate framebuffer\n");
            return 1;
        }
        g_fbMmap = (uint8_t *)mmap(NULL, FB_MAX_BYTES, PROT_READ | PROT_WRITE, MAP_SHARED, fbFD, 0);
        close(fbFD);
        if (g_fbMmap == MAP_FAILED) {
            unlink(g_fbPath);
            return 1;
        }

        int pIn[2], pOut[2], pAudio[2];
        if (pipe(pIn) != 0 || pipe(pOut) != 0 || pipe(pAudio) != 0) {
            unlink(g_fbPath);
            return 1;
        }

        // Prepare argv and env BEFORE fork() so child calls ONLY async-signal-safe POSIX functions
        // (avoids macOS objc_initializeAfterForkError crashes in Objective-C apps).
        char **cargs = (char **)calloc((size_t)argc + 1, sizeof(char *));
        if (!cargs) {
            unlink(g_fbPath);
            return 1;
        }
        cargs[0] = studioPathBuf;
        for (int i = 1; i < argc; i++) cargs[i] = (char *)argv[i];
        setenv("HOWIE_FB_PATH", g_fbPath, 1);
        setenv("HOWIE_AUDIO_FD", "3", 1);

        pid_t pid = fork();
        if (pid < 0) {
            free(cargs);
            unlink(g_fbPath);
            return 1;
        }
        if (pid == 0) {
            // Move desired pipe ends to fd >= 10 first so closing originals can never close 0, 1, or 3.
            int inFD  = fcntl(pIn[0],    F_DUPFD, 10);
            int outFD = fcntl(pOut[1],   F_DUPFD, 10);
            int audFD = fcntl(pAudio[1], F_DUPFD, 10);
            close(pIn[0]); close(pIn[1]);
            close(pOut[0]); close(pOut[1]);
            close(pAudio[0]); close(pAudio[1]);
            if (inFD < 0 || outFD < 0 || audFD < 0) _exit(126);
            dup2(inFD, STDIN_FILENO);
            dup2(outFD, STDOUT_FILENO);
            dup2(audFD, 3);
            close(inFD); close(outFD); close(audFD);
            execv(studioPathBuf, cargs);
            _exit(127);
        }
        free(cargs);
        g_childPID = pid;
        close(pIn[0]);
        close(pOut[1]);
        close(pAudio[1]);
        g_toGoFD = pIn[1];
        g_fromGoFD = pOut[0];
        g_audioReadFD = pAudio[0];

        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];

        // Standard macOS App menu with Cmd+Q
        NSMenu *menubar = [[NSMenu alloc] init];
        NSMenuItem *appItem = [[NSMenuItem alloc] init];
        [menubar addItem:appItem];
        NSMenu *appMenu = [[NSMenu alloc] init];
        [appMenu addItemWithTitle:@"Quit Howie Studio"
                           action:@selector(terminate:)
                    keyEquivalent:@"q"];
        appItem.submenu = appMenu;
        NSApp.mainMenu = menubar;

        HowieAppDelegate *del = [[HowieAppDelegate alloc] init];
        NSApp.delegate = del;

        NSRect frame = NSMakeRect(0, 0, 1280, 800);
        NSWindowStyleMask style = NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                                  NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable;
        g_window = [[NSWindow alloc] initWithContentRect:frame
                                               styleMask:style
                                                 backing:NSBackingStoreBuffered
                                                   defer:NO];
        g_window.title = @"Howie Studio 2.1";
        g_window.minSize = NSMakeSize(960, 620);
        g_window.delegate = del;
        [g_window center];

        g_view = [[HowieView alloc] initWithFrame:frame];
        g_window.contentView = g_view;
        [g_window makeFirstResponder:g_view];
        [g_window makeKeyAndOrderFront:nil];
        [NSApp activateIgnoringOtherApps:YES];

        // Start CoreAudio & reader threads
        startCoreAudio();
        pthread_t thCtrl, thAudio;
        pthread_create(&thCtrl, NULL, controlReaderThread, NULL);
        pthread_detach(thCtrl);
        pthread_create(&thAudio, NULL, audioReaderThread, NULL);
        pthread_detach(thAudio);

        [g_view sendResize];
        [NSApp run];
    }
    return 0;
}
