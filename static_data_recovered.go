// Verbatim static strings, DSP curves, and lookup tables extracted directly
// Verbatim DSP curves and lookup tables for Howie Studio.
package main

var jamURL = ""
var siteURL = "https://howiestudio.com/howiestudio/"
var blSite = "https://www.bandlab.com"

var credits = []string{"Howie Studio", "Widemouth Howie Edition"}
var snapNames = []string{"Auto", "Bar", "1/2", "1/4", "1/8", "1/16", "1/4T", "1/8T"}
var arpDivs = []string{"1/4", "1/8", "1/8T", "1/16", "1/16T", "1/32"}
var arpWays = []string{"Off", "Up", "Down", "Up and down", "As played", "Random"}
var divNames = []string{"1/1", "1/2", "1/2T", "1/4.", "1/4", "1/4T", "1/8.", "1/8", "1/8T", "1/16", "1/32"}
var beatOpts = []string{"1/1", "1/2", "1/2T", "1/4.", "1/4", "1/4T", "1/8.", "1/8", "1/8T", "1/16", "1/32"}
var eqTypes = []string{"Bell", "Low shelf", "High shelf", "Low cut", "High cut", "Band", "Notch"}
var endings = []string{"Rings out", "Stops on the bar", "Loops"}
var endingSay = []string{"Echoes and reverb fade out after the last clip.", "Cut dead at the end of the last bar, echoes and all.", "Ends on the bar, and what still rings goes into the start, so it repeats without a gap."}
var fxCats = []string{"CWE rack", "EQ", "Dynamics", "Drive", "Amps", "Modulation", "Delay", "Reverb", "Voice & pitch", "Stereo", "Repair", "Creative", "One knob", "My plugins"}
var scaleNames = []string{"Major", "Minor", "Chromatic", "Major pent.", "Minor pent.", "Blues", "Dorian", "Mixolydian", "Harm. minor", "Custom"}
var presetCats = []string{"Mine", "Vocals: clean", "Vocals: tuned", "Vocals: character", "Vocals: backing", "Guitar", "Bass", "Beats & mix", "Fix it"}
var univerbTypes = []string{"Atrium", "Classroom", "Campus Steps", "Rhythm Chamber", "Innovation Hall", "Dorm Hall", "Union Stairwell", "Women's Institute"}
var micCabNames = []string{"2x12 Standard", "4x12 Groove", "4x12 London 30", "1x10 London", "1x12 London", "4x12 Brit XXL", "2x12 London", "2x12 Squeaky Clean", "4x12 Eddie", "4x10 Vintage", "8x10 Bass King", "1x12 Nico", "2x12 Seattle", "1x12 American"}
var blAmps = []string{"BL-Watt 100", "BLE800", "BLE900A", "BLE900B", "BLE45", "Brit Graphic 120", "Mississippi 5150", "Jazz J120", "Bold 88RA", "Bold 88RB", "Bold 88RC", "Caliber 50 Lead", "Caliber 50 Clean", "Brit 30", "XTC Ch. 1 M1", "XTC Ch. 1 M2", "XTC Ch. 1 Plexi", "XTC Ch. 2 Norm", "XTC Ch. 2 Struct", "XTC Ch. 3 Plexi", "XTC Ch. 3 Norm", "XTC Ch. 3 Struct", "Classic Bassman", "M-Dual Rect Ch1", "M-Dual Rect Ch2", "M-Dual Rect Ch3", "Classic Twin", "Fire Clean", "Fire Dirty"}
var blCabs = []string{"2x12 J-Standard", "4x12 M-Groove", "4x12 UK-C Vintage 30", "1x10 UK-C", "1x12 UK-C", "4x12 Brit XXL", "2x12 UK-C", "2x12 Superclean", "4x12 EVH-BL", "4x10 J-Vintage", "8x10 Bass King", "1x12 J-Alnico", "2x12 Seattle SP", "1x12 American Deluxe"}
var blGCabs = []string{"Twin Cab", "2x12 UK-C", "1x12 T-Deluxe", "1x12 J-Alnico", "2x12 Superclean", "Classic Brit", "Classic American", "8x10 American", "Cali Cab", "Vintage Tweed"}
var blSolo = []string{"Classic Brit", "Cali Cab", "Classic American", "Vintage Tweed"}
var blMics = []string{"Austrian 414", "Electro-V 20", "BL57", "BL87", "BL121"}
var blPlaces = []string{"On Axis", "Off Axis", "Far"}
var blRatio = []string{"4: 1", "8: 1", "12: 1", "20: 1", "All"}
var blCompand = []string{"Broken Speaker", "Subtle Clean", "Dynamic", "Compressed Gater"}
var blShapes = []string{"Lowpass", "Highpass", "Bandpass", "Lowshelf", "Highshelf", "Peaking", "Notch", "Allpass"}
var blBright = []string{"Warm", "Standard", "Modern", "General"}
var blModes = []string{"LPF", "BPF", "HPF", "Notch"}
var blDrums = []string{"909", "nineo", "phonk", "phonk", "jersey", "jersey", "drill", "drill", "plugg", "plug", "hyperpop", "glassk", "reggaeton", "dembow", "dembow", "dembow", "techno", "warehouse", "house", "house", "edm", "house", "trap", "trap", "boom", "boombap", "lo-fi", "lofi", "lofi", "lofi", "hip"}
var blPlayed = []string{"rock organ", "organ", "church", "church", "pipe organ", "church", "rock guitar", "dirtg", "distorted guitar", "dirtg", "overdriven", "dirtg", "power chord", "dirtg", "metal guitar", "dirtg", "muted guitar", "muteg", "mute", "muteg", "electric guitar", "cleang", "jazz guitar", "cleang", "steel guitar", "steel", "acoustic", "steel", "ukulele", "nylon", "sitar", "banjo", "boog bass", "moogy", "moog bass", "moogy", "boog", "sawlead", "moog", "sawlead", "distorted synth", "hyper", "distorted lead", "hyper", "8-bit", "chipl", "8 bit", "chipl", "chip", "chipl", "game", "chipl", "square", "squarel", "supersaw", "superl", "super saw", "superl", "trance", "superl", "edm", "superl", "drill", "drill8", "dirty 808", "dirt8", "distorted 808", "dirt8", "808", "sub8", "sub", "clean8", "wobble", "reese"}
var flKeys = []string{"Z to / and S to ;", "Play the lower octave", "Q to ] and 2 to =", "Play the octave above", "PgDn / PgUp", "Octave down / up", "Ctrl+T", "Letters play notes, or are shortcuts", "F5", "The song", "F6", "Steps, pads or keys", "F7", "Notes (piano roll)", "F8", "Add a track", "F9", "Mixer", "Space", "Play / stop and go back", "Ctrl+Space", "Pause right here", "L", "Go round this part / whole song", "R", "Record / stop recording", "Ctrl+M", "Metronome", "Ctrl+H", "Stop every sound", "S", "Slice at playhead", "E / X", "Effects / mixer", "Click"}
var flQuiet = []string{"wave candy", "db meter", "spectroman", "peak controller", "big clock", "notebook", "zgameeditor", "formula controller", "x-y", "led", "html", "edison", "fruity center", "control surface", "keyboard controller", "send", "envelope controller", "phase plant view"}
var flSounds = []string{"808", "sub8", "sub", "clean8", "reese", "reese", "slap", "slap", "acid", "acid", "303", "acid", "bass", "fatb", "rhodes", "tines", "epiano", "tines", "e-piano", "tines", "e piano", "tines", "wurl", "reeds", "clav", "clav", "organ", "organ", "piano", "piano", "keys", "piano", "keyz", "piano", "music box", "musicb", "celest", "celesta", "glock", "celesta", "kalimba", "kalimba", "marimba", "marimba", "vibra", "vibes", "bell", "bells", "steel drum", "steeld", "harp", "harp", "nylon", "nylon", "acoustic g", "steel", "dist g", "dirtg", "guitar", "cleang", "gtr", "cleang", "banjo", "banjo", "pizz", "pizz", "violin"}

var snapBeats = []float64{0.0, 0.0, 2.0, 1.0, 0.5, 0.25, 0.6666666666666666, 0.3333333333333333}
var arpBeats = []float64{1.0, 0.5, 0.3333333333333333, 0.25, 0.16666666666666666, 0.125}
var divBeats = []float64{4.0, 2.0, 1.3333333333333333, 1.5, 1.0, 0.6666666666666666, 0.75, 0.5, 0.3333333333333333, 0.25, 0.125}
var asBands = []float64{250.0, 400.0, 630.0, 1000.0, 1600.0, 2500.0, 4000.0, 6000.0, 8000.0, 10000.0, 12000.0, 14000.0, 16000.0}
var at76x = []float64{1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0}
var at76fst = []float64{4.28, 1.33, 1.0, 0.65, 0.4, 0.363, 0.315}
var at76slw = []float64{0.887, 1.03, 1.0, 0.94, 0.787, 0.686, 0.549}
var atB = []float64{0.384, 0.712, 2.37, 0.02, 0.614, 0.718, 2.32}
var atG = []float64{0.0943, 1.011, 0.201, 1.006, 0.678, 1.0}
var basX = []float64{-66.0, -60.0, -54.0, -48.0, -42.0, -36.0, -30.0, -24.0, -18.0, -12.0, -6.0, 0.0}
var basY = []float64{0.0, 0.0, 1.103, 1.201, 2.256, 2.711, 5.747, 6.772, 10.634, 12.819, 16.208, 23.316}
var f6x = []float64{-30.0, -27.0, -24.0, -21.0, -18.0, -15.0, -12.0, -9.0, -6.0, -3.0, 0.0, 3.0, 6.0, 9.0, 12.0, 15.0, 18.0, 21.0, 24.0, 27.0, 30.0, 36.0}
var f6o = []float64{0.0028, 0.0052, 0.0099, 0.0195, 0.0377, 0.0669, 0.1163, 0.197, 0.335, 0.56, 0.883, 1.362, 2.07, 3.107, 4.59, 6.75, 9.75, 14.0, 20.0, 28.4, 40.0, 80.0}
