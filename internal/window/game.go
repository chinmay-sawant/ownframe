package window

import (
	"context"
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/debugtag"
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/skialess/ebiten/replay"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// NewGame returns the screen loop Run and BindMobile use.
// The ctx is run-scoped: stored once with its cancel, never per request.
func NewGame(ctx context.Context, app host.Screen) ebiten.Game {
	return newShell(ctx, app)
}

// newShell builds the shell NewGame and NewGameWithOptions share, so
// neither needs a type assertion on the game value.
func newShell(ctx context.Context, app host.Screen) *shell {
	ebiten.SetVsyncEnabled(false)
	if ctx == nil {
		ctx = context.Background()
	}
	ctxDone := ctx.Done()
	runCtx, cancel := context.WithCancel(ctx)

	width, height := 0, 0
	if app != nil {
		width, height = app.Size()
	}

	game := &shell{
		app:        app,
		ctx:        runCtx,
		ctxDone:    ctxDone,
		cancel:     cancel,
		chords:     newChordWatch(),
		watched:    newKeyWatch(),
		pageZoom:   1,
		dev:        devState{watch: newKeyWatch(), mobile: mobileDevTools},
		pendingW:   width,
		pendingH:   height,
		screenW:    width,
		screenH:    height,
		outerW:     width,
		outerH:     height,
		perf:       perfEnabled(app),
		a11yOrigin: ebiten.WindowPosition,
		// Drag tracing stays out of shipped builds: the build tag gates
		// it like the pacing debug output, and the variable gates a run.
		dragTrace: debugtag.Enabled && os.Getenv("OWNFRAME_DRAG_DEBUG") != "",
	}
	game.wirePerf()
	game.imeInit()
	game.initA11y()
	game.configureTouchScroll()

	return game
}

type shell struct {
	renderer    replay.Renderer
	bypass      directBypass
	transparent bool
	interactive func(int, int) bool
	draggable   func(int, int) bool
	perf        bool
	perfOption  bool
	perfHooks   perfHooks
	// debugEnabled serves the profiling snapshot on DebugAddr. Set once
	// before the loop when a debug build starts its listener; the game
	// thread reads it, the HTTP thread only loads debugSnapshot.
	debugEnabled bool
	// debugSnapshot is the last published profiling copy. The game thread
	// stores fresh immutable copies, the HTTP thread loads them, so no
	// mutex guards the frame path.
	debugSnapshot atomic.Pointer[windowDebugState]
	debugDisplay  *layout.Display
	// debugLast throttles snapshot publishes. Game thread only.
	debugLast    time.Time
	windowDrag   windowDrag
	nativeCursor nativeWindowDrag
	passthrough  bool
	app          host.Screen
	input        tickInput
	// ctx is run-scoped, set once in NewGame and never per request.
	// Ebiten Update/Draw take no ctx, so storage is forced.
	ctx context.Context
	// ctxDone is the caller's done channel. A background context has none,
	// so no watcher is started for hosts that cannot observe cancellation.
	ctxDone <-chan struct{}
	// cancel releases ctx; set once with ctx, never replaced.
	cancel         context.CancelFunc
	img            *ebiten.Image
	srcImg         image.Image
	sliceImg       *ebiten.Image
	sliceRect      image.Rectangle
	scaleBuf       *ebiten.Image
	surface        paintSurface
	display        *layout.Display
	viewportSticky bool
	// sticky is the last sticky projection, reused while stickyFrom matches.
	sticky     *layout.Display
	stickyFrom stickyKey
	// stickyBuf is the projected copy that scrolling rewrites.
	stickyBuf     *layout.Display
	stickyBufFrom *layout.Display
	stickyBufGen  uint64
	// stickyComp splits z-order-safe sticky displays into a cached non-sticky
	// base and a tiny per-scroll sticky overlay on surfaceViewport.
	stickyComp stickyOverlayState
	// drawSyncErr is a sync failure from Draw. Update reports it, because
	// Draw cannot return an error.
	drawSyncErr     error
	fallback        bool
	bitmapView      bitmapView
	orderCache      orderCache
	fixedCache      fixedCacheState
	seq             uint64
	displayLayerGen uint64
	contentW        int
	contentH        int
	contentGen      uint64
	chars           []rune
	chords          chordWatch
	watched         keyWatch
	pendingW        int
	pendingH        int
	screenW         int
	screenH         int
	// outerW and outerH are the page area in real window pixels. pendingW
	// and screenW are in layout pixels: that area divided by the zoom.
	// Window placement, maximize, and resize calls take the real size.
	outerW int
	outerH int
	// zoomDst is the real-resolution page surface while a zoomed frame draws;
	// zoomLayer is the layout-sized layer the chrome draws into and Draw
	// scales onto it. Both are nil at 100% zoom.
	zoomDst   *ebiten.Image
	zoomLayer *ebiten.Image
	// zoomPaint is what the last zoomed page paint drew, and zoomClean says
	// the next one would draw the same pixels, so the window may idle.
	zoomPaint zoomPaintKey
	zoomClean bool
	// directPaint is what the last direct replay drew, and directClean says
	// it drew what the replay before it drew, so the window may idle.
	directPaint zoomPaintKey
	directClean bool
	// laidZoom is the zoom the last Layout call applied.
	laidZoom float64
	// zoomSwitched marks a zoom change the next resize commits at once,
	// without waiting out the drag throttle.
	zoomSwitched bool
	scrollX      int
	scrollY      int
	scrollMotion touchScrollMotion
	smoothScroll smoothScrollState
	// redrawX/Y are offsets the display was built with.
	redrawX  int
	redrawY  int
	dragAxis int
	dragGrab float64
	hold     longPressWatch

	mouseDown  bool
	pageZoom   float64
	dragActive bool
	textSel    textSelectState
	gestureState
	pace             paceState
	menu             menuState
	cursor           ebiten.CursorShapeType
	setCursor        func(ebiten.CursorShapeType)
	setCursorMode    func(ebiten.CursorModeType)
	cursorPic        cursorOverlay
	readFullscreen   func() bool
	applyFullscreen  func(bool)
	moving           bool
	monitorFit       windowFit
	lastRelayout     time.Time
	cursorX, cursorY int
	hover            hoverState
	scrollHover      scrollHover

	lastPoll time.Time
	lastNote string
	viewport viewportState
	partial  partialState
	frame    frameState
	// frameOptIn is set in Update; Draw may run without Update.
	frameOptIn bool
	dev        devState
	ime        imeState
	imeMove    imeMove
	a11y       a11yHost
	a11yOrigin func() (int, int)
	commits    uint64
	skipped    uint64
	// placementID remembers the window rect across launches; empty disables.
	placementID        string
	lastPlacement      windowPlacement
	lastPlacementValid bool
	lastPlacementSave  time.Time
	// dragTrace logs one drag line per applied move. Dev-only: set from
	// OWNFRAME_DRAG_DEBUG with the ownframe_debug build tag.
	dragTrace   bool
	windowTrace windowTraceState
	titlebar    titlebarState
}

// gestureState holds the shell's drag and key-chord tracking. The shell embeds
// this state; the game loop owns its fields.
type gestureState struct {
	gesture       pointerDrag
	touchCanceled bool
	fingers       touchGesture
	touchAct      touchAllowed // touch-action locked where the first finger went down
	touchActOn    bool
	tabEaten      bool
	f11Eaten      bool
	clicks        clickWatch
	dragX, dragY  float64
}

// roles narrows shell.app to what each call site needs. Entry points
// keep host.Screen for compat; pointer, keyboard, and clipboard code
// routes through one role so fakes implement roles, not the surface.
func (s *shell) ptr() host.Pointer    { return s.app }
func (s *shell) kbd() host.Keyboard   { return s.app }
func (s *shell) clip() host.Clipboard { return s.app }

// cleanLog strips CR/LF so reload text cannot forge stderr lines.
func cleanLog(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.ReplaceAll(s, "\n", " ")
}

func (s *shell) updatePassthrough() {
	if s.interactive == nil {
		return
	}
	x, y := s.cursorPosition()
	pass := !s.windowDrag.active && !s.interactive(x, y)
	if pass != s.passthrough {
		ebiten.SetWindowMousePassthrough(pass)
		s.passthrough = pass
	}
}

// syncImage follows the page after each Redraw. A display-list page keeps
// its operations and drops any bitmap; any other page keeps one Ebiten image
// built from its picture. The old image is disposed when it is replaced.
func (s *shell) syncImage() error {
	s.syncA11y()
	if s.built() {
		return nil
	}

	front := host.SelectFront(s.app)
	if front.Display != nil {
		s.setDisplay(front.Display)
		s.pullScroll()

		return nil
	}

	if front.Image == nil {
		return errNoImage
	}

	const maxAtlasBitmapSide = 2048
	s.disposeImage()

	if s.display != nil {
		s.renderer.EvictDisplay(s.display)
	}
	s.evictStickyBuf()
	s.evictStickyOverlay()
	b := front.Image.Bounds()
	if b.Dx() <= maxAtlasBitmapSide && b.Dy() <= maxAtlasBitmapSide {
		s.img = ebiten.NewImageFromImage(front.Image)
	} else {
		// Tall/wide fallback bitmaps exceed Ebiten's GPU atlas limit; keep the
		// Go image and upload only the visible viewport slice in drawBitmapPage.
		s.srcImg = front.Image
	}
	s.display = nil
	s.textSel.invalidate()
	s.viewportSticky = false
	s.fallback = true
	s.seq = front.Generation
	s.pullScroll()

	return nil
}

// built reports that the cached artifact came from the page's current
// generation at the size the page committed, so no rebuild is needed.
func (s *shell) built() bool {
	if s.app.Generation() != s.seq || (s.img == nil && s.srcImg == nil && s.display == nil) {
		return false
	}

	w, h := s.app.Size()
	cw, ch := s.canvasSize()

	return cw == w && ch == h
}

func (s *shell) setDisplay(display *layout.Display) {
	s.viewportSticky = layout.HasViewportSticky(display)
	// Evict when the display pointer or its content generation changed. Only
	// screens implementing layerGenerator distinguish content changes from
	// no-op hover commits on the exact same *layout.Display.
	layerGen, hasLayerGen := uint64(0), false
	if src, ok := s.app.(layerGenerator); ok {
		layerGen, hasLayerGen = src.LayerGeneration(), true
	}
	sameContent := hasLayerGen && layerGen != 0 && s.display == display && s.displayLayerGen == layerGen
	if s.display != nil && !sameContent {
		s.renderer.EvictDisplay(s.display)
		s.evictStickyBuf()
		s.evictStickyOverlay()
	} else if !s.viewportSticky {
		s.evictStickyBuf()
		s.evictStickyOverlay()
	}
	s.disposeImage()
	s.display = display
	s.displayLayerGen = layerGen
	s.img = nil
	s.fallback = false
	s.seq = s.app.Generation()
	if !sameContent {
		s.textSel.rebind(s.display, s.seq, s.displayLayerGen)
	}
	s.markRedrawOffset()
}

// markRedrawOffset records the scroll offset the current display was built
// with, so viewport-pinned layers can be drawn against it.
func (s *shell) markRedrawOffset() {
	if observer, ok := s.app.(host.ScrollObserver); ok {
		s.redrawX, s.redrawY = observer.ScrollOffset()
	}
}

// disposeSurfaces releases every GPU buffer the shell owns once the run loop
// ends: the title bar canvas, tile grid, viewport buffers, scale buffer, the
// retained image, and the bitmap fallback view. It is idempotent.
func (s *shell) disposeSurfaces() {
	if s.titlebar.canvas != nil {
		s.titlebar.canvas.Deallocate()
		s.titlebar.canvas = nil
	}
	s.dropTiles()
	s.disposeViewport()
	s.disposeFixedCache()
	s.dropScaleBuf()
	s.disposeImage()
	s.evictStickyBuf()
	s.evictStickyOverlay()
	if s.zoomLayer != nil {
		s.zoomLayer.Deallocate()
		s.zoomLayer = nil
	}
	s.zoomDst = nil
	if s.bitmapView.img != nil {
		s.bitmapView.img.Deallocate()
	}
	s.bitmapView = bitmapView{}
}

func (s *shell) disposeImage() {
	if s.img != nil {
		s.img.Deallocate()
		s.img = nil
	}
	if s.sliceImg != nil {
		s.sliceImg.Deallocate()
		s.sliceImg = nil
	}
	s.srcImg = nil
	s.sliceRect = image.Rectangle{}
}
