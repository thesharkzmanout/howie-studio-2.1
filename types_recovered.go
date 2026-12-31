// Recovered from Howie Studio (howiestudio/types_recovered.go)
// Platforms: darwin, linux, windows
package main

import (
	"encoding/json"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

// main.CKnob (size: 48 bytes, platforms: darwin, linux, windows)
type CKnob struct {
	Name string // +0x0
	Def float64 // +0x10
	Maps []KnobMap // +0x18
}

// main.Duck (size: 48 bytes, platforms: darwin, linux, windows)
type Duck struct {
	From int // +0x0
	Amt float64 // +0x8
	Rel float64 // +0x10
	Att float64 // +0x18
	Trig float64 // +0x20
	Low bool `json:",omitempty"` // +0x28
}

// main.FX (size: 16 bytes, platforms: darwin, linux, windows)
type FX interface {
	Run([]float32, []float32, []float64, *FxCtx)
}

// main.FxCtx (size: 112 bytes, platforms: darwin, linux, windows)
type FxCtx struct {
	BPM float64 // +0x0
	Pos float64 // +0x8
	Playing bool // +0x10
	SL []float32 // +0x18
	SR []float32 // +0x30
	Key int // +0x48
	Scale int // +0x50
	Sig int // +0x58
	Src func(int) *Src // +0x60
	Live bool // +0x68
	Mon bool // +0x69
}

// main.FxState (size: 64 bytes, platforms: darwin, linux, windows)
type FxState struct {
	Type string // +0x0
	Off bool `json:",omitempty"` // +0x10
	Mix float64 // +0x18
	P map[string]float64 // +0x20
	Look string `json:",omitempty"` // +0x28
	Plug *PlugRef `json:",omitempty"` // +0x38
}

// main.ImportOpts (size: 4 bytes, platforms: darwin, linux, windows)
type ImportOpts struct {
	Levels bool // +0x0
	Effects bool // +0x1
	Tempo bool // +0x2
	Exact bool // +0x3
}

// main.ImportReport (size: 32 bytes, platforms: darwin, linux, windows)
type ImportReport struct {
	Notes []string // +0x0
	NoPads bool // +0x18
}

// main.ImportSet (size: 200 bytes, platforms: darwin, linux, windows)
type ImportSet struct {
	Name string // +0x0
	Audio []string // +0x10
	JSON []uint8 // +0x28
	Tmp string // +0x40
	Skip []string // +0x50
	FL []uint8 // +0x68
	Dir string // +0x80
	Exact bool // +0x90
	ID string // +0x98
	Mod time.Time // +0xa8
	Lost int // +0xc0
}

// main.Input (size: 144 bytes, platforms: darwin, linux, windows)
type Input struct {
	MX float64 // +0x0
	MY float64 // +0x8
	Down [3]bool // +0x10
	Hit [3]bool // +0x13
	Up [3]bool // +0x16
	Dbl bool // +0x19
	Wheel float64 // +0x20
	HWheel float64 // +0x28
	Tall float64 // +0x30
	Shift bool // +0x38
	Ctrl bool // +0x39
	Alt bool // +0x3a
	Keys []int // +0x40
	Text []int32 // +0x58
	Drop []string // +0x70
	Over bool // +0x88
}

// main.KnobMap (size: 40 bytes, platforms: darwin, linux, windows)
type KnobMap struct {
	Slot int // +0x0
	Param string // +0x8
	Lo float64 // +0x18
	Hi float64 // +0x20
}

// main.MI (size: 48 bytes, platforms: darwin, linux, windows)
type MI struct {
	S string // +0x0
	K string // +0x10
	On bool // +0x20
	Dis bool // +0x21
	Sep bool // +0x22
	Head bool // +0x23
	F func() // +0x28
}

// main.Marker (size: 24 bytes, platforms: darwin, linux, windows)
type Marker struct {
	T float64 // +0x0
	N string // +0x8
}

// main.Master (size: 120 bytes, platforms: darwin, linux, windows)
type Master struct {
	On bool // +0x0
	Style int // +0x8
	Intensity float64 // +0x10
	Low float64 // +0x18
	Mid float64 // +0x20
	High float64 // +0x28
	Width float64 // +0x30
	Loud float64 // +0x38
	Match []float64 `json:",omitempty"` // +0x40
	MatchAmt float64 // +0x58
	MatchName string // +0x60
	moves bool // +0x70
}

// main.Note (size: 40 bytes, platforms: darwin, linux, windows)
type Note struct {
	T float64 // +0x0
	D float64 // +0x8
	P int // +0x10
	V int // +0x18
	S bool `json:",omitempty"` // +0x20
	sel bool // +0x21
}

// main.Pad (size: 136 bytes, platforms: darwin, linux, windows)
type Pad struct {
	Src int // +0x0
	Name string // +0x8
	Color int // +0x18
	Vol float64 // +0x20
	Pan float64 // +0x28
	Pitch float64 // +0x30
	Fine float64 // +0x38
	Atk float64 // +0x40
	Rel float64 // +0x48
	Tone float64 // +0x50
	A float64 // +0x58
	B float64 // +0x60
	Mode int // +0x68
	Group int // +0x70
	Rev bool // +0x78
	Root int `json:",omitempty"` // +0x80
}

// main.Pt (size: 16 bytes, platforms: darwin, linux, windows)
type Pt struct {
	T float64 // +0x0
	V float64 // +0x8
}

// main.Settings (size: 408 bytes, platforms: darwin, linux, windows)
type Settings struct {
	Scale float64 // +0x0
	Out string // +0x8
	In string // +0x18
	Asio string `json:",omitempty"` // +0x28
	AsioBuf int `json:",omitempty"` // +0x38
	AsioRate int `json:",omitempty"` // +0x40
	MacBuf int `json:",omitempty"` // +0x48
	AsioIn int `json:",omitempty"` // +0x50
	Buffer int // +0x58
	RecOff float64 // +0x60
	Recent []string // +0x68
	CountIn bool // +0x80
	TwoBars bool // +0x81
	MetVol float64 // +0x88
	Seen bool // +0x90
	Light bool // +0x91
	Theme string // +0x98
	PicK float64 // +0xa8
	PicPix bool // +0xb0
	PicTone int // +0xb8
	Wave float64 // +0xc0
	PlugDirs []string `json:",omitempty"` // +0xc8
	NoHello bool // +0xe0
	HowieCur bool // +0xe1
	LibVol float64 // +0xe8
	MicAt int64 `json:",omitempty"` // +0xf0
	NoScan bool // +0xf8
	Build int `json:",omitempty"` // +0x100
	Exe string `json:",omitempty"` // +0x108
	UpdAsk int64 `json:",omitempty"` // +0x118
	Back string `json:",omitempty"` // +0x120
	Albums map[string]string `json:",omitempty"` // +0x130
	RollSmart bool `json:",omitempty"` // +0x138
	PickMany bool `json:",omitempty"` // +0x139
	BigPC bool `json:",omitempty"` // +0x13a
	NoFollow bool `json:",omitempty"` // +0x13b
	NoAuto bool `json:",omitempty"` // +0x13c
	Who string `json:",omitempty"` // +0x140
	TuneVis bool `json:",omitempty"` // +0x150
	VidBy string `json:",omitempty"` // +0x158
	VidSet bool `json:",omitempty"` // +0x168
	Jams map[string]string `json:",omitempty"` // +0x170
	JamSend bool // +0x178
	SampOff int `json:",omitempty"` // +0x180
	SampChop int `json:",omitempty"` // +0x188
	FLWay bool `json:",omitempty"` // +0x190
	BpmGrid bool `json:",omitempty"` // +0x191
}

// main.Take (size: 16 bytes, platforms: darwin, linux, windows)
type Take struct {
	Src int // +0x0
	Off float64 // +0x8
}

// main.act (size: 40 bytes, platforms: darwin, linux, windows)
type act struct {
	n string // +0x0
	ic string // +0x10
	f func() // +0x20
}

// main.aheadMark (size: 16 bytes, platforms: darwin, linux, windows)
type aheadMark struct {
	at int64 // +0x0
	pos int64 // +0x8
}

// main.artKey (size: 48 bytes, platforms: darwin, linux, windows)
type artKey struct {
	path string // +0x0
	t int64 // +0x10
	px int // +0x18
	r int // +0x20
	th bool // +0x28
	own bool // +0x29
}

// main.artT (size: 16 bytes, platforms: darwin, linux, windows)
type artT struct {
	q *scaled // +0x0
	used int // +0x8
}

// main.asMade (size: 72 bytes, platforms: darwin, linux, windows)
type asMade struct {
	l []float32 // +0x0
	r []float32 // +0x18
	cuts []int // +0x30
}

// main.asPlan (size: 40 bytes, platforms: darwin, linux, windows)
type asPlan struct {
	do int // +0x0
	chop int // +0x8
	most int // +0x10
	shift float64 // +0x18
	rate float64 // +0x20
}

// main.asUI (size: 120 bytes, platforms: darwin, linux, windows)
type asUI struct {
	l []float32 // +0x0
	r []float32 // +0x18
	name string // +0x30
	h *asHeard // +0x40
	pk *peaks // +0x48
	gain float64 // +0x50
	voice bool // +0x58
	where int // +0x60
	most int // +0x68
	put func(*asMade, *asHeard, asPlan) // +0x70
}

// main.autoGroup (size: 48 bytes, platforms: darwin, linux, windows)
type autoGroup struct {
	s *Slot // +0x0
	name string // +0x8
	it []target // +0x18
}

// main.blBody (size: 40 bytes, platforms: darwin, linux, windows)
type blBody struct {
	path string // +0x0
	data []uint8 // +0x10
}

// main.blPt (size: 24 bytes, platforms: darwin, linux, windows)
type blPt struct {
	t float64 // +0x0
	v any // +0x8
}

// main.blSeen (size: 40 bytes, platforms: darwin, linux, windows)
type blSeen struct {
	File string // +0x0
	Mod time.Time // +0x10
}

// main.blSong (size: 136 bytes, platforms: darwin, linux, windows)
type blSong struct {
	ID string // +0x0
	Name string // +0x10
	By string // +0x20
	Mod time.Time // +0x30
	on bool // +0x48
	st int // +0x50
	note string // +0x58
	p float64 // +0x68
	file string // +0x70
	newer bool // +0x80
}

// main.blk (size: 16 bytes, platforms: darwin, linux, windows)
type blk struct {
	x float64 // +0x0
	k int // +0x8
}

// main.box (size: 112 bytes, platforms: darwin, linux, windows)
type box struct {
	c *Clip // +0x0
	i int // +0x8
	x float64 // +0x10
	y float64 // +0x18
	w float64 // +0x20
	ghost bool // +0x28
	rep bool // +0x29
	n Note // +0x30
	on bool // +0x58
	cx float64 // +0x60
	cw float64 // +0x68
}

// main.builder (size: 136 bytes, platforms: darwin, linux, windows)
type builder struct {
	id string // +0x0
	name string // +0x10
	desc string // +0x20
	chain []FxState // +0x30
	defs []float64 // +0x48
	knob []CKnob // +0x60
	sel int // +0x78
	sy float64 // +0x80
}

// main.c (size: 16 bytes, platforms: darwin, linux, windows)
type c struct {
	at int // +0x0
	v float64 // +0x8
}

// main.cable (size: 40 bytes, platforms: darwin, linux, windows)
type cable struct {
	from int // +0x0
	on bool // +0x8
	x0 float64 // +0x10
	y0 float64 // +0x18
	over int // +0x20
}

// main.cand (size: 24 bytes, platforms: darwin, linux, windows)
type cand struct {
	m float64 // +0x0
	cost float64 // +0x8
	from int // +0x10
}

// main.carried (size: 80 bytes, platforms: darwin, linux, windows)
type carried struct {
	list string // +0x0
	id int // +0x10
	y0 float64 // +0x18
	grab float64 // +0x20
	base float64 // +0x28
	to int // +0x30
	fresh bool // +0x38
	moved bool // +0x39
	until float64 // +0x40
	menuFor int // +0x48
}

// main.cdpEv (size: 56 bytes, platforms: darwin, linux, windows)
type cdpEv struct {
	Session string // +0x0
	Method string // +0x10
	Params json.RawMessage // +0x20
}

// main.cdpPage (size: 48 bytes, platforms: darwin, linux, windows)
type cdpPage struct {
	ID string `json:"targetId"` // +0x0
	Type string // +0x10
	URL string // +0x20
}

// main.cdpRes (size: 40 bytes, platforms: darwin, linux, windows)
type cdpRes struct {
	Result json.RawMessage // +0x0
	err error // +0x18
}

// main.chime (size: 16 bytes, platforms: darwin, linux, windows)
type chime interface {
	Ring()
	Wait(int) bool
}

// main.chordAt (size: 40 bytes, platforms: darwin, linux, windows)
type chordAt struct {
	clip int // +0x0
	n []int // +0x8
	t float64 // +0x20
}

// main.chunk (size: 32 bytes, platforms: darwin, linux, windows)
type chunk struct {
	t int // +0x0
	from int // +0x8
	n int // +0x10
	size int // +0x18
}

// main.clipLev (size: 16 bytes, platforms: darwin, linux, windows)
type clipLev struct {
	g float64 // +0x0
	at int64 // +0x8
}

// main.ctl (size: 24 bytes, platforms: darwin, linux, windows)
type ctl struct {
	k int // +0x0
	name string // +0x8
}

// main.curve (size: 152 bytes, platforms: darwin, linux, windows)
type curve [19]float64

// main.dl (size: 104 bytes, platforms: darwin, linux, windows)
type dl struct {
	d [2]*dly // +0x0
	lp [2]lp1 // +0x10
	hp [2]lp1 // +0x30
	t float64 // +0x50
	ph float64 // +0x58
	env float64 // +0x60
}

// main.done (size: 56 bytes, platforms: darwin, linux, windows)
type done struct {
	t *Track // +0x0
	l []float32 // +0x8
	r []float32 // +0x20
}

// main.drag (size: 128 bytes, platforms: darwin, linux, windows)
type drag struct {
	kind string // +0x0
	x float64 // +0x10
	y float64 // +0x18
	clip *Clip // +0x20
	orig map[int]Clip // +0x28
	trk map[int]int // +0x30
	t0 float64 // +0x38
	moved bool // +0x40
	pt int // +0x48
	lane *Lane // +0x50
	mode int // +0x58
	slot int // +0x60
	target int // +0x68
	gx float64 // +0x70
	gy float64 // +0x78
}

// main.drawOp (size: 136 bytes, platforms: darwin, linux, windows)
type drawOp struct {
	k uint8 // +0x0
	r bool // +0x1
	c0 uint32 // +0x4
	c1 uint32 // +0x8
	box irect // +0x10
	f [7]float64 // +0x30
	s float64 // +0x68
	i0 int // +0x70
	i1 int // +0x78
	ptr unsafe.Pointer // +0x80
}

// main.drumUI (size: 88 bytes, platforms: darwin, linux, windows)
type drumUI struct {
	page int // +0x0
	vel bool // +0x8
	paint uint8 // +0x9
	step int // +0x10
	row int // +0x18
	from uint8 // +0x20
	y float64 // +0x28
	lastAt float64 // +0x30
	box [4]float64 // +0x38
}

// main.drvTone (size: 48 bytes, platforms: darwin, linux, windows)
type drvTone struct {
	at []float64 // +0x0
	c []curve // +0x18
}

// main.duckSt (size: 480 bytes, platforms: darwin, linux, windows)
type duckSt struct {
	from int // +0x0
	lv float64 // +0x8
	env float64 // +0x10
	g float32 // +0x18
	lo [2]bq // +0x20
	hi [2]bq // +0xf0
	split bool // +0x1c0
	k [2]*dly // +0x1c8
	low float64 // +0x1d8
}

// main.dwRegion (size: 104 bytes, platforms: darwin, linux, windows)
type dwRegion struct {
	root int // +0x0
	loK int // +0x8
	hiK int // +0x10
	loV int // +0x18
	hiV int // +0x20
	gain float64 // +0x28
	pan float64 // +0x30
	name string // +0x38
	path string // +0x48
	la int // +0x58
	lb int // +0x60
}

// main.ev (size: 16 bytes, platforms: darwin, linux, windows)
type ev struct {
	t int // +0x0
	b [3]uint8 // +0x8
}

// main.expSet (size: 56 bytes, platforms: darwin, linux, windows)
type expSet struct {
	what int // +0x0
	kind int // +0x8
	rate int // +0x10
	bits int // +0x18
	kbps int // +0x20
	rng int // +0x28
	zip bool // +0x30
}

// main.fbState (size: 40 bytes, platforms: darwin, linux, windows)
type fbState struct {
	cat string // +0x0
	find string // +0x10
	sy float64 // +0x20
}

// main.features (size: 48 bytes, platforms: darwin, linux, windows)
type features struct {
	mid []float32 // +0x0
	side []float32 // +0x18
}

// main.file (size: 56 bytes, platforms: darwin, linux, windows)
type file struct {
	path string // +0x0
	key string // +0x10
	src *Src // +0x20
	used bool // +0x28
	mid *midiSong // +0x30
}

// main.finger (size: 136 bytes, platforms: darwin, linux, windows)
type finger struct {
	id int // +0x0
	mode int // +0x8
	x0 float64 // +0x10
	y0 float64 // +0x18
	x float64 // +0x20
	y float64 // +0x28
	ox float64 // +0x30
	oy float64 // +0x38
	t0 float64 // +0x40
	tm float64 // +0x48
	vx float64 // +0x50
	vy float64 // +0x58
	far float64 // +0x60
	still float64 // +0x68
	key int // +0x70
	zone int // +0x78
	held bool // +0x80
}

// main.fingerEv (size: 80 bytes, platforms: darwin, linux, windows)
type fingerEv struct {
	kind int // +0x0
	id int // +0x8
	x float64 // +0x10
	y float64 // +0x18
	t float64 // +0x20
	mouse bool // +0x28
	btn int // +0x30
	first bool // +0x38
	files string // +0x40
}

// main.flArr (size: 72 bytes, platforms: darwin, linux, windows)
type flArr struct {
	name string // +0x0
	items []flItem // +0x10
	tracks map[int]*flTrack // +0x28
	marks []Marker // +0x30
}

// main.flChan (size: 352 bytes, platforms: darwin, linux, windows)
type flChan struct {
	flPlug // +0x0
	iid int // +0xa8
	typ int // +0xb0
	path string // +0xb8
	vol float64 // +0xc8
	pan float64 // +0xd0
	cents float64 // +0xd8
	muted bool // +0xe0
	insert int // +0xe8
	root int // +0xf0
	rev bool // +0xf8
	cut [2]int // +0x100
	from float64 // +0x110
	len float64 // +0x118
	stretch bool // +0x120
	stMode int // +0x128
	stCents float64 // +0x130
	lo float64 // +0x138
	hi float64 // +0x140
	pts []flPoint // +0x148
}

// main.flEvent (size: 40 bytes, platforms: darwin, linux, windows)
type flEvent struct {
	id int // +0x0
	v uint32 // +0x8
	b []uint8 // +0x10
}

// main.flInsert (size: 232 bytes, platforms: darwin, linux, windows)
type flInsert struct {
	name string // +0x0
	flags uint32 // +0x10
	slots [10]*flPlug // +0x18
	vol float64 // +0x68
	pan float64 // +0x70
	sep float64 // +0x78
	eq [3][3]float64 // +0x80
	routes []bool // +0xc8
	sends map[int]float64 // +0xe0
}

// main.flItem (size: 72 bytes, platforms: darwin, linux, windows)
type flItem struct {
	at int // +0x0
	len int // +0x8
	pat int // +0x10
	ch int // +0x18
	track int // +0x20
	mute bool // +0x28
	a float64 // +0x30
	b float64 // +0x38
	unsliced bool // +0x40
}

// main.flLink (size: 24 bytes, platforms: darwin, linux, windows)
type flLink struct {
	ch int // +0x0
	param int // +0x8
	dest int // +0x10
}

// main.flMissing (size: 176 bytes, platforms: darwin, linux, windows)
type flMissing struct {
	off []string // +0x0
	near []string // +0x18
	plug []string // +0x30
	stand []string // +0x48
	files []string // +0x60
	silent []string // +0x78
	mine []string // +0x90
	seen map[string]bool // +0xa8
}

// main.flNote (size: 48 bytes, platforms: darwin, linux, windows)
type flNote struct {
	at int // +0x0
	dur int // +0x8
	ch int // +0x10
	key int // +0x18
	vel int // +0x20
	slide bool // +0x28
}

// main.flPat (size: 40 bytes, platforms: darwin, linux, windows)
type flPat struct {
	name string // +0x0
	notes []flNote // +0x10
}

// main.flPoint (size: 24 bytes, platforms: darwin, linux, windows)
type flPoint struct {
	t float64 // +0x0
	v float64 // +0x8
	bend float64 // +0x10
}

// main.flTrack (size: 24 bytes, platforms: darwin, linux, windows)
type flTrack struct {
	name string // +0x0
	off bool // +0x10
}

// main.floatBand (size: 240 bytes, platforms: darwin, linux, windows)
type floatBand struct {
	ear bq // +0x0
	eq bq // +0x68
	e float64 // +0xd0
	w float64 // +0xd8
	s float64 // +0xe0
	on bool // +0xe8
}

// main.fpcPad (size: 64 bytes, platforms: darwin, linux, windows)
type fpcPad struct {
	name string // +0x0
	path string // +0x10
	note int // +0x20
	vol float64 // +0x28
	pan float64 // +0x30
	cut int // +0x38
}

// main.fpt (size: 24 bytes, platforms: darwin, linux, windows)
type fpt struct {
	x float64 // +0x0
	y float64 // +0x8
	on bool // +0x10
}

// main.fxItem (size: 48 bytes, platforms: darwin, linux, windows)
type fxItem struct {
	*FxDef // +0x0
	look *look // +0x8
	name string // +0x10
	desc string // +0x20
}

// main.gap (size: 48 bytes, platforms: darwin, linux, windows)
type gap struct {
	kind int // +0x0
	what string // +0x8
	on []*Track // +0x18
}

// main.gapText (size: 32 bytes, platforms: darwin, linux, windows)
type gapText struct {
	head string // +0x0
	body string // +0x10
}

// main.glyph (size: 64 bytes, platforms: darwin, linux, windows)
type glyph struct {
	id uint64 // +0x0
	w int // +0x8
	h int // +0x10
	ox int // +0x18
	oy int // +0x20
	m []uint8 // +0x28
}

// main.glyphAt (size: 24 bytes, platforms: darwin, linux, windows)
type glyphAt struct {
	g *glyph // +0x0
	gx int // +0x8
	gy int // +0x10
}

// main.got (size: 24 bytes, platforms: darwin, linux, windows)
type got struct {
	first int // +0x0
	n int // +0x8
	frames int // +0x10
}

// main.gotFile (size: 72 bytes, platforms: darwin, linux, windows)
type gotFile struct {
	path string // +0x0
	name string // +0x10
	size int64 // +0x20
	mod time.Time // +0x28
	on bool // +0x40
	ready bool // +0x41
	fresh bool // +0x42
}

// main.harmUI (size: 40 bytes, platforms: darwin, linux, windows)
type harmUI struct {
	pick [6]bool // +0x0
	whole bool // +0x6
	lead int // +0x8
	timing bool // +0x10
	notes bool // +0x11
	tight float64 // +0x18
	been bool // +0x20
}

// main.harmV (size: 80 bytes, platforms: darwin, linux, windows)
type harmV struct {
	n string // +0x0
	d string // +0x10
	deg int // +0x20
	oct int // +0x28
	vol float64 // +0x30
	pan float64 // +0x38
	throat float64 // +0x40
	late float64 // +0x48
}

// main.heldMix (size: 24 bytes, platforms: darwin, linux, windows)
type heldMix struct {
	key string // +0x0
	m *mixT // +0x10
}

// main.hit (size: 16 bytes, platforms: darwin, linux, windows)
type hit struct {
	at int // +0x0
	v float64 // +0x8
}

// main.homeUI (size: 208 bytes, platforms: darwin, linux, windows)
type homeUI struct {
	on bool // +0x0
	list int // +0x8
	by int // +0x10
	find string // +0x18
	album string // +0x28
	fs []*libItem // +0x38
	seen bool // +0x50
	busy bool // +0x51
	again bool // +0x52
	scanT float64 // +0x58
	lays int // +0x60
	sel string // +0x68
	page bool // +0x78
	sy float64 // +0x80
	arts map[artKey]*artT // +0x88
	drag float64 // +0x90
	row [4]float64 // +0x98
	rowOf string // +0xb8
	reveal bool // +0xc8
	loud bool // +0xc9
}

// main.hyKey (size: 88 bytes, platforms: darwin, linux, windows)
type hyKey [11]float64

// main.irKey (size: 40 bytes, platforms: darwin, linux, windows)
type irKey struct {
	room int // +0x0
	src int // +0x8
	size float64 // +0x10
	decay float64 // +0x18
	dark float64 // +0x20
}

// main.irect (size: 32 bytes, platforms: darwin, linux, windows)
type irect struct {
	x0 int // +0x0
	y0 int // +0x8
	x1 int // +0x10
	y1 int // +0x18
}

// main.jamBody (size: 40 bytes, platforms: darwin, linux, windows)
type jamBody struct {
	Proj string // +0x0
	Files []string // +0x10
}

// main.jamBox (size: 160 bytes, platforms: darwin, linux, windows)
type jamBox struct {
	st *jamState // +0x0
	id string // +0x8
	asked float64 // +0x18
	busy atomic.Bool // +0x20
	base []uint8 // +0x28
	baseAt string // +0x40
	name string // +0x50
	note string // +0x60
	link string // +0x70
	told int // +0x80
	err string // +0x88
	sending bool // +0x98
	unsent bool // +0x99
}

// main.jamDoc (size: 40 bytes, platforms: darwin, linux, windows)
type jamDoc struct {
	P json.RawMessage // +0x0
	Plug map[string]string `json:",omitempty"` // +0x18
	By int `json:",omitempty"` // +0x20
}

// main.jamRev (size: 48 bytes, platforms: darwin, linux, windows)
type jamRev struct {
	Rev int // +0x0
	Who string // +0x8
	Note string // +0x18
	At int64 // +0x28
}

// main.jamState (size: 88 bytes, platforms: darwin, linux, windows)
type jamState struct {
	Name string // +0x0
	Rev int // +0x10
	Here []string // +0x18
	Revs []jamRev // +0x30
	Size int64 // +0x48
	Now int64 // +0x50
}

// main.kernel (size: 1120 bytes, platforms: darwin, linux, windows)
type kernel struct {
	head [2][128]float32 // +0x0
	a [2][][]float32 // +0x400
	b [2][][]float32 // +0x430
}

// main.key (size: 16 bytes, platforms: darwin, linux, windows)
type key struct {
	ch int // +0x0
	k int // +0x8
}

// main.keyZone (size: 56 bytes, platforms: darwin, linux, windows)
type keyZone struct {
	x float64 // +0x0
	y float64 // +0x8
	w float64 // +0x10
	h float64 // +0x18
	at func(float64, float64) (int, int) // +0x20
	slide bool // +0x28
	hit func(int) // +0x30
}

// main.kitItem (size: 48 bytes, platforms: darwin, linux, windows)
type kitItem struct {
	name string // +0x0
	file string // +0x10
	kind string // +0x20
}

// main.knobMove (size: 24 bytes, platforms: darwin, linux, windows)
type knobMove struct {
	p int // +0x0
	a float64 // +0x8
	b float64 // +0x10
}

// main.lane (size: 48 bytes, platforms: darwin, linux, windows)
type lane struct {
	t *Track // +0x0
	busy [][2]int // +0x8
	rows map[int]bool // +0x20
	names map[string]bool // +0x28
}

// main.lateGain (size: 72 bytes, platforms: darwin, linux, windows)
type lateGain struct {
	l []float32 // +0x0
	r []float32 // +0x18
	up []float32 // +0x30
}

// main.lateKey (size: 32 bytes, platforms: darwin, linux, windows)
type lateKey struct {
	key int // +0x0
	vel int // +0x8
	until int64 // +0x10
	at int64 // +0x18
}

// main.lateTest (size: 56 bytes, platforms: darwin, linux, windows)
type lateTest struct {
	q atomic.Pointer[lateProbe] // +0x0
	since time.Time // +0x8
	said string // +0x20
	bad bool // +0x30
}

// main.latent (size: 16 bytes, platforms: darwin, linux, windows)
type latent interface {
	Latency([]float64) int
}

// main.latest (size: 80 bytes, platforms: darwin, linux, windows)
type latest struct {
	N int `json:"n"` // +0x0
	New []string `json:"new"` // +0x8
	Win string `json:"win"` // +0x20
	Mac string `json:"mac"` // +0x30
	Lin string `json:"linux"` // +0x40
}

// main.layer (size: 80 bytes, platforms: darwin, linux, windows)
type layer struct {
	id string // +0x0
	fn func() // +0x10
	menu bool // +0x18
	close func() // +0x20
	pop *[4]float64 // +0x28
	stay bool // +0x30
	w float64 // +0x38
	h float64 // +0x40
	seen bool // +0x48
}

// main.libInfo (size: 120 bytes, platforms: darwin, linux, windows)
type libInfo struct {
	Name string // +0x0
	BPM float64 // +0x10
	Key int // +0x18
	Scale int // +0x20
	Thumb []uint8 // +0x28
	Dur float64 // +0x40
	Tracks []struct { Name string } // +0x48
	Jam *struct { ID string } // +0x60
	bad bool // +0x68
	cover bool // +0x69
	vers int // +0x70
}

// main.lift (size: 40 bytes, platforms: darwin, linux, windows)
type lift struct {
	r [4]float64 // +0x0
	start func(float64, float64) // +0x20
}

// main.liveEv (size: 40 bytes, platforms: darwin, linux, windows)
type liveEv struct {
	key int // +0x0
	vel int // +0x8
	on bool // +0x10
	chn int // +0x18
	wait int // +0x20
}

// main.liveTake (size: 48 bytes, platforms: darwin, linux, windows)
type liveTake struct {
	pk [3]*peaks // +0x0
	done int // +0x18
	base int64 // +0x20
	wide bool // +0x28
}

// main.look (size: 72 bytes, platforms: darwin, linux, windows)
type look struct {
	id string // +0x0
	def string // +0x10
	name string // +0x20
	desc string // +0x30
	set map[string]float64 // +0x40
}

// main.loopUI (size: 88 bytes, platforms: darwin, linux, windows)
type loopUI struct {
	cat string // +0x0
	find string // +0x10
	sy float64 // +0x20
	playing string // +0x28
	until float64 // +0x38
	drag *shelfItem // +0x40
	dx float64 // +0x48
	dy float64 // +0x50
}

// main.mDim (size: 24 bytes, platforms: darwin, linux, windows)
type mDim struct {
	slot int // +0x0
	p int // +0x8
	step float64 // +0x10
}

// main.matchResult (size: 120 bytes, platforms: darwin, linux, windows)
type matchResult struct {
	Room [2][]float32 // +0x0
	Chain []FxState // +0x30
	Before float64 // +0x48
	After float64 // +0x50
	Notes []string // +0x58
	Lag int // +0x70
}

// main.meterer (size: 16 bytes, platforms: darwin, linux, windows)
type meterer interface {
	GR() float64
}

// main.midiSong (size: 40 bytes, platforms: darwin, linux, windows)
type midiSong struct {
	bpm float64 // +0x0
	sig int // +0x8
	tr []midiTrack // +0x10
}

// main.midiTrack (size: 56 bytes, platforms: darwin, linux, windows)
type midiTrack struct {
	name string // +0x0
	ch int // +0x10
	prog int // +0x18
	notes []Note // +0x20
}

// main.modDly (size: 40 bytes, platforms: darwin, linux, windows)
type modDly struct {
	d [2]*dly // +0x0
	ph float64 // +0x10
	fb [2]float64 // +0x18
}

// main.mpTrack (size: 120 bytes, platforms: darwin, linux, windows)
type mpTrack struct {
	scale int // +0x0
	step int // +0x8
	bits [][]uint8 // +0x10
	keys []int // +0x28
	entry []uint8 // +0x40
	w int // +0x58
	h int // +0x60
	skip int // +0x68
	raw int // +0x70
}

// main.newKind (size: 48 bytes, platforms: darwin, linux, windows)
type newKind struct {
	n string // +0x0
	d string // +0x10
	ic string // +0x20
}

// main.notch (size: 448 bytes, platforms: darwin, linux, windows)
type notch struct {
	q [4]bq // +0x0
	f float64 // +0x1a0
	g float64 // +0x1a8
	seen int // +0x1b0
	k int // +0x1b8
}

// main.note (size: 16 bytes, platforms: darwin, linux, windows)
type note struct {
	hz float64 // +0x0
	m float64 // +0x8
}

// main.noteAct (size: 40 bytes, platforms: darwin, linux, windows)
type noteAct struct {
	n string // +0x0
	tip string // +0x10
	f func() // +0x20
}

// main.numHit (size: 32 bytes, platforms: darwin, linux, windows)
type numHit struct {
	id string // +0x0
	x float64 // +0x10
	y float64 // +0x18
}

// main.old (size: 48 bytes, platforms: darwin, linux, windows)
type old struct {
	f string // +0x0
	t time.Time // +0x10
	n int64 // +0x28
}

// main.on (size: 16 bytes, platforms: darwin, linux, windows)
type on struct {
	t float64 // +0x0
	v int // +0x8
}

// main.one (size: 16 bytes, platforms: darwin, linux, windows)
type one struct {
	c *Clip // +0x0
	l float64 // +0x8
}

// main.padUI (size: 120 bytes, platforms: darwin, linux, windows)
type padUI struct {
	rec int // +0x0
	recTrk int // +0x8
	a float64 // +0x10
	b float64 // +0x18
	of *Pad // +0x20
	drag string // +0x28
	x float64 // +0x38
	browse bool // +0x40
	flash map[int]float64 // +0x48
	recPeak float64 // +0x50
	box [4]float64 // +0x58
}

// main.pbState (size: 48 bytes, platforms: darwin, linux, windows)
type pbState struct {
	cat string // +0x0
	find string // +0x10
	sy float64 // +0x20
	pick *Preset // +0x28
}

// main.peaks (size: 752 bytes, platforms: darwin, linux, windows)
type peaks struct {
	ch [2]pkCh // +0x0
	two bool // +0x2e0
	n int // +0x2e8
}

// main.phRow (size: 64 bytes, platforms: darwin, linux, windows)
type phRow struct {
	n string // +0x0
	d string // +0x10
	ic string // +0x20
	col uint32 // +0x30
	on bool // +0x34
	off bool // +0x35
	f func() // +0x38
}

// main.phaseCh (size: 264 bytes, platforms: darwin, linux, windows)
type phaseCh struct {
	s [4]float64 // +0x0
	hp bq // +0x20
	lp bq // +0x88
	hs [2]float64 // +0xf0
	f float64 // +0x100
}

// main.phoneSteer (size: 16 bytes, platforms: darwin, linux, windows)
type phoneSteer interface {
	desktop(bool)
	front(bool)
}

// main.phoneUI (size: 504 bytes, platforms: darwin, linux, windows)
type phoneUI struct {
	touchUI // +0x0
	on bool // +0x128
	view int // +0x130
	was int // +0x138
	part int // +0x140
	bpm float64 // +0x148
	bpmAt float64 // +0x150
	in [4]float64 // +0x158
	ev []fingerEv // +0x178
	big bool // +0x190
	again func() // +0x198
	songY float64 // +0x1a0
	mic func(func()) // +0x1a8
	micOff func() // +0x1b0
	small bool // +0x1b8
	sx map[string]float64 // +0x1c0
	sy map[string]float64 // +0x1c8
	keptT float64 // +0x1d0
	felt float64 // +0x1d8
	keep bool // +0x1e0
	noted bool // +0x1e1
	picked string // +0x1e8
}

// main.piece (size: 56 bytes, platforms: darwin, linux, windows)
type piece struct {
	at int // +0x0
	l []float32 // +0x8
	r []float32 // +0x20
}

// main.pipe (size: 16 bytes, platforms: darwin, linux, windows)
type pipe struct {
	a *osc // +0x0
	b *osc // +0x8
}

// main.pitchPt (size: 24 bytes, platforms: darwin, linux, windows)
type pitchPt struct {
	t float64 // +0x0
	in float64 // +0x8
	out float64 // +0x10
}

// main.pk (size: 16 bytes, platforms: darwin, linux, windows)
type pk struct {
	m float64 // +0x0
	a float64 // +0x8
}

// main.playUI (size: 120 bytes, platforms: darwin, linux, windows)
type playUI struct {
	typing bool // +0x0
	held map[int]int // +0x8
	mouse int // +0x10
	vel int // +0x18
	sus bool // +0x20
	back bool // +0x21
	find string // +0x28
	cat string // +0x38
	sy float64 // +0x48
	hear []int // +0x50
	hearT float64 // +0x68
	hearTrk int // +0x70
}

// main.pluck (size: 32 bytes, platforms: darwin, linux, windows)
type pluck struct {
	t60 float64 // +0x0
	dark float64 // +0x8
	pick float64 // +0x10
	soft float64 // +0x18
}

// main.plugCmd (size: 104 bytes, platforms: darwin, linux, windows)
type plugCmd struct {
	Do string // +0x0
	File string `json:",omitempty"` // +0x10
	Class string `json:",omitempty"` // +0x20
	Title string `json:",omitempty"` // +0x30
	State []uint8 `json:",omitempty"` // +0x40
	Param uint32 `json:",omitempty"` // +0x58
	V float64 `json:",omitempty"` // +0x60
}

// main.plugFile (size: 56 bytes, platforms: darwin, linux, windows)
type plugFile struct {
	Size int64 // +0x0
	Time int64 // +0x8
	Bad string `json:",omitempty"` // +0x10
	In []PlugRef // +0x20
}

// main.plugWire (size: 24 bytes, platforms: darwin, linux, windows)
type plugWire struct {
	b []uint8 // +0x0
}

// main.pt (size: 40 bytes, platforms: darwin, linux, windows)
type pt struct {
	o *osc // +0x0
	a float64 // +0x8
	m float64 // +0x10
	mp float64 // +0x18
	pan float64 // +0x20
}

// main.pvFrame (size: 216 bytes, platforms: darwin, linux, windows)
type pvFrame struct {
	at int // +0x0
	mag [2][]float64 // +0x8
	ph [2][]float64 // +0x38
	sum []float64 // +0x68
	top float64 // +0x80
	dt [2][]float64 // +0x88
	rot []float64 // +0xb8
	two bool // +0xd0
}

// main.pvNode (size: 16 bytes, platforms: darwin, linux, windows)
type pvNode struct {
	m float64 // +0x0
	k int32 // +0x8
}

// main.pvWork (size: 56 bytes, platforms: darwin, linux, windows)
type pvWork struct {
	f *FFT // +0x0
	re []float64 // +0x8
	im []float64 // +0x20
}

// main.recNote (size: 64 bytes, platforms: darwin, linux, windows)
type recNote struct {
	trk int // +0x0
	lap int // +0x8
	ev liveEv // +0x10
	at int64 // +0x38
}

// main.revFit (size: 72 bytes, platforms: darwin, linux, windows)
type revFit struct {
	T float64 // +0x0
	damp float64 // +0x8
	low float64 // +0x10
	size float64 // +0x18
	hp float64 // +0x20
	hsG float64 // +0x28
	hs2 float64 // +0x30
	gain float64 // +0x38
	early float64 // +0x40
}

// main.roomMap (size: 208 bytes, platforms: darwin, linux, windows)
type roomMap struct {
	name string // +0x0
	space bool // +0x10
	same float64 // +0x18
	e [8][11]int16 // +0x20
}

// main.rot (size: 448 bytes, platforms: darwin, linux, windows)
type rot struct {
	x lr4 // +0x0
	m *modDly // +0x1a0
	h float64 // +0x1a8
	b float64 // +0x1b0
	sh float64 // +0x1b8
}

// main.row (size: 16 bytes, platforms: darwin, linux, windows)
type row struct {
	ins int // +0x0
	tr int // +0x8
}

// main.rowDrag (size: 80 bytes, platforms: darwin, linux, windows)
type rowDrag struct {
	id int // +0x0
	y0 float64 // +0x8
	grab float64 // +0x10
	on bool // +0x18
	until float64 // +0x20
	at []float64 // +0x28
	frame int // +0x40
	placed float64 // +0x48
}

// main.run (size: 24 bytes, platforms: darwin, linux, windows)
type run struct {
	i int // +0x0
	j int // +0x8
	k uint64 // +0x10
}

// main.rv (size: 72 bytes, platforms: darwin, linux, windows)
type rv struct {
	f *fdn // +0x0
	a []float32 // +0x8
	b []float32 // +0x20
	env float64 // +0x38
	e2 float64 // +0x40
}

// main.scaled (size: 48 bytes, platforms: darwin, linux, windows)
type scaled struct {
	id uint64 // +0x0
	w int // +0x8
	h int // +0x10
	px []uint8 // +0x18
}

// main.scratchUI (size: 40 bytes, platforms: darwin, linux, windows)
type scratchUI struct {
	kind int // +0x0
	speed int // +0x8
	bars int // +0x10
	depth float64 // +0x18
	been bool // +0x20
}

// main.seg (size: 24 bytes, platforms: darwin, linux, windows)
type seg struct {
	a int // +0x0
	b int // +0x8
	m float64 // +0x10
}

// main.set (size: 8 bytes, platforms: darwin, linux, windows)
type set map[uint16]int16

// main.sfGen (size: 4 bytes, platforms: darwin, linux, windows)
type sfGen struct {
	op uint16 // +0x0
	val int16 // +0x2
}

// main.sfHead (size: 56 bytes, platforms: darwin, linux, windows)
type sfHead struct {
	start int // +0x0
	end int // +0x8
	la int // +0x10
	lb int // +0x18
	rate int // +0x20
	root int // +0x28
	cents int // +0x30
}

// main.sfPreset (size: 56 bytes, platforms: darwin, linux, windows)
type sfPreset struct {
	name string // +0x0
	bank int // +0x10
	prog int // +0x18
	zones []sfZone // +0x20
}

// main.sfSample (size: 24 bytes, platforms: darwin, linux, windows)
type sfSample struct {
	x []float32 // +0x0
}

// main.sfZone (size: 168 bytes, platforms: darwin, linux, windows)
type sfZone struct {
	loK int // +0x0
	hiK int // +0x8
	loV int // +0x10
	hiV int // +0x18
	smp int // +0x20
	root float64 // +0x28
	scale float64 // +0x30
	from int // +0x38
	to int // +0x40
	la int // +0x48
	lb int // +0x50
	mode int // +0x58
	gain float64 // +0x60
	pan float64 // +0x68
	att float64 // +0x70
	hold float64 // +0x78
	dec float64 // +0x80
	sus float64 // +0x88
	rel float64 // +0x90
	fc float64 // +0x98
	group int // +0xa0
}

// main.shifter (size: 16 bytes, platforms: darwin, linux, windows)
type shifter interface {
	move(float64, float64, float64) (float64, float64)
}

// main.sightBox (size: 48 bytes, platforms: darwin, linux, windows)
type sightBox struct {
	mu sync.Mutex // +0x0
	now *sight // +0x8
	goal *sight // +0x10
	want uint64 // +0x18
	busy bool // +0x20
	seen float64 // +0x28
}

// main.smallPic (size: 40 bytes, platforms: darwin, linux, windows)
type smallPic struct {
	w int // +0x0
	h int // +0x8
	px []uint32 // +0x10
}

// main.smoothUI (size: 40 bytes, platforms: darwin, linux, windows)
type smoothUI struct {
	tune float64 // +0x0
	calm float64 // +0x8
	even float64 // +0x10
	kind int // +0x18
	whole bool // +0x20
}

// main.songGroup (size: 104 bytes, platforms: darwin, linux, windows)
type songGroup struct {
	key string // +0x0
	name string // +0x10
	files []*gotFile // +0x20
	busy bool // +0x38
	fresh bool // +0x39
	js bool // +0x3a
	mb float64 // +0x40
	last time.Time // +0x48
	typed bool // +0x60
	saving bool // +0x61
}

// main.springFit (size: 72 bytes, platforms: darwin, linux, windows)
type springFit struct {
	T float64 // +0x0
	damp float64 // +0x8
	hp float64 // +0x10
	hpQ float64 // +0x18
	lp float64 // +0x20
	lpQ float64 // +0x28
	gain float64 // +0x30
	pkF float64 // +0x38
	pkG float64 // +0x40
}

// main.starter (size: 192 bytes, platforms: darwin, linux, windows)
type starter struct {
	name string // +0x0
	kit string // +0x10
	bpm float64 // +0x20
	swing float64 // +0x28
	bars int // +0x30
	rows [8]string // +0x38
	vol float64 // +0xb8
}

// main.steer (size: 16 bytes, platforms: darwin, linux, windows)
type steer interface {
	attach(string) (string, error)
	call(string, string, any, any) error
	gone() chan struct {}
	pages() ([]cdpPage, error)
	stop()
}

// main.stutUI (size: 32 bytes, platforms: darwin, linux, windows)
type stutUI struct {
	n int // +0x0
	step int // +0x8
	at int // +0x10
	loud bool // +0x18
	rise bool // +0x19
}

// main.sung (size: 24 bytes, platforms: darwin, linux, windows)
type sung struct {
	a float64 // +0x0
	b float64 // +0x8
	m float64 // +0x10
}

// main.sw (size: 32 bytes, platforms: darwin, linux, windows)
type sw struct {
	n string // +0x0
	on bool // +0x10
	f func() // +0x18
}

// main.synP (size: 104 bytes, platforms: darwin, linux, windows)
type synP struct {
	k string // +0x0
	PD // +0x10
}

// main.synUI (size: 88 bytes, platforms: darwin, linux, windows)
type synUI struct {
	on bool // +0x0
	card int // +0x8
	env int // +0x10
	hear []int // +0x18
	trk int // +0x30
	hearT float64 // +0x38
	last int // +0x40
	lastV float64 // +0x48
	key int // +0x50
}

// main.synVoice (size: 64 bytes, platforms: darwin, linux, windows)
type synVoice struct {
	tab []float64 // +0x0
	ph float64 // +0x18
	inc float64 // +0x20
	l float64 // +0x28
	r float64 // +0x30
	fm bool // +0x38
	first bool // +0x39
}

// main.synth (size: 136 bytes, platforms: darwin, linux, windows)
type synth struct {
	v int // +0x0
	det float64 // +0x8
	wide float64 // +0x10
	att float64 // +0x18
	rel float64 // +0x20
	lo float64 // +0x28
	hi float64 // +0x30
	dec float64 // +0x38
	q float64 // +0x40
	pw float64 // +0x48
	oct float64 // +0x50
	sub float64 // +0x58
	vib float64 // +0x60
	sway float64 // +0x68
	thin float64 // +0x70
	wet float64 // +0x78
	tail float64 // +0x80
}

// main.take (size: 48 bytes, platforms: darwin, linux, windows)
type take struct {
	ns []VNote // +0x0
	cs []*Clip // +0x18
}

// main.takeHead (size: 64 bytes, platforms: darwin, linux, windows)
type takeHead struct {
	Song string // +0x0
	Path string // +0x10
	Track string // +0x20
	At float64 // +0x30
	BPM float64 // +0x38
}

// main.takeKeep (size: 48 bytes, platforms: darwin, linux, windows)
type takeKeep struct {
	f *os.File // +0x0
	c chan []float32 // +0x8
	st int64 // +0x10
	n int // +0x18
	at float64 // +0x20
	stale bool // +0x28
}

// main.target (size: 32 bytes, platforms: darwin, linux, windows)
type target struct {
	id string // +0x0
	name string // +0x10
}

// main.touchUI (size: 296 bytes, platforms: darwin, linux, windows)
type touchUI struct {
	pickTold bool // +0x0
	fs []*finger // +0x8
	steps []func(*Input) // +0x20
	zones []keyZone // +0x38
	lifts []lift // +0x50
	car carried // +0x68
	flX float64 // +0xb8
	flY float64 // +0xc0
	vx float64 // +0xc8
	vy float64 // +0xd0
	tapT float64 // +0xd8
	tapX float64 // +0xe0
	tapY float64 // +0xe8
	gap float64 // +0xf0
	cx float64 // +0xf8
	wide float64 // +0x100
	high float64 // +0x108
	buzz func() // +0x110
	seen float64 // +0x118
	later func() // +0x120
}

// main.updState (size: 96 bytes, platforms: darwin, linux, windows)
type updState struct {
	got *latest // +0x0
	asked time.Time // +0x8
	asking bool // +0x20
	web bool // +0x21
	shown bool // +0x22
	told bool // +0x23
	file []uint8 // +0x28
	ready bool // +0x40
	fetch bool // +0x41
	failed bool // +0x42
	looked time.Time // +0x48
}

// main.vc (size: 32 bytes, platforms: darwin, linux, windows)
type vc struct {
	o *osc // +0x0
	a float64 // +0x8
	l float64 // +0x10
	r float64 // +0x18
}

// main.vcEst (size: 48 bytes, platforms: darwin, linux, windows)
type vcEst struct {
	c int64 // +0x0
	per float64 // +0x8
	conf float64 // +0x10
	ratio [3]float64 // +0x18
}

// main.vcGlide (size: 40 bytes, platforms: darwin, linux, windows)
type vcGlide struct {
	r float64 // +0x0
	old float64 // +0x8
	fade int // +0x10
	n int // +0x18
	on bool // +0x20
}

// main.vcGrain (size: 48 bytes, platforms: darwin, linux, windows)
type vcGrain struct {
	on bool // +0x0
	at float64 // +0x8
	src float64 // +0x10
	l float64 // +0x18
	r float64 // +0x20
	rate float64 // +0x28
}

// main.vcMark (size: 16 bytes, platforms: darwin, linux, windows)
type vcMark struct {
	t float64 // +0x0
	per float64 // +0x8
}

// main.vcOut (size: 408 bytes, platforms: darwin, linux, windows)
type vcOut struct {
	u float64 // +0x0
	sp float64 // +0x8
	next float64 // +0x10
	g [8]vcGrain // +0x18
}

// main.vidGrid (size: 80 bytes, platforms: darwin, linux, windows)
type vidGrid struct {
	x int // +0x0
	y int // +0x8
	w int // +0x10
	h int // +0x18
	was []uint32 // +0x20
	now []uint32 // +0x38
}

// main.vidSee (size: 56 bytes, platforms: darwin, linux, windows)
type vidSee struct {
	key string // +0x0
	im *smallPic // +0x10
	own bool // +0x18
	v *vidPic // +0x20
	at float64 // +0x28
	q *scaled // +0x30
}

// main.vidSet (size: 24 bytes, platforms: darwin, linux, windows)
type vidSet struct {
	shape int // +0x0
	look int // +0x8
	col int // +0x10
}

// main.vmap (size: 328 bytes, platforms: darwin, linux, windows)
type vmap struct {
	mag []int // +0x0
	ang []int // +0x18
	mux []int // +0x30
	fl [16]int // +0x48
	res [16]int // +0xc8
}

// main.vocoder (size: 7792 bytes, platforms: darwin, linux, windows)
type vocoder struct {
	a [18][2]bq // +0x0
	b [18][2]bq // +0xea0
	env [18]float64 // +0x1d40
	ph [6]float64 // +0x1dd0
	hs bq // +0x1e00
	rnd *rand.Rand // +0x1e68
}

// main.voxChange (size: 120 bytes, platforms: darwin, linux, windows)
type voxChange struct {
	old VNote // +0x0
	now []VNote // +0x60
}

// main.voxMemo (size: 80 bytes, platforms: darwin, linux, windows)
type voxMemo struct {
	mu sync.Mutex // +0x0
	v *voxMap // +0x8
	base []VNote // +0x10
	patch map[uint64]*voxPatch // +0x28
	done map[string]*Src // +0x30
	asked map[string]time.Time // +0x38
	busy map[string]bool // +0x40
	hear sync.Mutex // +0x48
}

// main.voxPatch (size: 56 bytes, platforms: darwin, linux, windows)
type voxPatch struct {
	at int // +0x0
	l []float32 // +0x8
	r []float32 // +0x20
}

// main.voxUI (size: 312 bytes, platforms: darwin, linux, windows)
type voxUI struct {
	on bool // +0x0
	sel map[[2]float64]bool // +0x8
	src int // +0x10
	lo float64 // +0x18
	hi float64 // +0x20
	fit bool // +0x28
	mode int // +0x30
	grab VNote // +0x38
	gx float64 // +0x98
	gy float64 // +0xa0
	d float64 // +0xa8
	t float64 // +0xb0
	s float64 // +0xb8
	let float64 // +0xc0
	cut bool // +0xc8
	free bool // +0xc9
	quiet bool // +0xca
	what int // +0xd0
	hear struct { on bool; clip int; from float64; to float64 } // +0xd8
	box [4]float64 // +0xf8
	roll float64 // +0x118
	was float64 // +0x120
	asked map[int]bool // +0x128
	prog atomic.Int64 // +0x130
}

// main.waveCols (size: 48 bytes, platforms: darwin, linux, windows)
type waveCols struct {
	p *peaks // +0x0
	used int // +0x8
	j0 int // +0x10
	v []float32 // +0x18
}

// main.way (size: 104 bytes, platforms: darwin, linux, windows)
type way struct {
	order int // +0x0
	shift int // +0x8
	co []int32 // +0x10
	res []int32 // +0x28
	part int // +0x40
	ks []int // +0x48
	size int // +0x60
}

// main.wire (size: 16 bytes, platforms: darwin, linux, windows)
type wire interface {
	Close() error
	Read([]uint8) (int, error)
	SetDeadline(time.Time) error
	Write([]uint8) (int, error)
}

// main.zipEnt (size: 72 bytes, platforms: darwin, linux, windows)
type zipEnt struct {
	name string // +0x0
	raw []uint8 // +0x10
	off int64 // +0x28
	c int64 // +0x30
	u int64 // +0x38
	store bool // +0x40
	on bool // +0x41
}

// main.zone (size: 72 bytes, platforms: darwin, linux, windows)
type zone struct {
	key int // +0x0
	L []float32 // +0x8
	R []float32 // +0x20
	a int // +0x38
	b int // +0x40
}

