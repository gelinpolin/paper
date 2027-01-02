// Package shell is the only place that knows MyGo's UI.
//
// It mounts the editor, turns a projection into the editor's replacements,
// line styles and token faces, and binds the window's shortcuts. The Markdown
// and projection packages under it never import ui, style or editor.View, so a
// MyGo major version changes this package alone.
package shell

import (
	"errors"
	"log"
	stdmath "math"
	"net/url"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/i18n"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/math"
	"github.com/gelinpolin/paper/internal/projection"
	work "github.com/gelinpolin/paper/internal/workspace"
)

var (
	page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0), s.Direction(s.Vertical))
	// workspace is the outline and the editor side by side; the status row
	// sits under the editor alone, so it always spans the editing column.
	workspace = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Direction(s.Horizontal), s.Position(s.Relative))
	editorCol = s.Of(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Direction(s.Vertical))
	fill      = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	statusRow = s.Of(s.Direction(s.Horizontal), s.Gap(16), s.Padding(4, 12), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	// small keeps every status text on one line: it elides rather than
	// wrapping, and gives way to the fixed parts as the window narrows.
	small = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	grow  = s.Grow(1)

	// sidebarPane is the sidebar surface beside the editor, its right edge
	// separating the two. Its width is the app's resizable sidebarWidth
	// signal (default 220 DIP); sidebarView adds the reactive Width. It holds
	// the Outline/Files tab row and the chosen panel; the panel's own look
	// supplies padding and scrolling.
	sidebarPane = s.Of(s.Height(s.Fill), s.MinHeight(0), s.NoShrink(true),
		s.Direction(s.Vertical), s.Background(s.Palette.Surface),
		ui.Animate(controlTransition),
		s.Enter(s.Opacity(0), s.X(-8)), s.Exit(s.Opacity(0), s.X(-8)))
	// sidebarResizeHandle is the invisible 6 DIP hit target straddling the
	// sidebar's right edge. It follows the width signal; its centered accent
	// line shows on hover/drag. It is absolutely positioned in workspace so
	// the 220 DIP pane and the editor's starting edge stay exact.
	sidebarResizeHandleStyle = s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0),
		s.Width(sidebarResizeGrip), s.ZIndex(1), s.Cursor(s.CursorResizeEW),
		s.Hover(s.Background(s.Palette.Accent)),
		ui.Animate(controlTransition),
		s.Enter(s.Opacity(0), s.X(-8)), s.Exit(s.Opacity(0), s.X(-8)))
	// sidebarTabs is the MyGo Tabs row along the bottom of the sidebar. Its
	// tabs share the sidebar width equally; a top hairline separates the tab
	// strip from the chosen panel.
	sidebarTabs = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(0),
		s.Width(s.Fill), s.Padding(2, 6, 2, 6), s.NoShrink(true),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	// outlinePanel fills the area below the tab strip; ui.Sidebar supplies
	// the surface, padding and scrolling look.
	outlinePanel = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	noHeadings = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(6, 8))
	// sidebarToggle is the status bar's single Sidebar switch: a plain icon
	// with no fill or border. Checked uses the accent colour while the
	// sidebar is showing.
	sidebarToggle = s.Of(s.Padding(2), s.Radius(4),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.TextColor(s.Palette.Text)),
		s.Pressed(s.TextColor(s.Palette.Accent)),
		s.Checked(s.TextColor(s.Palette.Accent)),
		ui.Animate(quickTransition))
	// outsideNotice is the persistent status-bar badge shown while the
	// active document lives outside the configured workspace.
	outsideNotice = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(1, 6), s.Radius(9),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.Danger), s.FontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true), s.NoShrink(true))
)

const (
	// outlineWidth is the default sidebar width (220 DIP).
	outlineWidth float32 = 220
	// Sidebar resizing bounds and step in DIPs; the default is outlineWidth.
	// The effective width also leaves sidebarMinEditorWidth for the editor in
	// narrow windows, while the stored width stays within the static range.
	sidebarMinWidth       float32 = 140
	sidebarMaxWidth       float32 = 480
	sidebarMinEditorWidth float32 = 160
	sidebarResizeStep     float32 = 10
	sidebarResizeGrip     float32 = 6
	// outlineIndentStep is how much deeper each heading level starts.
	outlineIndentStep = 12
	// documentFontSize is the default body text size in DIPs shared by the
	// editor, table cells, inline math and scripts; headings scale from it.
	documentFontSize float32 = 16
	// scriptSizeScale and the two shifts proportion <sup>/<sub> text to the
	// body font.
	scriptSizeScale  float32 = 0.72
	scriptSuperShift float32 = 0.30
	scriptSubShift   float32 = -0.18
)

// App is one document in one window.
type App struct {
	doc    *document.Document
	st     *editor.State
	mode   projection.Mode
	status *ui.Signal[string]

	// host is the file lifecycle in bound mode (MyGo Document in production,
	// a fake in tests); nil keeps the standalone document save path. hostState
	// is the bound file status shown by the status bar. pushedVersion avoids
	// pushing an unchanged snapshot back to the host.
	host          FileHost
	hostState     *ui.Signal[FileState]
	pushed        bool
	pushedVersion uint64
	// media chooses image files natively when bound; nil keeps the inline
	// image placeholder shortcut behavior.
	media MediaHost
	// removeCreated rolls back files copied by a failed image batch; nil uses
	// assets.RemoveCreated (tests inject a failure to check status wording).
	removeCreated func(docPath string, created []string) []error
	// openLocalLink opens local file links through the desktop host; nil
	// reports a status message instead.
	openLocalLink LocalLinkOpener
	// pendingAnchor is a heading line a newly opened/activated document
	// should scroll to once mounted. pendingAnchorSet avoids a sentinel line.
	pendingAnchor    int
	pendingAnchorSet bool

	// revision changes when the file's saved state does, so the filename's
	// unsaved mark follows a save: Buffer.MarkSaved does not change the
	// buffer version that mark otherwise reads.
	revision *ui.Signal[uint64]

	// parsed and runs are the projection's source: rebuilt by Apply, read by
	// the command shortcuts and the tokenizer. Everything runs on the UI
	// thread, so they need no lock. parsedVersion guards parsed and the
	// parse-derived caches below: unchanged source reuses them and any edit
	// falls back to a full parse.
	parsed        *markdown.Doc
	parsedVersion uint64
	parsedValid   bool
	runs          [][]projection.Run
	// codeTokens holds, per source line, the syntax tokens of a fenced code
	// block whose language MyGo's tokenizers know; nil lines keep runs. The
	// cache reuses token lists for blocks whose language, prefixes and text
	// did not change across parses.
	codeTokens [][]editor.Token
	codeCache  codeTokenCache
	// markRanges are paired <mark> text spans; TextBackgrounds combines them
	// with the link under a held Cmd.
	markRanges []markdown.Range
	// defsText is DefinitionsText derived once per parse for table cells.
	defsText string
	// quoteLines are source lines inside a block quote whose plain text is
	// drawn in the muted comment face; code block lines are excluded.
	quoteLines []bool

	// onSaved runs after a successful save, for the recovery copy to discard.
	onSaved func()

	// hint is the destination of the link under the pointer, shown while the
	// pointer is on it, and hoverLink the link's bytes, filled while Cmd is
	// held over it. linkLabels are the visible label ranges from Apply, used
	// to underline the whole link rather than MyGo's pointer word.
	hint       *ui.Signal[string]
	hoverLink  *ui.Signal[markdown.Range]
	linkLabels []markdown.Range

	// outline is the headings Apply derived from the last parse.
	// outlineChosen is the outline panel's selected item, which a click sets
	// and the scroll effect follows; it is cleared whenever the outline
	// panel hides or the Files tab is chosen.
	outline       *ui.Signal[[]markdown.OutlineEntry]
	outlineChosen *ui.Signal[string]
	// outlinePressed is the ID of the row a pointer pressed, empty for none.
	// The scroll effect gives the keyboard back to the editor only for that
	// row; a keyboard or assistive choice leaves the sidebar focused, so its
	// arrows and letters keep browsing the list. A press that does not become
	// a choice clears itself on the next frame.
	outlinePressed string

	// sidebarVisible and sidebarTab are the one sidebar slot: a single
	// visible surface whose tab is Outline or Files. sidebarTabNotified
	// records the tab whose activation side effects already ran, so a
	// ui.Tabs click (which writes sidebarTab itself) applies them once.
	sidebarVisible     *ui.Signal[bool]
	sidebarTab         *ui.Signal[int]
	sidebarTabNotified int
	// sidebarWidth is the resizable sidebar width in DIPs (default
	// outlineWidth, clamped sidebarMinWidth..sidebarMaxWidth). sidebarDrag
	// holds the pointer gesture while the divider handle is dragged; only
	// its release reports a preference change, so dragging never writes
	// settings.json on every motion event.
	sidebarWidth   *ui.Signal[float32]
	workspaceWidth *ui.Signal[float32]
	sidebarDrag    sidebarResizeDrag

	// onWorkspaceEdit runs when this app creates, renames, moves, deletes or
	// refreshes a workspace entry, so sibling document tabs can reload their
	// own tree snapshots. onWorkspaceRename hears the old and new path of a
	// successful workspace rename or move so open tabs, recovery copies and
	// their sessions follow it.
	onWorkspaceEdit   func()
	onWorkspaceRename func(oldPath, newPath string)

	// docCommands are the window-level document tab shortcuts (Quick Open,
	// next/previous tab, reopen closed tab), wired by the workbench.
	docCommands DocumentCommands

	// File-tree sidebar state: the workspace folder and its lazily loaded
	// directory listing, the expanded directory keys, the selected row path
	// and the last load error. Only the root and expanded folders are read,
	// each on a worker goroutine; treeRoots and its loaded Children are read
	// through treeVersion so the tree rebuilds when a listing lands. The tree
	// never edits a document buffer.
	workspaceRoot  *ui.Signal[string]
	workspaceError *ui.Signal[string]
	// workspaceErr keeps the structured cause of workspaceError so a live
	// language change can re-localize the message shown in the Files panel.
	workspaceErr  workspaceErrorState
	treeVersion   *ui.Signal[uint64]
	treeRoots     []work.Entry
	treeExpanded  *ui.Set[string]
	treeChosen    *ui.Signal[string]
	treeDropHover *ui.Signal[string]
	// treeLoadedDirs holds the directories whose children are materialized in
	// treeRoots for treeRootPath (the root included); treeLoadingDirs holds
	// the directories with a listing request in flight. treePending counts
	// in-flight listings, treeLoadGen invalidates results from a superseded
	// workspace/refresh, and treeWG lets tests wait for running listings.
	treeRootPath      string
	treeRootAttempted bool
	treeRootPending   bool
	treeRootLoading   bool
	treeLoadedDirs    map[string]bool
	treeLoadingDirs   map[string]bool
	treePending       int
	treeLoadGen       uint64
	treeWG            sync.WaitGroup
	// treeReveal is a path the tree should select as soon as its ancestors
	// and row are loaded (the bound document after startup or a reload).
	// treeValidateChosen asks refresh to clear a chosen row that vanished.
	treeReveal         string
	treeValidateChosen bool
	// treeResultStatus and treeResultReportErr carry the optimistic status of
	// a workspace refresh/open until its root listing settles.
	treeResultStatus    string
	treeResultReportErr bool
	// listDir is the directory listing seam tests replace to gate or count
	// loads; nil uses work.ListDir. It is read on the UI thread before a
	// worker starts, never inside the worker.
	listDir        func(string) ([]work.Entry, error)
	workspaceHost  WorkspaceHost
	onPrefs        func(Preferences)
	zoom           float32
	fontSize       float32
	theme          string
	languageChoice string
	lang           string
	applyingPrefs  bool

	// The in-window name prompt for New File, New Folder and Rename.
	promptOpen    *ui.Signal[bool]
	promptTitle   *ui.Signal[string]
	promptValue   *ui.Signal[string]
	promptError   *ui.Signal[string]
	promptConfirm *ui.Signal[string]
	promptMode    promptMode
	promptTarget  string

	// images reads and decodes block images off the UI thread; mermaid renders
	// diagram previews there. ctx and editor are what a finished job posts
	// through to refresh them.
	images  *imageLoader
	mermaid *diagramLoader
	// math typesets TeX formulas off the UI thread; mathHeights and
	// mathCodeHeights keep a block's last ready height across edits and moves.
	math            *mathLoader
	mathHeights     map[int]float32
	mathCodeHeights map[string]float32
	// diagramHeights and diagramCodeHeights are the last ready heights of the
	// diagrams, by fence line and by code. An edit keeps the line's height and
	// a move keeps the code's until the new render arrives, so the page does
	// not collapse while typing or shifting.
	diagramHeights     map[int]float32
	diagramCodeHeights map[string]float32
	// diagramEpoch invalidates reactive Mermaid zoom/pan styles and labels
	// without rebuilding the block or touching the source. diagramStates
	// holds each diagram's derived inline zoom/pan and diagramFull its
	// modal full-screen viewer.
	diagramEpoch    *ui.Signal[uint64]
	diagramStates   map[string]*diagramMotion
	diagramFullOpen *ui.Signal[bool]
	diagramFull     diagramFullState
	// imageViewerOpen and imageViewer hold the modal block-image viewer's
	// derived zoom/pan state; view operations never edit source or selection.
	imageViewerOpen *ui.Signal[bool]
	imageViewer     imageViewerState
	// hoverDiagram is the inline Mermaid diagram under the pointer, so the
	// editor's scroll events can scale it on Ctrl/Cmd + wheel.
	hoverDiagram *diagramMotion
	ctx          *ui.Context
	editor       ui.Element
	mounted      bool
	// mountSeq identifies the current Mount; a cleanup from an earlier mount
	// (for example the branch a DynamicOn replaces when the language changes)
	// must not suspend the view mounted in its place.
	mountSeq uint64
	// viewReusable marks a tab app whose view may be unmounted and mounted
	// again while the document stays open. Unmounting then suspends the view
	// and keeps the background loaders alive until Close.
	viewReusable bool
	// scrollAnim drives programmatic viewport motion on the frame clock;
	// scrollActive gates the effect so unrelated frames never write scroll.
	scrollAnim   *ui.Animated
	scrollActive bool

	// cell is the table cell being edited, nil when the rendered grid is
	// showing alone. cellState is its small MyGo editor, whose inline
	// projection hides markers and styles runs; every change writes the
	// tracked cell source range through the buffer. cellSeq names the
	// current activation so stale callbacks cannot act.
	cell      *tableCursor
	cellState *editor.State
	cellRuns  [][]projection.Run
	cellEpoch *ui.Signal[uint64]
	cellView  ui.Element
	// cellFocusPending focuses the active cell view only when it is newly
	// drawn after activation, never on a later rebuild that could steal focus
	// from a modal dialog.
	cellFocusPending bool
	menuAt           ui.Point
	cellStart        int
	cellEnd          int
	cellWritten      string
	cellSeq          uint64
	// hoverCell is the table cell under the pointer, which is the target of
	// the editor's context menu when a right-click reaches the editor root.
	hoverCell    tableCursor
	hoverCellSet bool
	// tableScroll remembers each table's inner scroll offset across Apply
	// frames, keyed by the table's first line; it tracks both vertical
	// (tall tables) and horizontal (wide tables) scrolling.
	tableScroll map[int]*ui.ScrollState
	// tableExpanded records tables the user explicitly collapsed, keyed by
	// the table's first line (absent means the default expanded height).
	// Like scroll offsets and column widths it is session-only derived UI
	// state; the Markdown source never changes.
	tableExpanded map[int]bool
	// tableWidths holds each table's derived column layout by first line.
	// Custom widths are UI state only; the Markdown table has no width
	// syntax and its bytes never change when a column is resized.
	tableWidths      map[int]*tableColumnLayout
	tableLayoutEpoch *ui.Signal[uint64]
	// tableDrag is the active row/column reorder or column resize gesture.
	tableDrag tableDragState
	// tableSel is a multi-cell table selection while no cell is being edited;
	// tablePress/tableGesture track a pointer press that may become a drag.
	tableSel          *tableSelection
	tablePress        *tableCursor
	tableGesture      bool
	tablePressWindow  ui.Point
	suppressCellClick bool
	// tableCells maps each rendered cell to its element for drag hit-testing.
	tableCells map[tableCursor]ui.Element
	// tableView holds each rendered table's scroll box, keyed by the table's
	// first line, so keyboard navigation can scroll the focused cell into view.
	tableViews map[int]ui.Element
	// sourceMode shows the raw Markdown source without projection (Source Code
	// Mode, Ctrl/Cmd+/). It is derived UI state; the buffer is
	// unchanged and toggling it off rebuilds the same projection.
	sourceMode bool

	// typewriterMode keeps the newest caret's line at the viewport center and
	// focusMode mutes editor text outside the active block (paragraph/leaf
	// block around the caret). Both are derived view state persisted through
	// Preferences; neither edits the source. typewriterW/typewriterH remember
	// the viewport size the typewriter effect last centered for, so a resize
	// recenters immediately while caret moves and edits keep the glide.
	// typewriterWake is bumped when a guard (table cell/grid selection, modal
	// or overlay) is released so the mount effect re-checks without waiting
	// for a source or selection change.
	typewriterMode bool
	focusMode      bool
	typewriterW    float32
	typewriterH    float32
	typewriterWake *ui.Signal[uint64]
}

// New returns an app editing doc, revealing syntax a construct at a time.
func New(doc *document.Document) *App {
	a := &App{
		doc: doc,
		st: &editor.State{
			Buffer: doc.Buffer(), Font: editor.Font{Size: documentFontSize},
			SoftWrap: true, LineNumbers: editor.LineNumbersOff,
			// Keep the pre-upgrade appearance: draw invisible and non-U+0020
			// spacing characters as the font does instead of warning marks.
			NoInvisibleCharacters: true,
			// Glide the caret over short moves; MyGo snaps under Reduce Motion.
			SmoothCaret: true,
		},
		mode:               projection.RevealSpan,
		status:             ui.NewSignal(""),
		hostState:          ui.NewSignal(FileState{}),
		revision:           ui.NewSignal[uint64](0),
		hint:               ui.NewSignal(""),
		hoverLink:          ui.NewSignal[markdown.Range](markdown.Range{}),
		images:             newImageLoader(),
		mermaid:            newDiagramLoader(),
		math:               newMathLoader(),
		mathHeights:        map[int]float32{},
		mathCodeHeights:    map[string]float32{},
		diagramHeights:     map[int]float32{},
		diagramCodeHeights: map[string]float32{},
		diagramEpoch:       ui.NewSignal[uint64](0),
		diagramStates:      make(map[string]*diagramMotion),
		diagramFullOpen:    ui.NewSignal(false),
		imageViewerOpen:    ui.NewSignal(false),
		typewriterWake:     ui.NewSignal[uint64](0),
		cellEpoch:          ui.NewSignal[uint64](0),
		tableScroll:        make(map[int]*ui.ScrollState),
		tableViews:         make(map[int]ui.Element),
		tableExpanded:      make(map[int]bool),
		tableWidths:        make(map[int]*tableColumnLayout),
		tableLayoutEpoch:   ui.NewSignal[uint64](0),
		outline: ui.NewSignalFunc[[]markdown.OutlineEntry](nil,
			func(a, b []markdown.OutlineEntry) bool { return slices.Equal(a, b) }).OwnedWrite(),
		sidebarVisible:  ui.NewSignal(false),
		sidebarTab:      ui.NewSignal(sidebarTabOutlineIndex),
		sidebarWidth:    ui.NewSignal(outlineWidth),
		workspaceWidth:  ui.NewSignal[float32](0),
		outlineChosen:   ui.NewSignal(""),
		workspaceRoot:   ui.NewSignal(""),
		workspaceError:  ui.NewSignal(""),
		treeVersion:     ui.NewSignal[uint64](0),
		treeExpanded:    ui.NewSet[string](),
		treeLoadedDirs:  make(map[string]bool),
		treeLoadingDirs: make(map[string]bool),
		treeChosen:      ui.NewSignal(""),
		treeDropHover:   ui.NewSignal(""),
		workspaceHost:   nil,
		zoom:            1,
		fontSize:        documentFontSize,
		theme:           ThemeSystem,
		languageChoice:  i18n.System,
		lang:            i18n.Resolve(i18n.System),
		promptOpen:      ui.NewSignal(false),
		promptTitle:     ui.NewSignal(""),
		promptValue:     ui.NewSignal(""),
		promptError:     ui.NewSignal(""),
		promptConfirm:   ui.NewSignal(""),
	}
	a.st.Theme = a.editorTheme()
	doc.Buffer().SetLanguage(&editor.Language{
		Name: "Markdown",
		Tokenizer: editor.HighlighterFunc(func(editor.Snapshot, func()) editor.Highlighter {
			return &faces{a: a}
		}),
	})
	return a
}

// SetViewReusable marks this App as a document tab whose view may be
// unmounted and mounted again while the document stays open. Unmounting then
// suspends the view and keeps the background loaders alive; the caller must
// call Close when the tab is finally removed.
func (a *App) SetViewReusable(reusable bool) { a.viewReusable = reusable }

// Close releases the background loaders after this App leaves its window. It
// is safe to call more than once; background results finishing afterwards do
// not post.
func (a *App) Close() {
	a.images.close()
	a.mermaid.close()
	a.math.close()
}

// clearView drops the retained view-scoped state while keeping the
// document, undo history, signals and background loaders. It is shared by
// suspending an inactive tab and remounting the same app on a live language
// change.
func (a *App) clearView() {
	a.ctx = nil
	a.editor = ui.Element{}
	a.cell = nil
	a.cellState = nil
	a.cellRuns = nil
	a.cellView = ui.Element{}
	a.cellFocusPending = false
	a.cellSeq++
	a.cellWritten = ""
	a.tableSel = nil
	a.tablePress = nil
	a.tableGesture = false
	a.tableDrag = tableDragState{}
	a.suppressCellClick = false
	a.hoverCell = tableCursor{}
	a.hoverCellSet = false
	a.tableViews = make(map[int]ui.Element)
	a.tableCells = make(map[tableCursor]ui.Element)
	a.tableScroll = make(map[int]*ui.ScrollState)
	a.outlinePressed = ""
	a.scrollActive = false
	a.sidebarDrag = sidebarResizeDrag{}
	if a.scrollAnim != nil {
		a.scrollAnim.Stop()
	}
}

// suspendView drops the retained view state when the branch showing this app
// goes away (a document tab switch or window close). The document, undo
// history, signals and (for reusable views) loaders stay; mounting again
// rebuilds the editor and projection from the same buffer.
func (a *App) suspendView(seq uint64) {
	if seq != a.mountSeq || !a.mounted {
		return
	}
	a.mounted = false
	a.clearView()
	if !a.viewReusable {
		a.Close()
	}
}

// State returns the editor's state, for the view and for tests.
func (a *App) State() *editor.State { return a.st }

// focusEditor gives the keyboard to the mounted editor when there is one. It
// is used after a view rebuild (a live language change) invalidated a dialog's
// saved focus-return target.
func (a *App) focusEditor() {
	if a == nil || !a.mounted || !a.editor.Valid() {
		return
	}
	a.editor.Focus()
}

// ActiveCellState returns the editor state of the active table cell, or nil
// when no table cell is being edited. A foreground edit may still sit only in
// this cell editor until the cell commits or ExportSource flushes it.
func (a *App) ActiveCellState() *editor.State { return a.cellState }

// Document returns the document being edited.
func (a *App) Document() *document.Document { return a.doc }

// Status returns the message the status bar shows.
func (a *App) Status() string { return a.status.Get() }

// t translates a user-interface message into the app's interface language.
func (a *App) t(key string) string { return i18n.T(a.lang, key) }

// tf formats a translated user-interface message with fmt.Sprintf verbs.
func (a *App) tf(format string, args ...any) string { return i18n.F(a.lang, format, args...) }

// SetStatus shows a message in the status bar.
func (a *App) SetStatus(msg string) { a.status.Set(msg) }

// SetOnSaved sets what runs after a successful save.
func (a *App) SetOnSaved(fn func()) { a.onSaved = fn }

// Mount builds the window's view. It runs once: the editor is a retained
// element, and the projection is an effect that runs again when the text or
// the selections change. A live language change remounts the same app while
// its previous branch is still mounted; that path first commits any pending
// table-cell text and drops the old view state (without closing reusable
// loaders or touching the document/undo history) so the new mount rebuilds
// everything in the current language.
func (a *App) Mount() {
	if a.mounted {
		a.flushCell()
		a.clearView()
		a.refreshLanguageText()
	}
	ctx := ui.Current()
	a.mountSeq++
	seq := a.mountSeq
	a.ctx = ctx
	a.mounted = true
	ui.OnCleanup(func() { a.suspendView(seq) })
	if a.st != nil {
		a.st.Font.Size = a.bodyFontSize()
	}
	a.applyThemePreference()
	if z := clampZoom(a.zoom); z != 1 {
		ctx.SetZoom(z)
	}
	// Post closures capture ctx, not a.ctx: a background decode or render may
	// finish while this tab's view is suspended, and the window's context is
	// still the place to clear the loader's pending-post flag on the main
	// thread. The refresh callbacks check mounted and Apply on remount catches
	// up from the cache.
	a.images.setPost(func() {
		ctx.Post(func() {
			a.images.refreshPosted()
			a.refreshImages()
		})
	})
	a.mermaid.setPost(func() {
		ctx.Post(func() {
			a.mermaid.refreshPosted()
			a.refreshDiagrams()
		})
	})
	a.math.setPost(func() {
		ctx.Post(func() {
			a.math.refreshPosted()
			a.refreshMath()
		})
	})
	// Shortcuts follow common desktop Markdown editor conventions. ui.Cmd is
	// Command on macOS and Ctrl elsewhere; platform-specific entries branch
	// where macOS and Linux/Windows use different chords.
	mac := runtime.GOOS == "darwin"
	if a.host == nil {
		// A bound window saves through MyGo's File > Save role, whose
		// Cmd/Ctrl+S accelerator is the one save shortcut; registering this
		// too could save twice. Standalone (unit test) apps have no menu.
		ui.Shortcut(ui.Cmd, ui.KeyS, a.Save)
	}
	// Format: strong, emphasis, underline, code, strike, hyperlink, image,
	// clear format.
	ui.Shortcut(ui.Cmd, ui.KeyB, a.ToggleBold)
	ui.Shortcut(ui.Cmd, ui.KeyI, a.ToggleItalic)
	ui.Shortcut(ui.Cmd, ui.KeyU, a.ToggleUnderline)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyBackquote, a.ToggleInlineCode)
	if mac {
		ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyBackquote, a.ToggleStrikethrough)
		ui.Shortcut(ui.Cmd|ui.Ctrl, ui.KeyI, a.InsertImage)
		ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyQ, a.ToggleQuote)
		ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyO, a.ToggleOrderedList)
		ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyU, a.ToggleUnorderedList)
		ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyC, a.ToggleCodeFence)
		ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyB, a.ToggleMathBlock)
		ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyT, a.InsertTable)
		ui.Shortcut(ui.Cmd|ui.Ctrl, ui.Key1, a.ToggleOutline)
	} else {
		ui.Shortcut(ui.Alt|ui.Shift, ui.Key5, a.ToggleStrikethrough)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyI, a.InsertImage)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyQ, a.ToggleQuote)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyBracketLeft, a.ToggleOrderedList)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyBracketRight, a.ToggleUnorderedList)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyK, a.ToggleCodeFence)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyM, a.ToggleMathBlock)
		ui.Shortcut(ui.Cmd, ui.KeyT, a.InsertTable)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.Key1, a.ToggleOutline)
	}
	ui.Shortcut(ui.Cmd, ui.KeyK, a.ToggleLink)
	ui.Shortcut(ui.Cmd, ui.KeyBackslash, a.ClearInlineFormat)
	// Paragraph: headings 1-6, paragraph, increase/decrease heading level.
	for level := 1; level <= 6; level++ {
		level := level
		var key ui.Key
		switch level {
		case 1:
			key = ui.Key1
		case 2:
			key = ui.Key2
		case 3:
			key = ui.Key3
		case 4:
			key = ui.Key4
		case 5:
			key = ui.Key5
		case 6:
			key = ui.Key6
		}
		ui.Shortcut(ui.Cmd, key, func() { a.SetHeading(level) })
	}
	ui.Shortcut(ui.Cmd, ui.Key0, func() { a.SetHeading(0) })
	ui.Shortcut(ui.Cmd, ui.KeyEqual, a.IncreaseHeading)
	ui.Shortcut(ui.Cmd, ui.KeyMinus, a.DecreaseHeading)
	// View: Toggle Sidebar and Outline, plus Files and zoom.
	// Zoom chords are Shift-modified so they never collide with Cmd+0
	// paragraph or Cmd+= / Cmd+- heading levels.
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyL, a.ToggleOutline)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyE, a.ToggleFileTree)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyEqual, a.ZoomIn)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyMinus, a.ZoomOut)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.Key0, a.ResetZoom)
	// View modes: F8 Focus Mode and F9 Typewriter Mode; the View
	// menu carries the same accelerators when the window has the app menu.
	ui.Shortcut(0, ui.KeyF8, a.ToggleFocusMode)
	ui.Shortcut(0, ui.KeyF9, a.ToggleTypewriter)
	// Editing helpers.
	ui.Shortcut(ui.Cmd, ui.KeyD, a.SelectWord)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyD, a.DeleteWord)
	ui.Shortcut(ui.Cmd, ui.KeyE, a.SelectScope)
	ui.Shortcut(ui.Cmd, ui.KeyJ, a.JumpToSelection)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyV, a.PastePlain)
	ui.Shortcut(ui.Cmd, ui.KeySlash, a.ToggleSourceMode)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, a.IndentBlock)
	ui.Shortcut(ui.Cmd, ui.KeyBracketRight, a.OutdentBlock)
	if mac {
		ui.Shortcut(ui.Cmd, ui.KeyH, func() { a.st.Run(editor.FindReplace) })
	}
	// Cmd+Alt+F opens the editor's replace bar on every platform. The
	// editor's own bindings use Cmd+Alt+F on macOS and Ctrl+H elsewhere,
	// so this adds the one shortcut the app promises where it is missing.
	ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyF, func() { a.st.Run(editor.FindReplace) })
	ui.Effect(func() {
		a.st.Version()
		ui.Untrack(func() struct{} {
			a.pushSnapshot()
			return struct{}{}
		})
	})
	ui.Effect(func() {
		a.cellEpoch.Get()
		st := a.cellState
		if st == nil {
			return
		}
		st.Version()
		st.Selections()
		ui.Untrack(func() struct{} {
			if a.cellState == st {
				a.syncCellEditor(st)
			}
			return struct{}{}
		})
	})
	ui.Effect(func() {
		a.st.Version()
		a.st.Selections()
		ui.Untrack(func() struct{} {
			if a.cell != nil {
				// Typing in a cell keeps the grid on screen: rebuild the
				// parse for copy and the outline, but leave the editor's
				// blocks and the field's element alone. An external buffer
				// change (undo from the editor menu, a menu command) is
				// reconciled from the source instead.
				a.reparseDerived()
				if !a.cellSourceMatches() {
					a.resyncCellFromSource()
				}
			} else {
				a.Apply()
			}
			return struct{}{}
		})
	})
	a.st.OnInput = a.onInput
	a.st.OnDefinition = a.openLink
	a.st.NoDefinitionLink = true
	if a.pendingAnchorSet && a.ctx != nil {
		ctx := a.ctx
		ctx.Post(func() { a.applyPendingAnchor() })
	}

	// Programmatic viewport motion: one derived value drives SetScrollY only
	// while a jump is active; it settles and asks for no frames at rest.
	a.scrollAnim = ui.NewAnimated(0, motionScroll)
	ui.Effect(func() {
		y := a.scrollAnim.Get()
		if a.scrollActive {
			a.st.SetScrollY(float64(y))
		}
	})
	// An input method composing owns the caret and viewport while it lasts;
	// a glide must never fight its candidate placement or reveal.
	ui.Effect(func() {
		if a.st.Composing() {
			a.cancelScrollMotion()
		}
	})

	ui.Column().Style(page).Children(func() {
		ws := ui.Row().Style(workspace)
		ws.Children(func() {
			// One sidebar slot holds the Outline/Files tabs; showing it
			// lets the editor keep the remaining width with the status bar
			// under the editor column. The absolute divider handle straddles
			// the sidebar's right edge without shifting either layout edge;
			// it precedes the editor in tree order so Tab from the sidebar
			// reaches it, and z-index keeps its grip above the editor edge.
			ui.Show(a.sidebarVisible, a.sidebarView)
			ui.Show(a.sidebarVisible, a.sidebarResizeHandle)
			ui.Column().Style(editorCol).Children(func() {
				a.editor = editor.View(a.st).Style(fill)
				a.editor.OnPointerMove(a.trackLinkPointer)
				a.editor.DrawOver(a.drawLinkUnderline)
				a.editor.ContextMenu(a.editorContextMenu)
				a.editor.OnMenuPress(a.editorMenuPress)
				a.editor.Focus()
				a.mounted = true
				a.statusBar()
			})
		})
		// Track the room the workspace shares so a stored width wider than a
		// shrunk window is clamped for layout and its grip stays reachable.
		ui.Watch(func() float32 { return ws.Size().Get().Width }, func(w, _ float32) {
			if w != a.workspaceWidth.Peek() {
				a.workspaceWidth.Set(w)
			}
		})
	})

	// Full-screen Mermaid viewer: a modal dialog whose content is built each
	// time it opens from the last ready diagram, with its own zoom/pan state.
	ui.DialogBase(a.diagramFullOpen, func(backdrop, panel ui.Element) {
		a.drawDiagramFullscreen(backdrop, panel)
	})
	ui.DialogBase(a.imageViewerOpen, func(backdrop, panel ui.Element) {
		a.drawImageViewer(backdrop, panel)
	})
	ui.DialogBase(a.promptOpen, func(backdrop, panel ui.Element) {
		a.promptView(backdrop, panel)
	})

	// A ui.Tabs click writes sidebarTab directly; apply that tab's side
	// effects (leaving the outline clears its chosen row, opening Files
	// loads the workspace once) and report the preference change.
	// Programmatic showSidebarTab updates sidebarTabNotified itself, so this
	// runs once for each tab change.
	ui.Watch(func() int { return a.sidebarTab.Get() }, func(tab, _ int) {
		if tab == a.sidebarTabNotified {
			return
		}
		a.sidebarTabActivated(tab)
	})

	// The sidebar's click chooses an item; this follows the choice, scrolling
	// the heading to the top and giving the keyboard back to the editor. It
	// never moves a selection or touches the source, so no syntax is revealed.
	lastChosen := a.outlineChosen.Peek()
	ui.Effect(func() {
		id := a.outlineChosen.Get()
		if id == lastChosen {
			return
		}
		lastChosen = id
		line, err := strconv.Atoi(id)
		if err != nil || !a.mounted {
			return
		}
		a.scrollToLine(line)
		// A row pressed by the pointer gives the keyboard back, so typing
		// continues where the caret was. A row chosen with the keyboard or
		// assistive technology keeps the sidebar focused: Down and Up, Home
		// and End, and the first letters go on browsing the list.
		pressed := a.outlinePressed
		a.outlinePressed = ""
		if pressed == id {
			a.editor.Focus()
		}
	})

	// The renderer bakes the palette into the SVG, so a theme or font change
	// asks for renders under a new cache key; the blocks keep their previous
	// height until those arrive.
	themeKey := a.diagramThemeSignature()
	ui.Effect(func() {
		if a.ctx != nil {
			// Follow window theme and font changes; the signature read below
			// itself is untracked so Apply can use it outside bindings.
			_ = a.ctx.Theme()
		}
		key := a.diagramThemeSignature()
		if key == themeKey {
			return
		}
		themeKey = key
		if a.cell != nil {
			// Rebuilding blocks would recreate and refocus the active cell
			// view; leaving the cell (endCell) applies the new theme and
			// requests Mermaid renders under the new theme key.
			return
		}
		ui.Untrack(func() struct{} {
			a.Apply()
			a.editor.Relayout()
			if a.diagramFullOpen != nil && a.diagramFullOpen.Peek() {
				a.syncDiagramFullPreview()
			}
			return struct{}{}
		})
	})

	// The height clamp is a share of the editor's viewport, which the window
	// resize and zoom change without touching the source. The editor's size
	// reader updates after a frame has laid out, so the Apply below clamps
	// with the new height, not the one before the resize.
	editorHeight := a.editor.Size().Peek().Height
	ui.Effect(func() {
		height := a.editor.Size().Get().Height
		if height == editorHeight {
			return
		}
		editorHeight = height
		if a.cell != nil {
			// Rebuilding blocks would refocus the active cell view; leaving
			// the cell applies the new height instead.
			return
		}
		ui.Untrack(func() struct{} {
			a.Apply()
			a.editor.Relayout()
			return struct{}{}
		})
	})
	editorWidth := a.editor.Size().Peek().Width
	ui.Effect(func() {
		width := a.editor.Size().Get().Width
		if width == editorWidth {
			return
		}
		editorWidth = width
		if a.cell != nil {
			// Rebuilding blocks would recreate and refocus the active cell
			// view; leaving the cell applies the new width instead.
			return
		}
		ui.Untrack(func() struct{} {
			a.Apply()
			a.editor.Relayout()
			return struct{}{}
		})
	})
	// Typewriter Mode: once the width/height effects have applied and laid the
	// editor out, keep the newest caret's line at the viewport center. The
	// first effect follows source/selection changes and glides; the second
	// follows viewport size changes and jumps immediately. Their bodies run
	// untracked because ScrollY and layout size are reactive readers that a
	// glide itself changes; reading them inside the effect would retrigger the
	// glide every frame. Both store no document state and yield to an active
	// table cell or grid selection, IME composition, modals and Quick Open.
	ui.Effect(func() {
		a.st.Version()
		a.st.Selections()
		if a.typewriterWake != nil {
			a.typewriterWake.Get()
		}
		// Closing a modal resumes centering; while it is open the guard below
		// keeps the viewport still.
		if a.diagramFullOpen != nil {
			a.diagramFullOpen.Get()
		}
		if a.imageViewerOpen != nil {
			a.imageViewerOpen.Get()
		}
		if a.promptOpen != nil {
			a.promptOpen.Get()
		}
		ui.Untrack(func() struct{} { a.typewriterTick(); return struct{}{} })
	})
	ui.Effect(func() {
		size := a.editor.Size().Get()
		ui.Untrack(func() struct{} { a.typewriterResize(size.Width, size.Height); return struct{}{} })
	})
	// Lazily load the children of every expanded folder. The tree only
	// materializes the root and folders the user opened (or reveal needs), so
	// mounting a huge workspace never walks the whole tree on the UI thread.
	ui.Effect(func() {
		a.treeVersion.Get()
		keys := a.treeExpanded.Keys()
		ui.Untrack(func() struct{} {
			a.requestExpandedTreeLoads(keys)
			return struct{}{}
		})
	})
	// A workspace configured before the view mounted starts its root listing
	// now; the listing runs on a worker and posts back to this context.
	a.startPendingWorkspaceLoad()
}

// sidebarView builds the one sidebar slot: a tab strip naming Outline and
// Files, and the chosen panel below it. MyGo's Tabs supplies the accessible
// tab list, checked state and keyboard Left/Right/Home/End moves; both
// panels are derived state and never edit the document source.
func (a *App) sidebarView() {
	ui.Column().Style(s.Of(sidebarPane, s.Width(func() float32 {
		return a.layoutSidebarWidth()
	}))).Children(func() {
		ui.TabPanels(a.sidebarTab, a.outlineView, a.fileTreeView)
		tabs := ui.Tabs(a.sidebarTab, a.t("Outline"), a.t("Files"))
		tabs.Label(a.t("Sidebar"))
		tabs.Style(sidebarTabs)
		for i := 0; i < sidebarTabCount; i++ {
			tabs.Choice(i).Style(s.Of(s.Width(0), s.Grow(1), s.Justify(s.Center)))
		}
	})
}

// sidebarResizeDrag is one pointer gesture on the sidebar divider. The
// width updates live while dragging and is reported once on release; cancel
// restores the stored width it started from. startWidth is the effective
// (layout) width at press, startStore the stored preference width, which can
// differ when a narrow window clamps the layout.
type sidebarResizeDrag struct {
	active     bool
	changed    bool
	startX     float32
	startWidth float32
	startStore float32
}

// clampSidebarWidth clamps a finite width to the supported static DIP range.
// Unlike normalizeSidebarWidth, zero and negative values clamp to the minimum:
// the drag path naturally reaches zero at the window's left edge.
func clampSidebarWidth(w float32) float32 {
	f := float64(w)
	if stdmath.IsNaN(f) {
		return outlineWidth
	}
	if f < float64(sidebarMinWidth) {
		return sidebarMinWidth
	}
	if f > float64(sidebarMaxWidth) {
		return sidebarMaxWidth
	}
	return float32(stdmath.Round(f))
}

// normalizeSidebarWidth turns a preference value into a stored width: zero,
// NaN and infinities mean the default outlineWidth, and other values clamp to
// the static range (matching settings.Normalize).
func normalizeSidebarWidth(w float32) float32 {
	f := float64(w)
	if stdmath.IsNaN(f) || stdmath.IsInf(f, 0) || w == 0 {
		return outlineWidth
	}
	return clampSidebarWidth(w)
}

// sidebarMaxForRoom is the widest sidebar a workspace of room DIPs allows
// while leaving sidebarMinEditorWidth for the editor. An unmeasured room (0)
// leaves the static range unconstrained.
func sidebarMaxForRoom(room float32) float32 {
	if room <= 0 {
		return sidebarMaxWidth
	}
	limit := room - sidebarMinEditorWidth
	if limit < sidebarMinWidth {
		limit = sidebarMinWidth
	}
	if limit > room {
		limit = room
	}
	return min(limit, sidebarMaxWidth)
}

// effectiveSidebarWidth is the width shown in a workspace of room DIPs: the
// stored width clamped so the editor keeps sidebarMinEditorWidth and the
// divider grip stays reachable. The stored preference is not rewritten by a
// narrow window, so widening it again restores the selected width.
func effectiveSidebarWidthValue(w, room float32) float32 {
	if maxW := sidebarMaxForRoom(room); w > maxW {
		w = maxW
	}
	if w < 0 {
		w = 0
	}
	return float32(stdmath.Round(float64(w)))
}

func (a *App) effectiveSidebarWidth(room float32) float32 {
	return effectiveSidebarWidthValue(a.SidebarWidth(), room)
}

// layoutSidebarWidth is effectiveSidebarWidth for reactive layout bindings,
// reading both the stored width and workspace room signals so the panes and
// grip re-layout when either changes.
func (a *App) layoutSidebarWidth() float32 {
	if a.sidebarWidth == nil || a.workspaceWidth == nil {
		return outlineWidth
	}
	return effectiveSidebarWidthValue(normalizeSidebarWidth(a.sidebarWidth.Get()), a.workspaceWidth.Get())
}

// clampSidebarDragWidth bounds a drag result for the current workspace room:
// the static 140..480 range narrowed by the editor's minimum width.
func clampSidebarDragWidth(w, room float32) float32 {
	maxW := sidebarMaxForRoom(room)
	minW := sidebarMinWidth
	if maxW < minW {
		minW = maxW
	}
	f := float64(w)
	if stdmath.IsNaN(f) {
		return minW
	}
	if f < float64(minW) {
		return float32(minW)
	}
	if f > float64(maxW) {
		return float32(maxW)
	}
	return float32(stdmath.Round(f))
}

// SidebarWidth returns the sidebar's stored width in DIPs (the preference
// value, before narrow-window layout clamping).
func (a *App) SidebarWidth() float32 {
	if a.sidebarWidth == nil {
		return outlineWidth
	}
	return normalizeSidebarWidth(a.sidebarWidth.Peek())
}

// SetSidebarWidth normalizes w, updates the sidebar width and reports the
// preference change to the host. Zero or non-finite values reset to the
// default 220 DIP; finite values clamp to 140..480.
func (a *App) SetSidebarWidth(w float32) {
	w = normalizeSidebarWidth(w)
	if w == a.SidebarWidth() {
		return
	}
	a.sidebarWidth.Set(w)
	a.notifyPreferences()
}

// adjustSidebarWidth moves the visible sidebar width by delta DIPs, for
// keyboard resizing on the divider handle, within the current room limits.
func (a *App) adjustSidebarWidth(delta float32) {
	room := a.workspaceWidth.Peek()
	cur := a.effectiveSidebarWidth(room)
	w := clampSidebarDragWidth(cur+delta, room)
	if w == cur {
		return
	}
	a.SetSidebarWidth(w)
}

// sidebarResizeHandle draws the accessible divider straddling the sidebar's
// right edge. Dragging resizes live; double-click resets to the default;
// Left/Right move by sidebarResizeStep and Home/End jump to the bounds.
func (a *App) sidebarResizeHandle() {
	var handle ui.Element
	handle = ui.Box().Style(s.Of(sidebarResizeHandleStyle,
		s.Left(func() float32 {
			return a.layoutSidebarWidth() - sidebarResizeGrip/2
		}))).
		Role(ui.RoleSplitter).
		Label(a.t("Resize sidebar")).
		Range(float64(sidebarMinWidth), float64(sidebarMaxWidth), func() float64 {
			return float64(a.layoutSidebarWidth())
		}).
		Step(float64(sidebarResizeStep)).
		Focusable().
		OnKey(a.sidebarResizeKey).
		OnPointer(func(ev ui.PointerEvent) { a.sidebarResizePointer(handle, ev) })
}

func (a *App) sidebarResizePointer(handle ui.Element, ev ui.PointerEvent) {
	if ev.Button != 0 && ev.Kind != ui.PointerRelease && ev.Kind != ui.PointerCancel {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		handle.Focus()
		if ev.Clicks == 2 {
			a.SetSidebarWidth(outlineWidth)
			return
		}
		room := a.workspaceWidth.Peek()
		a.sidebarDrag = sidebarResizeDrag{
			active:     true,
			startX:     ev.Window.X,
			startWidth: a.effectiveSidebarWidth(room),
			startStore: a.SidebarWidth(),
		}
	case ui.PointerMove:
		d := &a.sidebarDrag
		if !d.active {
			return
		}
		room := a.workspaceWidth.Peek()
		w := clampSidebarDragWidth(d.startWidth+ev.Window.X-d.startX, room)
		if w != a.effectiveSidebarWidth(room) {
			a.sidebarWidth.Set(w)
			d.changed = true
		}
	case ui.PointerRelease:
		d := a.sidebarDrag
		a.sidebarDrag = sidebarResizeDrag{}
		if d.active && d.changed && a.SidebarWidth() != d.startStore {
			a.notifyPreferences()
		}
	case ui.PointerCancel:
		d := a.sidebarDrag
		a.sidebarDrag = sidebarResizeDrag{}
		if d.active && d.changed {
			a.sidebarWidth.Set(d.startStore)
		}
	}
}

func (a *App) sidebarResizeKey(ev ui.KeyEvent) bool {
	if ev.Mods != 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyLeft:
		a.adjustSidebarWidth(-sidebarResizeStep)
	case ui.KeyRight:
		a.adjustSidebarWidth(sidebarResizeStep)
	case ui.KeyHome:
		room := a.workspaceWidth.Peek()
		a.SetSidebarWidth(clampSidebarDragWidth(sidebarMinWidth, room))
	case ui.KeyEnd:
		room := a.workspaceWidth.Peek()
		a.SetSidebarWidth(clampSidebarDragWidth(sidebarMaxWidth, room))
	default:
		return false
	}
	return true
}

// outlineView builds the sidebar's Outline panel: one row per heading, its
// level shown by the row's left padding, or a plain note when the document has
// no headings. It is derived state: a click scrolls and highlights, and never
// edits.
func (a *App) outlineView() {
	ui.Sidebar(a.outlineChosen, func() {
		ui.For(a.outline, func(h markdown.OutlineEntry) int { return h.Line },
			func(h markdown.OutlineEntry) {
				id := strconv.Itoa(h.Line)
				// The row's accessible level is its heading level: the rows
				// are a tree, and visual indentation alone tells assistive
				// technology nothing.
				ui.SidebarItem(id, nil, a.outlineLabel(h.Text)).Level(h.Level).
					Style(s.Padding(6, 8, 6, outlineIndent(h.Level)), ui.Animate(quickTransition)).
					OnPress(func(down bool) {
						if !down {
							return
						}
						a.outlinePressed = id
						// A press that becomes no choice (a drag, or the row
						// already chosen) leaves no mark behind for a later
						// keyboard choice.
						a.ctx.Post(func() {
							if a.outlinePressed != id {
								return
							}
							a.outlinePressed = ""
							// The press chose the row already chosen: no
							// choice changed, so the selection effect does not
							// run; scroll there again after a manual scroll
							// and give the keyboard back so typing continues.
							if a.mounted && a.outlineChosen.Peek() == id {
								if line, err := strconv.Atoi(id); err == nil {
									a.scrollToLine(line)
								}
								a.editor.Focus()
							}
						})
					})
			})
		ui.Show(func() bool { return len(a.outline.Get()) == 0 }, func() {
			ui.Text(a.t("No headings")).Style(noHeadings)
		})
	}).Label(a.t("Outline")).Style(outlinePanel)
}

// outlineLabel is the row's text: the heading's own, or a localized note when
// it has none, so an empty heading is a visible, clickable row.
func (a *App) outlineLabel(text string) string {
	if text == "" {
		return a.t("(empty heading)")
	}
	return text
}

// outlineIndent is the row's left padding for a heading level, from 1 to 6.
// A deeper heading starts one step further in, so the list reads as a tree
// without collapsing the leading spaces of a label.
func outlineIndent(level int) float32 {
	level = max(1, min(level, 6))
	return 8 + float32(level-1)*outlineIndentStep
}

// statusBar builds the row under the editor: the single Sidebar switch
// first (so the sidebar control is discoverable on the left), the caret, the
// link or command hint, and the filename at the far right.
func (a *App) statusBar() {
	ui.Row().Style(statusRow).Children(func() {
		// The Sidebar switch is a button-like chip so it stands out from the
		// plain status texts. KeepFocus leaves the keyboard where it was, so
		// pressing it never stops typing.
		ui.Box().Style(sidebarToggle).Role(ui.RoleButton).Label(a.t("Sidebar")).
			Checked(func() bool { return a.sidebarVisible.Get() }).
			KeepFocus().OnClick(a.ToggleSidebar).Children(func() {
			ui.Icon(sidebarIcon).Style(s.Of(s.Width(16), s.Height(16)))
		})
		ui.Box().Style(grow)
		ui.Text(func() string {
			pos := a.st.CursorPos()
			return a.tf("Ln %d, Col %d", pos.Line+1, pos.Col+1)
		}).Style(small)
		ui.Show(func() bool { return a.fileOutsideWorkspace() }, func() {
			ui.Box().Style(outsideNotice).Children(func() {
				ui.Text(a.t("Not in workspace"))
			})
		})
		ui.Text(func() string {
			if h := a.hint.Get(); h != "" {
				return h
			}
			if a.host != nil {
				if msg := a.fileStateNotice(a.hostState.Get()); msg != "" {
					return msg
				}
			}
			return a.status.Get()
		}).Style(small)
		ui.Text(func() string {
			if a.host != nil {
				st := a.hostState.Get()
				name := st.Name
				// Only a pathless untitled tab localizes its display name; a real
				// file named "Untitled Report.md" keeps its exact filename.
				if st.Path == "" {
					if name == "" || name == "Untitled" {
						name = a.t("Untitled")
					} else if strings.HasPrefix(name, "Untitled ") {
						name = a.t("Untitled") + strings.TrimPrefix(name, "Untitled")
					}
				}
				if st.Edited {
					name += " •"
				}
				return name
			}
			a.st.Version()
			a.revision.Get()
			name := a.doc.Path()
			if name == "" {
				name = a.t("Untitled")
			}
			if a.doc.Modified() {
				name += " •"
			}
			return name
		}).Style(small)
	})
}

// SidebarVisible reports whether the tabbed sidebar is shown.
func (a *App) SidebarVisible() bool { return a.sidebarVisible.Peek() }

// SidebarTab names the sidebar's active tab: SidebarTabOutline or
// SidebarTabFiles.
func (a *App) SidebarTab() string { return sidebarTabName(a.sidebarTab.Peek()) }

// OutlineVisible reports whether the outline is the shown sidebar panel.
func (a *App) OutlineVisible() bool {
	return a.SidebarVisible() && a.sidebarTab.Peek() == sidebarTabOutlineIndex
}

// ToggleSidebar shows or hides the sidebar on its current tab. Hiding drops
// the outline's chosen row and returns the keyboard to the editor when the
// sidebar held it, so opening it again and clicking the same heading is a
// fresh choice that scrolls there.
func (a *App) ToggleSidebar() {
	if a.SidebarVisible() {
		a.hideSidebar()
		return
	}
	a.sidebarVisible.Set(true)
	if a.sidebarTab.Peek() == sidebarTabFilesIndex {
		a.ensureWorkspaceLoaded()
	}
	a.sidebarTabNotified = a.sidebarTab.Peek()
	a.notifyPreferences()
}

// ToggleOutline shows the outline tab, or hides the sidebar when the outline
// already is the shown panel.
func (a *App) ToggleOutline() {
	if a.OutlineVisible() {
		a.hideSidebar()
		return
	}
	a.showSidebarTab(sidebarTabOutlineIndex)
}

// showSidebarTab makes the sidebar visible on tab and reports the change.
func (a *App) showSidebarTab(tab int) {
	if tab != sidebarTabFilesIndex {
		tab = sidebarTabOutlineIndex
	}
	a.sidebarVisible.Set(true)
	if a.sidebarTab.Peek() != tab {
		a.sidebarTab.Set(tab)
		a.sidebarTabActivated(tab)
		return
	}
	a.sidebarTabNotified = tab
	if tab == sidebarTabFilesIndex {
		a.ensureWorkspaceLoaded()
	}
	a.notifyPreferences()
}

// sidebarTabActivated applies a newly chosen tab's side effects. Leaving the
// outline drops its chosen row so returning to it starts fresh; opening Files
// loads a configured but unread workspace once.
func (a *App) sidebarTabActivated(tab int) {
	if tab != sidebarTabFilesIndex {
		tab = sidebarTabOutlineIndex
	}
	a.sidebarTabNotified = tab
	if tab == sidebarTabFilesIndex {
		a.outlineChosen.Set("")
		a.outlinePressed = ""
		a.ensureWorkspaceLoaded()
	}
	a.notifyPreferences()
}

func (a *App) hideSidebar() {
	a.sidebarVisible.Set(false)
	if a.sidebarTab.Peek() == sidebarTabOutlineIndex {
		a.outlineChosen.Set("")
		a.outlinePressed = ""
	}
	// The switch can be pressed while the sidebar has the keyboard from
	// browsing: hiding it must not strand typing in a gone pane.
	if a.mounted {
		a.editor.Focus()
	}
	a.notifyPreferences()
}

// ensureWorkspaceLoaded reads a configured workspace into the tree once when
// the Files tab is opened before the tree was loaded.
func (a *App) ensureWorkspaceLoaded() {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" || a.hasTreeRootState(root) {
		return
	}
	a.loadWorkspace()
	a.syncCurrentFile(a.currentFile())
}

// WaitImages waits until every block image asked for so far has been read and
// decoded. It is for tests and shutdown; the UI never waits on a decode.
func (a *App) WaitImages() { a.images.wait() }

// refreshImages redraws the editor after a decode landed: Apply reads the
// cache and hands the new block heights over, and the relayout asks for the
// frame that shows the picture. It runs on the UI thread, posted by the
// loader, once per finished image.
func (a *App) refreshImages() {
	if !a.mounted {
		return
	}
	a.Apply()
	a.editor.Relayout()
}

// WaitDiagrams waits until every Mermaid render asked for so far has landed.
// It is for tests and shutdown; the UI never waits on a render.
func (a *App) WaitDiagrams() { a.mermaid.wait() }

// refreshDiagrams redraws the editor after a render landed: Apply reads the
// cache and hands the block's new height over, so the source below it reflows
// in the same frame.
func (a *App) refreshDiagrams() {
	if !a.mounted {
		return
	}
	a.Apply()
	a.editor.Relayout()
	// The full-screen viewer shares the loader: pick up its latest render
	// (or keep its error/retained view) while it is open.
	if a.diagramFullOpen != nil && a.diagramFullOpen.Peek() {
		a.syncDiagramFullPreview()
	}
}

// Apply recomputes the projection from the buffer and the selections and hands
// it to the editor. It reads the buffer, never writes it.
// ensureParsed returns the parsed document for the current buffer version,
// reusing the last parse and its derived outline, definitions, quote lines,
// mark ranges and code tokens when the source did not change. Any edit falls
// back to a full parse; selection-only frames pay no parse cost.
func (a *App) ensureParsed() *markdown.Doc {
	version := a.doc.Version()
	if a.parsedValid && a.parsedVersion == version && a.parsed != nil {
		return a.parsed
	}
	src, version := a.doc.SrcVersion()
	doc := markdown.Parse(src)
	a.parsed = doc
	a.parsedVersion = version
	a.parsedValid = true
	// The outline is derived from the same parse: writing it here keeps the
	// list on the frame the text changed, with no stale frame in between.
	a.outline.Set(doc.Outline())
	a.defsText = doc.DefinitionsText()
	a.quoteLines = quoteTextLines(doc)
	a.markRanges = doc.MarkRanges()
	a.codeTokens = a.codeCache.lines(doc)
	return doc
}

func (a *App) Apply() {
	a.pushSnapshot()
	// A table that is reinstalled or reindexed also invalidates the cell the
	// pointer was last over: a context menu must not act on a stale table.
	a.hoverCellSet = false
	doc := a.ensureParsed()
	if a.tableSel != nil && !a.tableSelectionValid() {
		a.tableSel = nil
	}
	sels := a.st.Selections()
	if a.sourceMode {
		// Source Code Mode: no markers hidden, no blocks, no faces or syntax
		// colours. Focus Mode still mutes every block but the active one
		// through SemanticTokens; otherwise the parsed outline and
		// definitions stay current so leaving the mode restores the live
		// preview without another parse contract.
		a.runs = nil
		a.codeTokens = nil
		a.linkLabels = nil
		a.st.SemanticTokens = a.modeSemanticTokens(doc, sels, nil)
		a.st.SetReplacements(nil)
		a.st.SetBlocks(nil)
		a.st.SetLineStyles(nil)
		a.st.LineBackgrounds = nil
		a.st.TextBackgrounds = nil
		a.st.Refresh()
		return
	}
	selections := make([]projection.Selection, 0, len(sels))
	for _, sel := range sels {
		selections = append(selections, projection.Selection{Anchor: sel.Anchor, Head: sel.Head})
	}
	bodySize := a.bodyFontSize()
	res := projection.Build(doc, selections, a.mode, bodySize)

	// Ask for every diagram's render before the replacements reach the editor:
	// a renderer failure that a card cannot explain reveals its source below
	// the card at once, so the block is editable and never blank.
	var views []diagramView
	if len(res.Diagrams) > 0 {
		theme := a.diagramTheme()
		a.mermaid.beginFrame()
		views = make([]diagramView, len(res.Diagrams))
		fellBack := make([]bool, len(res.Diagrams))
		for i, d := range res.Diagrams {
			views[i] = a.mermaid.request(d.Code, theme, theme.FontFamily, d.Line)
			if views[i].status == diagramFailed &&
				!diagramFailureKeepsSourceHidden(views[i].err) && !d.Revealed {
				fellBack[i] = true
				res.Diagrams[i].Revealed = true
			}
		}
		revealFailedSources(&res, fellBack)
		a.mermaid.endFrame()
	}

	// Ask for every formula's layout before its replacement reaches the
	// editor: a failed formula falls back to its source instead of a blank.
	var mathBlockViews []mathView
	var mathViews []mathView
	if len(res.MathBlocks) > 0 || len(res.MathInline) > 0 {
		column := a.editorContentWidth()
		a.math.beginFrame()
		mathBlockViews = make([]mathView, len(res.MathBlocks))
		// Before the first layout there is no column to wrap to. The block
		// stays a placeholder until the width effect applies again, so no
		// formula is laid out for a guessed width and immediately discarded.
		if column > 0 {
			for i, mb := range res.MathBlocks {
				mathBlockViews[i] = a.math.request(math.Request{
					Source: mb.Code, Mode: math.Display, Size: mathDisplaySizeFor(bodySize),
					MaxWidth: column, Align: math.AlignCenter,
				}, mb.Line)
			}
		}
		mathViews = make([]mathView, len(res.MathInline))
		for i, mi := range res.MathInline {
			mathViews[i] = a.math.request(math.Request{
				Source: mi.Code, Mode: math.Inline, Size: mathInlineSizeFor(bodySize),
			}, -mi.Start-1)
		}
		a.math.endFrame()
	}

	// A paired <sup>/<sub> span becomes a measured, baseline-shifted text
	// object in place of its whole source range; the empty hidden replacement
	// it projects is skipped here and replaced by the object below.
	scriptRanges := make(map[markdown.Range]bool, len(res.Scripts))
	for _, sc := range res.Scripts {
		scriptRanges[markdown.Range{Start: sc.Start, End: sc.End}] = true
	}
	htmlInlineRanges := make(map[markdown.Range]bool, len(res.HTMLInlines))
	for _, hi := range res.HTMLInlines {
		htmlInlineRanges[markdown.Range{Start: hi.Start, End: hi.End}] = true
	}
	failedMathBlocks := make(map[markdown.Range]bool, len(res.MathBlocks))
	for i, mb := range res.MathBlocks {
		if mathBlockViews[i].status == mathFailed {
			failedMathBlocks[markdown.Range{Start: mb.Start, End: mb.End}] = true
		}
	}
	mathInlineRanges := make(map[markdown.Range]mathView, len(res.MathInline))
	for i, mi := range res.MathInline {
		mathInlineRanges[markdown.Range{Start: mi.Start, End: mi.End}] = mathViews[i]
	}
	inlineImageRanges := make(map[markdown.Range]bool, len(res.ImageInlines))
	for _, ii := range res.ImageInlines {
		inlineImageRanges[markdown.Range{Start: ii.Start, End: ii.End}] = true
	}
	footnoteRefRanges := make(map[markdown.Range]bool, len(res.FootnoteRefs))
	for _, fr := range res.FootnoteRefs {
		footnoteRefRanges[markdown.Range{Start: fr.Start, End: fr.End}] = true
	}
	footnoteMarkerRanges := make(map[markdown.Range]bool, len(res.Footnotes))
	for _, fn := range res.Footnotes {
		if !fn.Revealed && fn.MarkerEnd > fn.MarkerStart {
			footnoteMarkerRanges[markdown.Range{Start: fn.MarkerStart, End: fn.MarkerEnd}] = true
		}
	}
	rs := make([]editor.Replacement, 0, len(res.Replacements)+len(res.QuoteBars)+len(res.TaskBoxes)+len(res.Scripts)+len(res.MathInline)+len(res.HTMLInlines)+len(res.ImageInlines)+len(res.FootnoteRefs)+len(res.Footnotes))
	for _, r := range res.Replacements {
		key := markdown.Range{Start: r.Start, End: r.End}
		if scriptRanges[key] || failedMathBlocks[key] || htmlInlineRanges[key] || inlineImageRanges[key] || footnoteRefRanges[key] || footnoteMarkerRanges[key] {
			continue
		}
		if _, ok := mathInlineRanges[key]; ok {
			// A live inline formula gets a measured object below; a failed
			// one leaves no replacement, so its source shows as written.
			continue
		}
		rep := editor.Replacement{Start: r.Start, End: r.End, Text: r.Text}
		if r.Invisible {
			// Painted in the editor's background: the text holds its width
			// without ink. A quote is revealed whenever a selection touches
			// it, so the pad never shows through a selection.
			rep.Color = s.Palette.Background
		}
		rs = append(rs, rep)
	}
	// A quote prefix becomes a continuous left border: a
	// bar fills the row, so adjacent quote lines join, and a press falls
	// through to the text because the replacement is not interactive.
	for _, b := range res.QuoteBars {
		barStyle := a.quoteBarFor(b.Alert)
		rs = append(rs, editor.Replacement{
			Start: b.Start, End: b.End, Width: quoteBarWidth,
			Content: func(e ui.Element, _ editor.Replacement) {
				e.Children(func() { ui.Box().Style(barStyle) })
			},
		})
	}
	for _, fr := range res.FootnoteRefs {
		rs = append(rs, a.footnoteRefReplacement(fr))
	}
	for _, fn := range res.Footnotes {
		if !fn.Revealed && fn.MarkerEnd > fn.MarkerStart {
			rs = append(rs, a.footnoteBadgeReplacement(fn))
		}
	}
	for _, sc := range res.Scripts {
		rs = append(rs, a.scriptReplacement(sc))
	}
	for _, hi := range res.HTMLInlines {
		rs = append(rs, a.htmlInlineReplacement(hi))
	}
	headingLevels := make(map[int]int, len(res.Headings))
	for _, h := range res.Headings {
		headingLevels[h.Line] = h.Level
	}
	for _, ii := range res.ImageInlines {
		rs = append(rs, a.imageInlineReplacement(ii, a.inlineRowHeight(headingLevels[ii.Line])))
	}
	for i, mi := range res.MathInline {
		if mathViews[i].status != mathReady {
			continue
		}
		rs = append(rs, a.mathInlineReplacement(mi, mathViews[i]))
	}
	// A task's box becomes a real check box, which a click toggles in the
	// source through the editor's buffer, one undo step for one click.
	for _, b := range res.TaskBoxes {
		box := b
		checked := box.Checked
		text := taskText(doc, doc.Src(), box.End)
		rs = append(rs, editor.Replacement{
			Start: box.Start, End: box.End, Width: taskBoxWidth,
			Interactive: true,
			Content: func(e ui.Element, r editor.Replacement) {
				a.drawTaskBox(e, r, checked, text)
			},
		})
	}
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].Start != rs[j].Start {
			return rs[i].Start < rs[j].Start
		}
		return rs[i].End > rs[j].End
	})
	a.st.SetReplacements(rs)

	styles := make([]editor.LineStyle, 0, len(res.Headings))
	for _, h := range res.Headings {
		styles = append(styles, editor.LineStyle{
			Line: h.Line,
			Font: editor.Font{Size: headingSizeFor(bodySize, h.Level), Weight: 700},
		})
	}
	for _, c := range res.Code {
		for line := c.First; line <= c.Last; line++ {
			styles = append(styles, editor.LineStyle{Line: line, Font: editor.Font{Family: "monospace"}})
		}
	}
	blocks := make([]editor.Block, 0, len(res.Tables)+len(res.Rules)+len(res.Images)+len(res.Diagrams)+len(res.MathBlocks)+len(res.HTMLBlocks)+len(res.Alerts)+len(res.Frontmatter)+len(res.TOCs))
	for _, t := range res.Tables {
		table := t
		index := a.tableIndexOf(table)
		var active *tableCursor
		if a.cell != nil {
			c := *a.cell
			active = &c
		}
		seq := a.cellSeq
		blocks = append(blocks, editor.Block{
			Line:        table.First,
			Height:      tableBlockHeight(table, a.tableExpandedAt(table.First)),
			Label:       a.t("Table"),
			Interactive: true,
			Content: func(e ui.Element, _ editor.Block) {
				a.drawTable(e, table, index, active, seq)
			},
		})
	}
	for _, r := range res.Rules {
		blocks = append(blocks, editor.Block{
			Line:   r.Line,
			Height: 17,
			Label:  a.t("Thematic break"),
			Content: func(e ui.Element, _ editor.Block) {
				e.Style(ruleBox).Children(func() {
					ui.Box().Style(ruleLine)
				})
			},
		})
	}
	for _, img := range res.Images {
		blocks = append(blocks, a.imageBlock(img))
	}
	heights := make(map[int]float32, len(res.Diagrams))
	codeHeights := make(map[string]float32, len(res.Diagrams))
	for i, d := range res.Diagrams {
		if d.Revealed && views[i].status == diagramReady {
			// While a ready diagram's source is shown for editing, draw only
			// the source in place: no diagram plus source
			// stack. Leaving the block brings the preview back.
			continue
		}
		blocks = append(blocks, a.diagramBlock(d, views[i], heights, codeHeights))
	}
	a.diagramHeights, a.diagramCodeHeights = heights, codeHeights
	mathHeights := make(map[int]float32, len(res.MathBlocks))
	mathCodeHeights := make(map[string]float32, len(res.MathBlocks))
	for i, mb := range res.MathBlocks {
		view := mathBlockViews[i]
		if view.status == mathFailed {
			// The source is visible instead of a block for a failed formula;
			// its replacement was dropped above.
			continue
		}
		blockHeight := mathPlaceholderHeight
		switch view.status {
		case mathReady:
			if view.result != nil {
				blockHeight = view.result.Bounds.Height + 2*mathDisplayPadY
			}
			if blockHeight <= 0 {
				blockHeight = mathPlaceholderHeight
			}
			mathHeights[mb.Line], mathCodeHeights[mb.Code] = blockHeight, blockHeight
		default:
			previous, ok := a.mathHeights[mb.Line]
			if !ok {
				previous, ok = a.mathCodeHeights[mb.Code]
			}
			if ok && previous > 0 {
				blockHeight = previous
				mathHeights[mb.Line], mathCodeHeights[mb.Code] = previous, previous
			}
		}
		blocks = append(blocks, a.mathBlockFor(mb, view, blockHeight))
	}
	a.mathHeights, a.mathCodeHeights = mathHeights, mathCodeHeights
	if len(res.HTMLBlocks) > 0 {
		htmlWidth := a.htmlContentWidth()
		for _, hb := range res.HTMLBlocks {
			if hb.Revealed {
				// While the block's source is shown for editing, draw no
				// native block: like a fenced code block, the editor shows
				// one representation, never rendered content plus source.
				continue
			}
			imgs := a.htmlImages(hb.Root)
			blocks = append(blocks, a.htmlBlock(hb, htmlWidth, imgs))
		}
	}
	for _, al := range res.Alerts {
		blocks = append(blocks, a.alertBlock(al))
	}
	for _, fm := range res.Frontmatter {
		blocks = append(blocks, a.frontmatterBlock(fm))
	}
	for _, t := range res.TOCs {
		blocks = append(blocks, a.tocBlock(t))
	}
	a.st.SetBlocks(blocks)
	a.st.SetLineStyles(styles)
	// Fenced code lines carry a subtle surface background, also for unknown
	// languages; a Mermaid block is drawn as its own diagram instead.
	mermaidLines := map[int]bool{}
	for _, n := range doc.Nodes() {
		if n.IsMermaid() && n.InnerEnd > n.InnerStart {
			for line := doc.LineOf(n.InnerStart); line <= doc.LineOf(n.InnerEnd-1); line++ {
				mermaidLines[line] = true
			}
		}
	}
	lineBgs := make([]editor.LineBackground, 0, len(res.Code)+len(res.Footnotes))
	for _, c := range res.Code {
		if !(mermaidLines[c.First] && mermaidLines[c.Last]) {
			lineBgs = append(lineBgs, editor.LineBackground{First: c.First, Last: c.Last, Color: s.Palette.Surface})
		}
	}
	for _, fn := range res.Footnotes {
		if !fn.Revealed {
			lineBgs = append(lineBgs, editor.LineBackground{First: fn.First, Last: fn.Last, Color: s.Palette.Surface})
		}
	}
	a.st.LineBackgrounds = lineBgs
	a.runs = lineRuns(doc, res.Runs)
	linkTokens := linkSemanticTokens(res.Runs)
	a.st.SemanticTokens = a.modeSemanticTokens(doc, sels, linkTokens)
	a.linkLabels = a.linkLabels[:0]
	for _, r := range res.Runs {
		if r.Style&projection.Link != 0 && r.End > r.Start {
			a.linkLabels = append(a.linkLabels, markdown.Range{Start: r.Start, End: r.End})
		}
	}
	a.refreshTextBackgrounds()
}

// lineRuns splits runs that cross a line into per-line runs, relative to the
// line's first byte, which is what a token of a line counts from.
func lineRuns(doc *markdown.Doc, runs []projection.Run) [][]projection.Run {
	out := make([][]projection.Run, lineCount(doc))
	for _, r := range runs {
		first := doc.LineOf(r.Start)
		last := doc.LineOf(max(r.Start, r.End-1))
		for line := first; line <= last && line < len(out); line++ {
			start := max(r.Start, doc.LineStart(line))
			end := min(r.End, doc.LineEnd(line))
			if end <= start {
				continue
			}
			out[line] = append(out[line], projection.Run{
				Start: start - doc.LineStart(line),
				End:   end - doc.LineStart(line),
				Style: r.Style,
			})
		}
	}
	return out
}

func lineCount(doc *markdown.Doc) int {
	return doc.LineOf(len(doc.Src())) + 1
}

// handleShortcutKey consumes shortcut chords on a key-down before the
// editor's own keymap: several chords (Ctrl+U, Ctrl+K, Ctrl+J,
// Ctrl+D, Ctrl+Shift+[/], Ctrl+Shift+K, Ctrl+Shift+L) collide with MyGo
// defaults and would otherwise run the editor command instead. Returning true
// stops the event here.
func (a *App) handleShortcutKey(ev editor.InputEvent) bool {
	if ev.Kind != editor.InputKeyDown {
		return false
	}
	cmd := ui.Cmd
	mac := runtime.GOOS == "darwin"
	mods, key := ev.Mods, ev.Key
	switch {
	case mods == cmd && key == ui.KeyB:
		a.ToggleBold()
	case mods == cmd && key == ui.KeyI:
		a.ToggleItalic()
	case mods == cmd && key == ui.KeyU:
		a.ToggleUnderline()
	case mods == cmd|ui.Shift && key == ui.KeyBackquote:
		a.ToggleInlineCode()
	case mac && mods == ui.Ctrl|ui.Shift && key == ui.KeyBackquote:
		a.ToggleStrikethrough()
	case !mac && mods == ui.Alt|ui.Shift && key == ui.Key5:
		a.ToggleStrikethrough()
	case mods == cmd && key == ui.KeyK:
		a.ToggleLink()
	case mac && mods == cmd|ui.Ctrl && key == ui.KeyI:
		a.InsertImage()
	case !mac && mods == cmd|ui.Shift && key == ui.KeyI:
		a.InsertImage()
	case mods == cmd && key == ui.KeyBackslash:
		a.ClearInlineFormat()
	case mods == cmd && key == ui.Key1:
		a.SetHeading(1)
	case mods == cmd && key == ui.Key2:
		a.SetHeading(2)
	case mods == cmd && key == ui.Key3:
		a.SetHeading(3)
	case mods == cmd && key == ui.Key4:
		a.SetHeading(4)
	case mods == cmd && key == ui.Key5:
		a.SetHeading(5)
	case mods == cmd && key == ui.Key6:
		a.SetHeading(6)
	case mods == cmd && key == ui.Key0:
		a.SetHeading(0)
	case mods == cmd && key == ui.KeyEqual:
		a.IncreaseHeading()
	case mods == cmd && key == ui.KeyMinus:
		a.DecreaseHeading()
	case mac && mods == cmd|ui.Alt && key == ui.KeyQ:
		a.ToggleQuote()
	case !mac && mods == cmd|ui.Shift && key == ui.KeyQ:
		a.ToggleQuote()
	case mac && mods == cmd|ui.Alt && key == ui.KeyO:
		a.ToggleOrderedList()
	case !mac && mods == cmd|ui.Shift && key == ui.KeyBracketLeft:
		a.ToggleOrderedList()
	case mac && mods == cmd|ui.Alt && key == ui.KeyU:
		a.ToggleUnorderedList()
	case !mac && mods == cmd|ui.Shift && key == ui.KeyBracketRight:
		a.ToggleUnorderedList()
	case mac && mods == cmd|ui.Alt && key == ui.KeyC:
		a.ToggleCodeFence()
	case !mac && mods == cmd|ui.Shift && key == ui.KeyK:
		a.ToggleCodeFence()
	case mac && mods == cmd|ui.Alt && key == ui.KeyB:
		a.ToggleMathBlock()
	case !mac && mods == cmd|ui.Shift && key == ui.KeyM:
		a.ToggleMathBlock()
	case mac && mods == cmd|ui.Alt && key == ui.KeyT:
		a.InsertTable()
	case !mac && mods == cmd && key == ui.KeyT:
		a.InsertTable()
	case mac && mods == cmd|ui.Ctrl && key == ui.Key1:
		a.ToggleOutline()
	case !mac && mods == cmd|ui.Shift && key == ui.Key1:
		a.ToggleOutline()
	case mods == cmd|ui.Shift && key == ui.KeyL:
		a.ToggleOutline()
	case mods == cmd|ui.Shift && key == ui.KeyE:
		a.ToggleFileTree()
	case mods == cmd|ui.Shift && key == ui.KeyEqual:
		a.ZoomIn()
	case mods == cmd|ui.Shift && key == ui.KeyMinus:
		a.ZoomOut()
	case mods == cmd|ui.Shift && key == ui.Key0:
		a.ResetZoom()
	case mods == cmd && key == ui.KeyD:
		a.SelectWord()
	case mods == cmd|ui.Shift && key == ui.KeyD:
		a.DeleteWord()
	case mods == cmd && key == ui.KeyE:
		a.SelectScope()
	case mods == cmd && key == ui.KeyBracketLeft:
		a.IndentBlock()
	case mods == cmd && key == ui.KeyBracketRight:
		a.OutdentBlock()
	case mac && mods == cmd && key == ui.KeyH:
		a.st.Run(editor.FindReplace)
	case mods == cmd && key == ui.KeyJ:
		a.JumpToSelection()
	case mods == cmd|ui.Shift && key == ui.KeyV:
		a.PastePlain()
	case mods == cmd && key == ui.KeySlash:
		a.ToggleSourceMode()
	case mods == ui.Cmd && key == ui.KeyComma && a.docCommands.OpenSettings != nil:
		a.docCommands.OpenSettings()
	case mods == ui.Cmd && key == ui.KeyP && a.docCommands.QuickOpen != nil:
		a.docCommands.QuickOpen()
	case mods == ui.Cmd|ui.Shift && key == ui.KeyT && a.docCommands.ReopenClosedTab != nil:
		a.docCommands.ReopenClosedTab()
	case mods == ui.Ctrl && key == ui.KeyTab && a.docCommands.NextTab != nil:
		a.docCommands.NextTab()
	case mods == ui.Ctrl|ui.Shift && key == ui.KeyTab && a.docCommands.PreviousTab != nil:
		a.docCommands.PreviousTab()
	case a.cell == nil && !a.sourceMode && mods == ui.Shift && key == ui.KeyEnter:
		if a.hardBreakAllowed() {
			a.applyInlineEdit(editing.InsertHardBreak)
			return true
		}
		return false
	default:
		return false
	}
	return true
}

// hardBreakAllowed reports whether Shift+Enter should insert a Markdown hard
// break at the selection: not inside code or math, where a backslash would be
// literal source instead of a break marker. Inside those the editor's own
// newline handles the key.
func (a *App) hardBreakAllowed() bool {
	doc := a.ensureParsed()
	if doc == nil {
		return true
	}
	sel := a.st.Selection()
	a0, b0 := sel.Start(), sel.End()
	for _, n := range doc.Nodes() {
		switch n.Kind {
		case markdown.CodeBlock, markdown.MathBlock, markdown.Code, markdown.Math:
		default:
			continue
		}
		if a0 == b0 {
			if n.Start <= a0 && a0 <= n.End {
				return false
			}
			continue
		}
		if a0 < n.End && b0 > n.Start {
			return false
		}
	}
	return true
}

// applyInlineEdit runs one source edit on the active table cell when a cell
// is focused, else on the document buffer, then resyncs the view. Inline
// formatting shortcuts use it so they never act on the document's hidden
// table source while a cell is being edited.
func (a *App) applyInlineEdit(fn func(*editor.Buffer, editor.Selection) editor.Selection) {
	if a.cell != nil {
		if a.cellState == nil {
			return
		}
		sel := fn(a.cellState.Buffer, a.cellState.Selection())
		a.cellState.SetSelections(sel)
		a.cellState.Refresh()
		a.syncCellEditor(a.cellState)
		return
	}
	sel := fn(a.doc.Buffer(), a.st.Selection())
	a.st.SetSelections(sel)
	a.Apply()
}

// applyBlockEdit runs a block-level source edit on the document; block
// shortcuts are ignored while a table cell has the keyboard.
func (a *App) applyBlockEdit(fn func(*editor.Buffer, editor.Selection) editor.Selection) {
	if a.cell != nil {
		return
	}
	sel := fn(a.doc.Buffer(), a.st.Selection())
	a.st.SetSelections(sel)
	a.Apply()
}

// ToggleBold wraps or unwraps the current selection in "**" as one undo step.
func (a *App) ToggleBold() {
	a.applyInlineEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.ToggleEmphasis(b, s, "**")
	})
}

// ToggleItalic wraps or unwraps the current selection in "*" as one undo step.
func (a *App) ToggleItalic() {
	a.applyInlineEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.ToggleEmphasis(b, s, "*")
	})
}

// ToggleStrikethrough wraps or unwraps the current selection in "~~" as one
// undo step.
func (a *App) ToggleStrikethrough() {
	a.applyInlineEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.ToggleEmphasis(b, s, "~~")
	})
}

// ToggleUnderline wraps or unwraps the current selection in <u>...</u>.
func (a *App) ToggleUnderline() { a.applyInlineEdit(editing.ToggleUnderline) }

// ToggleInlineCode wraps or unwraps the current selection in backticks.
func (a *App) ToggleInlineCode() { a.applyInlineEdit(editing.ToggleCode) }

// ToggleLink wraps or unwraps the current selection as a Markdown link.
func (a *App) ToggleLink() { a.applyInlineEdit(editing.ToggleLink) }

// InsertImage inserts a Markdown image at the selection: a native picker
// when a media host is bound, otherwise the inline placeholder image.
func (a *App) InsertImage() {
	if a.media != nil {
		a.insertImageWithPicker()
		return
	}
	a.applyInlineEdit(editing.InsertImage)
}

// ClearInlineFormat removes inline markers overlapping the selection.
func (a *App) ClearInlineFormat() { a.applyInlineEdit(editing.ClearInlineFormat) }

// SetHeading sets an ATX heading level (0 for paragraph) on the selection's
// lines.
func (a *App) SetHeading(level int) {
	a.applyBlockEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.SetHeading(b, s, level)
	})
}

// IncreaseHeading makes the selected heading/paragraph more prominent.
func (a *App) IncreaseHeading() {
	a.applyBlockEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.AdjustHeading(b, s, true)
	})
}

// DecreaseHeading makes the selected heading less prominent.
func (a *App) DecreaseHeading() {
	a.applyBlockEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.AdjustHeading(b, s, false)
	})
}

// ToggleQuote toggles block quote prefixes on the selected lines.
func (a *App) ToggleQuote() { a.applyBlockEdit(editing.ToggleQuote) }

// ToggleOrderedList toggles ordered list markers on the selected lines.
func (a *App) ToggleOrderedList() {
	a.applyBlockEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.ToggleList(b, s, true)
	})
}

// ToggleUnorderedList toggles unordered list markers on the selected lines.
func (a *App) ToggleUnorderedList() {
	a.applyBlockEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.ToggleList(b, s, false)
	})
}

// ToggleCodeFence wraps or unwraps the selected lines in a ``` code fence.
func (a *App) ToggleCodeFence() {
	a.applyBlockEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.ToggleFence(b, s, "```")
	})
}

// ToggleMathBlock wraps or unwraps the selected lines in a $$ math fence.
func (a *App) ToggleMathBlock() {
	a.applyBlockEdit(func(b *editor.Buffer, s editor.Selection) editor.Selection {
		return editing.ToggleFence(b, s, "$$")
	})
}

// InsertTable inserts a Markdown table template at the caret.
func (a *App) InsertTable() { a.applyBlockEdit(editing.InsertTable) }

// SelectWord selects the word at the caret (Ctrl/Cmd+D).
func (a *App) SelectWord() { a.applyInlineEdit(editing.SelectWord) }

// DeleteWord deletes the selection or the word under the caret
// (Ctrl/Cmd+Shift+D).
func (a *App) DeleteWord() { a.applyInlineEdit(editing.DeleteWord) }

// SelectScope selects the active table cell's text, or the caret's line in
// the document (Ctrl/Cmd+E).
func (a *App) SelectScope() {
	if a.cell != nil {
		a.selectAllCell()
		return
	}
	if a.parsed == nil {
		return
	}
	line := a.parsed.LineOf(a.st.Cursor())
	start, end := a.parsed.LineStart(line), a.parsed.LineTextEnd(line)
	a.st.SetSelections(editor.Selection{Anchor: start, Head: end})
	a.Apply()
}

// IndentBlock indents list items by two spaces or runs the editor's indent
// command on other lines (Ctrl/Cmd+[).
func (a *App) IndentBlock() {
	if a.cell != nil {
		return
	}
	if a.indentList(1) {
		a.Apply()
	} else {
		a.st.Run(editor.Indent)
		a.Apply()
	}
	if a.mounted {
		a.editor.Relayout()
	}
}

// OutdentBlock outdents list items by two spaces or runs the editor's outdent
// command on other lines (Ctrl/Cmd+]).
func (a *App) OutdentBlock() {
	if a.cell != nil {
		return
	}
	if a.indentList(-1) {
		a.Apply()
	} else {
		a.st.Run(editor.Outdent)
		a.Apply()
	}
	if a.mounted {
		a.editor.Relayout()
	}
}

// ToggleSourceMode switches between the live preview and Source Code Mode
// (Ctrl/Cmd+/); it never edits the source.
func (a *App) ToggleSourceMode() {
	a.sourceMode = !a.sourceMode
	// A rendered-grid table selection has no meaning in Source Code Mode, and
	// entering or leaving the mode must not revive a hidden one.
	a.tableSel = nil
	if a.cell != nil {
		a.endCell(false)
	} else {
		a.Apply()
	}
	if a.mounted {
		a.editor.Relayout()
	}
	a.wakeTypewriter()
}

// JumpToSelection scrolls the caret line into view (Ctrl/Cmd+J).
func (a *App) JumpToSelection() {
	if a.cell != nil {
		return
	}
	a.scrollCursorCenter()
	a.Apply()
	if a.mounted {
		a.editor.Relayout()
	}
}

// PastePlain pastes clipboard text as plain text (Ctrl/Cmd+Shift+V).
func (a *App) PastePlain() {
	if a.cell != nil {
		a.pasteCell()
		return
	}
	a.dropStaleTableSelection()
	if a.tableSel != nil && a.cell == nil && a.pasteTableSelection() {
		return
	}
	a.st.Run(editor.Paste)
	a.Apply()
	if a.mounted {
		a.editor.Relayout()
	}
}

// Save writes the document back: through the bound host when there is one
// (the workbench host handles untitled Save As, read-only and conflict prompts),
// otherwise directly through the standalone document and its CanSave guard.
func (a *App) Save() {
	// The cell field commits through a UI effect; a save must see the text
	// the user last typed even if that effect has not run yet.
	a.FlushPending()
	if a.host != nil {
		if err := a.host.Save(); err != nil {
			if errors.Is(err, ErrSaveCanceled) {
				a.status.Set(a.t("Not saved"))
				return
			}
			log.Printf("paper: save: %v", err)
			a.status.Set(a.tf("Save failed: %s", err.Error()))
			return
		}
		a.UpdateFileState(a.host.State())
		a.status.Set(a.t("Saved"))
		if a.onSaved != nil {
			a.onSaved()
		}
		return
	}
	if err := a.doc.CanSave(); err != nil {
		a.status.Set(a.tf("Not saved: %s", err.Error()))
		return
	}
	if err := a.doc.Save(); err != nil {
		log.Printf("paper: save: %v", err)
		a.status.Set(a.tf("Save failed: %s", err.Error()))
		return
	}
	a.bumpRevision()
	a.status.Set(a.t("Saved"))
	if a.onSaved != nil {
		a.onSaved()
	}
}

// bumpRevision tells the filename that the saved state changed.
func (a *App) bumpRevision() { a.revision.Set(a.revision.Get() + 1) }

// openLink opens the link under the byte offset, for Cmd+click and F12. Web
// and mail addresses go to the system, same-document #anchors scroll, and
// local file links go to the host opener (Markdown tabs or the default app).
func (a *App) openLink(offset int) {
	dest, ok := a.linkAt(offset)
	if !ok {
		return
	}
	a.openURL(dest)
}

// openURL opens a destination: a #anchor in this document, an external web or
// mail address through the system, or a local file link through the host.
// Missing local targets and failed openers report a status message; opening
// an external link stays silent as before.
func (a *App) openURL(dest string) {
	dest = strings.TrimSpace(dest)
	if dest == "" {
		return
	}
	if strings.HasPrefix(dest, "#") {
		if a.parsed != nil {
			if line, ok := a.parsed.AnchorLine(dest); ok {
				a.scrollToLine(line)
			}
		}
		return
	}
	if url, ok := openableURL(dest); ok {
		ui.Current().OpenURL(url)
		return
	}
	path, fragment, local, err := localLinkTarget(a.doc.Path(), dest)
	if !local {
		return
	}
	if err != nil {
		a.status.Set(a.tf("Open failed: %s", a.t(err.Error())))
		return
	}
	if a.openLocalLink == nil {
		a.status.Set(a.t("Open failed: local file links are unavailable"))
		return
	}
	if err := a.openLocalLink(path, fragment); err != nil {
		a.status.Set(a.tf("Open failed: %s", a.t(err.Error())))
	}
}

// JumpToAnchor scrolls to a heading fragment in this document once it has
// mounted and laid out. The desktop host calls it after opening a local
// Markdown link with a #fragment; a missing anchor returns false.
func (a *App) JumpToAnchor(fragment string) bool {
	fragment = strings.TrimSpace(fragment)
	if fragment == "" {
		return false
	}
	if !strings.HasPrefix(fragment, "#") {
		fragment = "#" + fragment
	}
	doc := a.ensureParsed()
	line, ok := doc.AnchorLine(fragment)
	if !ok {
		return false
	}
	a.pendingAnchor, a.pendingAnchorSet = line, true
	if a.mounted && a.ctx != nil {
		ctx := a.ctx
		ctx.Post(func() { a.applyPendingAnchor() })
	}
	return true
}

// applyPendingAnchor scrolls to a pending heading after the frame laid out
// the text. It is called through Context.Post from Mount or JumpToAnchor.
func (a *App) applyPendingAnchor() {
	if !a.pendingAnchorSet || !a.mounted {
		return
	}
	line := a.pendingAnchor
	a.pendingAnchorSet = false
	a.Apply()
	a.scrollToLine(line)
}

// linkAt returns the destination of the link at the offset.
func (a *App) linkAt(offset int) (string, bool) {
	if a.parsed == nil {
		return "", false
	}
	return a.parsed.LinkAt(offset)
}

// openableURL reports whether an address is one to hand to the system: a web
// page or a mail address, and nothing else in M1.
func openableURL(dest string) (string, bool) {
	u, err := url.Parse(dest)
	if err != nil {
		return "", false
	}
	switch u.Scheme {
	case "http", "https", "mailto":
		return dest, true
	}
	return "", false
}

// tableIndexOf finds a projected table's index among the parsed tables, so
// the interactive block addresses the same table in a.cell.
func (a *App) tableIndexOf(t markdown.Table) int {
	if a.parsed == nil {
		return 0
	}
	for i, want := range a.parsed.Tables() {
		if want.Start == t.Start && want.First == t.First {
			return i
		}
	}
	return 0
}

var (
	ruleBox  = s.Of(s.Width(s.Fill), s.Padding(8, 0))
	ruleLine = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))

	// quoteBar fills a quote line's row with a 4 DIP left border. The
	// replacement is 19 DIPs wide, so the text keeps 15 DIPs of padding after
	// the border.
	quoteBar = s.Of(s.Width(s.Fill), s.Height(s.Fill),
		s.BorderWidth(0, 0, 0, quoteBorderWidth), s.BorderColor(s.Palette.Border))
	taskCell = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorPointer))
	checkMark = s.Of(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
)

const (
	// quoteBarWidth is the gap from a quote's border to its text: a
	// 4 px border and 15 px padding.
	quoteBarWidth = 19
	// quoteBorderWidth is the width of the quote's left border.
	quoteBorderWidth = 4
	// taskBoxWidth is the room a task's check box takes before its text.
	taskBoxWidth = 20
	// taskBoxSize is the side of the check box itself.
	taskBoxSize = 14
)

// taskText is the task's own text: the source line after the check box,
// trimmed. It is what a checkbox is named by, so two rows are distinguishable
// by what they say and not only by their state.
func taskText(doc *markdown.Doc, src string, from int) string {
	if from < 0 || from > len(src) {
		return ""
	}
	end := doc.LineTextEnd(doc.LineOf(from))
	if end > len(src) {
		end = len(src)
	}
	if from > end {
		return ""
	}
	return strings.TrimSpace(src[from:end])
}

// taskLabel names a task's check box in English; tests pin this helper.
func taskLabel(checked bool, text string) string {
	action := "Not done"
	if checked {
		action = "Done"
	}
	if text == "" {
		return action
	}
	return action + ": " + text
}

// taskLabel names a task's check box in the app's language: what a click
// should do and what the task says, as assistive technology reads.
func (a *App) taskLabel(checked bool, text string) string {
	action := a.t("Not done")
	if checked {
		action = a.t("Done")
	}
	if text == "" {
		return action
	}
	return action + ": " + text
}

// drawTaskBox draws a task's check box as a real control: an empty outlined
// box, or one filled with the accent and a check mark. The whole 20 DIP cell
// toggles, margins included, so no part of it is dead; the check box itself is
// the named control assistive technology reads. The replacements are set anew
// on every Apply, which builds the cell with the source's current state.
func (a *App) drawTaskBox(e ui.Element, r editor.Replacement, checked bool, text string) {
	label := a.taskLabel(checked, text)
	box := s.Of(s.Width(taskBoxSize), s.Height(taskBoxSize), s.Radius(3),
		s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer))
	if checked {
		box = s.Of(box, s.Background(s.Palette.Accent))
	} else {
		box = s.Of(box, s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	}
	e.Style(taskCell).KeepFocus().OnClick(func() { a.toggleTask(r.Start) }).Children(func() {
		ui.Box().Style(box).Role(ui.RoleCheckBox).Label(label).Checked(checked).
			Children(func() {
				if checked {
					ui.Text("✓").Style(checkMark)
				}
			})
	})
}

// toggleTask flips a task's check box in the source as one undo step, the
// caret and selection staying where they are: the edit is the editor's, not a
// command that moves the caret.
func (a *App) toggleTask(start int) {
	buf := a.doc.Buffer()
	if start < 0 || start+3 > buf.Len() {
		return
	}
	box := buf.Slice(start, start+3)
	if box[0] != '[' || box[2] != ']' {
		return
	}
	text := "x"
	switch box[1] {
	case ' ':
	case 'x', 'X':
		text = " "
	default:
		return // not a check box the parser gave us
	}
	buf.Edit(editor.Edit{Start: start + 1, End: start + 2, Text: text})
}

// scriptReplacement draws a simple <sup>/<sub> span as smaller text shifted
// above or below the baseline. Its width is measured with the same theme font
// and a reduced size so surrounding text stays aligned; the source bytes stay
// hidden and revealed by the projection as before.
func (a *App) scriptReplacement(sc projection.Script) editor.Replacement {
	size := a.bodyFontSize()
	family := ""
	if a.ctx != nil {
		family = ui.Untrack(func() string { return a.ctx.Theme().Font })
	}
	small := size * scriptSizeScale
	shift := size * scriptSuperShift
	if !sc.Super {
		shift = size * scriptSubShift
	}
	width := scriptTextWidth(sc.Text, family, small)
	text := sc.Text
	label := a.tf("superscript %s", text)
	if !sc.Super {
		label = a.tf("subscript %s", text)
	}
	return editor.Replacement{
		Start: sc.Start, End: sc.End, Width: width, Label: label,
		Content: func(e ui.Element, _ editor.Replacement) {
			e.Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start))).Children(func() {
				ui.Text(text).Style(s.Of(s.Font(family), s.FontSize(small),
					s.BaselineShift(shift), s.TextColor(s.Palette.Text)))
			})
		},
	}
}

// scriptTextWidth measures one line of text in the theme font at size, in
// DIPs, using MyGo's text shaping.
func scriptTextWidth(text, family string, size float32) float32 {
	glyphs := ui.Shape(text, ui.Font{Family: family, Size: size})
	if len(glyphs) == 0 {
		return 0
	}
	last := glyphs[len(glyphs)-1]
	w := last.X + last.Advance
	if w < 0 {
		return 0
	}
	return w
}

// headingSize is the size of a heading's line at the default body size, by
// level, scaled above the document body font. The projection package shares
// the same table so inline CSS relative units resolve against the heading
// context.
func headingSize(level int) float32 {
	return projection.HeadingFontSize(level)
}

// headingSizeFor is headingSize scaled from the document body size body.
func headingSizeFor(body float32, level int) float32 {
	return projection.HeadingFontSizeFor(body, level)
}

// faces styles the runs of each line as bold, italic or code, through the
// editor's token pipeline: a token's End is a source byte of its line, which
// the editor maps onto the text it shows once markers are hidden.
type faces struct{ a *App }

func (f *faces) Edit(editor.Snapshot, editor.Snapshot, []editor.Change) {}

func (f *faces) Highlight(int, time.Duration) bool { return true }

func (f *faces) Tokens(i int, text string, dst []editor.Token) ([]editor.Token, bool) {
	if f.a.sourceMode || i < 0 {
		return dst[:0], true
	}
	base := editor.TokenText
	if i < len(f.a.quoteLines) && f.a.quoteLines[i] {
		base = editor.TokenComment
	}
	if i < len(f.a.codeTokens) && f.a.codeTokens[i] != nil {
		// Clamp to the text the editor asks about: if the frame read
		// old derived tokens for a line that just changed, they must not
		// run past the line or leave its tail unstyled.
		dst = dst[:0]
		at := 0
		for _, tk := range f.a.codeTokens[i] {
			end := min(tk.End, len(text))
			if end <= at {
				continue
			}
			dst = append(dst, editor.Token{End: end, Kind: tk.Kind})
			at = end
		}
		if at < len(text) {
			dst = append(dst, editor.Token{End: len(text), Kind: editor.TokenText})
		}
		return dst, true
	}
	if i >= len(f.a.runs) || len(f.a.runs[i]) == 0 {
		if base != editor.TokenText && len(text) > 0 {
			return append(dst[:0], editor.Token{End: len(text), Kind: base}), true
		}
		return dst[:0], true
	}
	return tokenRunsBase(dst[:0], text, f.a.runs[i], base), true
}

// quoteTextLines marks the source lines of block quotes whose plain text is
// muted; code block lines are left out (syntax tokens or plain mono own them).
func quoteTextLines(doc *markdown.Doc) []bool {
	if doc == nil {
		return nil
	}
	lines := lineCount(doc)
	var out []bool
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Quote {
			continue
		}
		first := doc.LineOf(n.Start)
		last := doc.LineOf(max(n.Start, n.End-1))
		for line := first; line <= last && line < lines; line++ {
			if out == nil {
				out = make([]bool, lines)
			}
			out[line] = true
		}
	}
	if out == nil {
		return nil
	}
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.CodeBlock || len(n.Markers) == 0 {
			continue
		}
		first := doc.LineOf(n.Markers[0].Start)
		last := first
		if len(n.Markers) > 1 {
			last = doc.LineOf(n.Markers[len(n.Markers)-1].Start)
		} else if n.InnerEnd > n.InnerStart {
			last = doc.LineOf(min(n.InnerEnd-1, len(doc.Src())-1))
		}
		for line := first; line <= last && line < lines; line++ {
			out[line] = false
		}
	}
	for _, r := range doc.IndentedCodeRanges() {
		first := doc.LineOf(r.Start)
		last := doc.LineOf(max(r.Start, r.End-1))
		for line := first; line <= last && line < lines; line++ {
			out[line] = false
		}
	}
	return out
}

// tokenRuns turns a line's runs into the editor's tokens: each token ends where
// the next begins, and the gaps between runs are plain text.
func tokenRuns(dst []editor.Token, text string, runs []projection.Run) []editor.Token {
	return tokenRunsBase(dst, text, runs, editor.TokenText)
}

func tokenRunsBase(dst []editor.Token, text string, runs []projection.Run, base editor.TokenKind) []editor.Token {
	at := 0
	for _, r := range runs {
		start, end := max(0, min(r.Start, len(text))), max(0, min(r.End, len(text)))
		if end <= at {
			continue
		}
		if start > at {
			dst = append(dst, editor.Token{End: start, Kind: base})
		}
		dst = append(dst, editor.Token{End: end, Kind: tokenKind(r.Style &^ projection.Link)})
		at = end
	}
	if at > 0 && at < len(text) {
		dst = append(dst, editor.Token{End: len(text), Kind: base})
	}
	return dst
}

// strikeShortcut is the strike chord: Alt+Shift+5 on Linux/Windows and
// Ctrl+Shift+` on macOS.
func strikeShortcut() (ui.Modifiers, ui.Key) {
	if runtime.GOOS == "darwin" {
		return ui.Ctrl | ui.Shift, ui.KeyBackquote
	}
	return ui.Alt | ui.Shift, ui.Key5
}

// tokenKind maps a projection style to the editor token kind whose theme
// carries that face. MyGo gives a token one kind, so every combination of
// bold, italic, strikethrough and inline code owns a token slot; the code
// highlighter remaps its syntax tokens into a small category palette
// (codeTokenKind) so the remaining slots are free for composed prose.
// Underline uses the one spare slot for plain underlines (see editorTheme).
func tokenKind(style projection.Style) editor.TokenKind {
	if style&projection.Underline != 0 {
		return editor.TokenInvalid
	}
	switch style {
	case projection.Bold:
		return editor.TokenStrong
	case projection.Italic:
		return editor.TokenEmphasis
	case projection.Strikethrough:
		return editor.TokenVariable
	case projection.Bold | projection.Italic:
		return editor.TokenPunctuation
	case projection.Bold | projection.Strikethrough:
		return editor.TokenConstant
	case projection.Italic | projection.Strikethrough:
		return editor.TokenNumber
	case projection.Bold | projection.Italic | projection.Strikethrough:
		return editor.TokenString
	case projection.Code:
		return editor.TokenCode
	case projection.Bold | projection.Code:
		return editor.TokenEscape
	case projection.Italic | projection.Code:
		return editor.TokenOperator
	case projection.Strikethrough | projection.Code:
		return editor.TokenTag
	case projection.Bold | projection.Italic | projection.Code:
		return editor.TokenAttribute
	case projection.Bold | projection.Strikethrough | projection.Code:
		return editor.TokenMeta
	case projection.Italic | projection.Strikethrough | projection.Code:
		return editor.TokenLink
	case projection.Bold | projection.Italic | projection.Strikethrough | projection.Code:
		return editor.TokenInserted
	}
	return editor.TokenText
}

// linkColor is the link label colour in the light and dark themes.
func linkColor() s.Color { return s.LightDark(s.Hex("#0969da"), s.Hex("#58a6ff")) }

// linkSemanticKind is the token kind whose theme colour link labels use.
// SemanticTokens only take a token's colour, so reusing Heading's slot keeps
// every prose combination and code token kind unchanged.
const linkSemanticKind = editor.TokenHeading

// linkSemanticTokens overlays link label colours through SemanticTokens,
// which paint colour without replacing the label's bold/italic/code faces.
// The one prose combination rendered through TokenLink (italic + strike +
// code) also receives a TokenCode overlay outside links, because TokenLink's
// theme colour is the link colour used by MyGo's definition-link cursor.
func linkSemanticTokens(runs []projection.Run) []editor.SemanticToken {
	var links []projection.Run
	var out []editor.SemanticToken
	for _, r := range runs {
		if r.Style&projection.Link == 0 || r.End <= r.Start {
			continue
		}
		links = append(links, r)
		out = append(out, editor.SemanticToken{Start: r.Start, End: r.End, Kind: linkSemanticKind})
	}
	codeCombo := projection.Italic | projection.Strikethrough | projection.Code
	var combo []editor.SemanticToken
	for _, r := range runs {
		if r.Style != codeCombo || r.End <= r.Start {
			continue
		}
		start := r.Start
		for _, l := range links {
			if l.End <= start || l.Start >= r.End {
				continue
			}
			if l.Start > start {
				combo = append(combo, editor.SemanticToken{Start: start, End: l.Start, Kind: editor.TokenCode})
			}
			start = max(start, l.End)
		}
		if start < r.End {
			combo = append(combo, editor.SemanticToken{Start: start, End: r.End, Kind: editor.TokenCode})
		}
	}
	return append(out, combo...)
}

// editorTheme is the editor's theme template: prose faces and every
// combination draw in the window's text colour (Palette.Text) or the inline
// code colour, with matching decorations, so prose follows the light/dark
// theme. Zero fields still resolve from MyGo's DefaultTheme.
//
// Combined prose uses token slots also named by MyGo's syntax tokens; fenced
// code tokens are remapped in codeTokenKind into a category palette that keeps
// their default colours. TokenKeyword, TokenType, TokenFunction, TokenProperty,
// TokenRegexp, TokenComment, TokenHeading and TokenDeleted keep MyGo's default
// styles (including the red fenced diff deletion lines).
func editorTheme() *editor.Theme {
	text := s.Palette.Text
	code := s.LightDark(s.Hex("#0a3069"), s.Hex("#a5d6ff"))
	th := &editor.Theme{}
	th.Tokens[editor.TokenStrong] = editor.TokenStyle{Color: text, Bold: true}
	th.Tokens[editor.TokenEmphasis] = editor.TokenStyle{Color: text, Italic: true}
	th.Tokens[editor.TokenVariable] = editor.TokenStyle{Color: text, Strikethrough: true}
	th.Tokens[editor.TokenPunctuation] = editor.TokenStyle{Color: text, Bold: true, Italic: true}
	th.Tokens[editor.TokenConstant] = editor.TokenStyle{Color: text, Bold: true, Strikethrough: true}
	th.Tokens[editor.TokenNumber] = editor.TokenStyle{Color: text, Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenString] = editor.TokenStyle{Color: text, Bold: true, Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenCode] = editor.TokenStyle{Color: code, Font: "monospace"}
	th.Tokens[editor.TokenEscape] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true}
	th.Tokens[editor.TokenOperator] = editor.TokenStyle{Color: code, Font: "monospace", Italic: true}
	th.Tokens[editor.TokenTag] = editor.TokenStyle{Color: code, Font: "monospace", Strikethrough: true}
	th.Tokens[editor.TokenAttribute] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true, Italic: true}
	th.Tokens[editor.TokenMeta] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true, Strikethrough: true}
	// MyGo paints its definition-link cursor and underline with TokenLink;
	// it is also the italic+strikethrough+code slot, whose code colour is
	// restored by SemanticTokens outside links.
	th.Tokens[editor.TokenLink] = editor.TokenStyle{Color: linkColor(), Font: "monospace", Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenInserted] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true, Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenInvalid] = editor.TokenStyle{Color: text, Underline: true}
	// Link labels reuse the Heading token kind through SemanticTokens; give
	// it the link colour while code headings keep their colour family.
	th.Tokens[editor.TokenHeading] = editor.TokenStyle{Color: linkColor(), Bold: true}
	return th
}
