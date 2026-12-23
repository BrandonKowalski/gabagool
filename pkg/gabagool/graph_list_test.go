package gabagool

import (
	"reflect"
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

func TestGraphCellsSingleLane(t *testing.T) {
	rows := []GraphRow{
		{ID: 3, ParentID: 2},
		{ID: 2, ParentID: 1},
		{ID: 1, ParentID: 0},
	}
	want := [][]graphCell{
		{{Down: true, Dot: true}},
		{{Up: true, Down: true, Dot: true}},
		{{Up: true, Dot: true}},
	}
	if got := graphCells(rows, 1); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestGraphCellsForkFromOtherLane(t *testing.T) {
	rows := []GraphRow{
		{ID: 3, ParentID: 1, Lane: 1},
		{ID: 2, ParentID: 1, Lane: 0},
		{ID: 1, ParentID: 0, Lane: 0},
	}
	want := [][]graphCell{
		{{}, {Down: true, Dot: true}},
		{{Down: true, Dot: true}, {Up: true, Down: true}},
		{{Up: true, Dot: true}, {Up: true, Fork: true}},
	}
	if got := graphCells(rows, 2); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestGraphCellsCurrentMarked(t *testing.T) {
	rows := []GraphRow{
		{ID: 3, ParentID: 2},
		{ID: 2, ParentID: 1, Current: true},
		{ID: 1, ParentID: 0},
	}
	got := graphCells(rows, 1)
	for i, row := range got {
		c := row[0]
		if !c.Dot || c.Current != (i == 1) {
			t.Fatalf("row %d %+v", i, c)
		}
	}
}

func TestGraphCellsParentNotLoaded(t *testing.T) {
	rows := []GraphRow{
		{ID: 5, ParentID: 99, Lane: 1},
		{ID: 4, ParentID: 3, Lane: 0},
		{ID: 3, ParentID: 2, Lane: 0},
	}
	want := [][]graphCell{
		{{}, {Down: true, Dot: true}},
		{{Down: true, Dot: true}, {Up: true, Down: true}},
		{{Up: true, Dot: true}, {Up: true}},
	}
	if got := graphCells(rows, 2); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestGraphCellsRootEndsLine(t *testing.T) {
	rows := []GraphRow{
		{ID: 3, ParentID: 1, Lane: 0},
		{ID: 2, ParentID: 0, Lane: 1},
		{ID: 1, ParentID: 0, Lane: 0},
	}
	want := [][]graphCell{
		{{Down: true, Dot: true}, {}},
		{{Up: true, Down: true}, {Dot: true}},
		{{Up: true, Dot: true}, {}},
	}
	if got := graphCells(rows, 2); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestGraphLanePaletteDistinctUnderDefaultTheme(t *testing.T) {
	useTestUI(t)
	p := graphLanePalette()
	if len(p) < 4 {
		t.Fatalf("palette %v", p)
	}
	for i, c := range p {
		if graphSameRGB(c, graphBackdrop) {
			t.Fatalf("lane %d %v matches the background", i, c)
		}
		for j := i + 1; j < len(p); j++ {
			if graphSameRGB(c, p[j]) {
				t.Fatalf("lanes %d and %d share %v", i, j, c)
			}
		}
	}
}

func TestGraphHollowDotLeavesBackgroundInside(t *testing.T) {
	useTestUI(t)
	surface, err := sdl.CreateRGBSurfaceWithFormat(0, 640, 480, 32, uint32(sdl.PIXELFORMAT_RGBA32))
	if err != nil {
		t.Fatal(err)
	}
	defer surface.Free()
	r, err := sdl.CreateSoftwareRenderer(surface)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Destroy()
	t.Cleanup(internal.ResetTextCache)

	s := newGraphListScreen(DefaultGraphListOptions("Saves", []GraphRow{{ID: 1, Text: "Only"}}, 1))
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	root.Update(0)
	r.SetDrawColor(200, 0, 0, 255)
	r.Clear()
	root.Draw(internal.NewDrawer(r))

	x := int32(s.gutter.rect.X + graphLaneWidth()/2)
	y := int32(s.list.RowTop(0) + ui.T().RowHeight/2)
	pixel := func(px, py int32) sdl.Color {
		b := snapshot(t, r, sdl.Rect{X: px, Y: py, W: 1, H: 1})
		return sdl.Color{R: b[0], G: b[1], B: b[2], A: b[3]}
	}
	if c := pixel(x, y); !graphSameRGB(c, sdl.Color{R: 200}) {
		t.Fatalf("center %v, want the background", c)
	}
	if c := pixel(x-int32(ui.T().SpaceS)+1, y); !graphSameRGB(c, graphLanePalette()[0]) {
		t.Fatalf("ring %v, want the lane color", c)
	}
}

func testGraphRows(n int) []GraphRow {
	rows := make([]GraphRow, n)
	for i := range rows {
		rows[i] = GraphRow{ID: n - i, ParentID: n - i - 1, Text: "Snapshot"}
	}
	return rows
}

func newTestGraphScreen(t *testing.T, opts GraphListOptions) *graphListScreen {
	t.Helper()
	useTestUI(t)
	s := newGraphListScreen(opts)
	s.list.InputDelay = 0
	graphFrame(s)
	return s
}

func graphFrame(s *graphListScreen) {
	s.Tick(testFrame)
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	root.Update(testFrame)
}

func pressGraph(s *graphListScreen, b constants.VirtualButton) Outcome {
	o := s.HandleInput(ui.Event{Button: b, Pressed: true})
	s.HandleInput(ui.Event{Button: b})
	graphFrame(s)
	return o
}

func TestGraphListLoadMoreAtEnd(t *testing.T) {
	opts := DefaultGraphListOptions("Saves", testGraphRows(3), 1)
	opts.MoreAvailable = true
	s := newTestGraphScreen(t, opts)
	if o := pressGraph(s, constants.VirtualButtonDown); o.Done {
		t.Fatal("first Down ended the screen")
	}
	if o := pressGraph(s, constants.VirtualButtonDown); !o.Done {
		t.Fatal("reaching the last row did not end the screen")
	}
	res, err := s.Result()
	if err != nil || res.Action != GraphListLoadMore || res.Selected != 2 {
		t.Fatalf("%+v %v", res, err)
	}

	opts = DefaultGraphListOptions("Saves", testGraphRows(3), 1)
	s = newTestGraphScreen(t, opts)
	pressGraph(s, constants.VirtualButtonDown)
	if o := pressGraph(s, constants.VirtualButtonDown); o.Done {
		t.Fatal("last row ended the screen without more available")
	}
}

func TestGraphListSelectAndCancel(t *testing.T) {
	s := newTestGraphScreen(t, DefaultGraphListOptions("Saves", testGraphRows(3), 1))
	pressGraph(s, constants.VirtualButtonDown)
	if o := pressGraph(s, constants.VirtualButtonA); !o.Done {
		t.Fatal("A did not end the screen")
	}
	res, err := s.Result()
	if err != nil || res.Action != GraphListSelected || res.Selected != 1 {
		t.Fatalf("%+v %v", res, err)
	}

	s = newTestGraphScreen(t, DefaultGraphListOptions("Saves", testGraphRows(3), 1))
	if o := pressGraph(s, constants.VirtualButtonB); !o.Done {
		t.Fatal("B did not end the screen")
	}
	if _, err := s.Result(); err != ErrCancelled {
		t.Fatalf("err %v", err)
	}
}

func TestGraphListWindowCloseCancels(t *testing.T) {
	useRunWindow(t)
	pushQuit()
	res, err := GraphList(DefaultGraphListOptions("History", testGraphRows(3), 1))
	if !IsCancelled(err) {
		t.Fatalf("result %+v err %v", res, err)
	}
	if res != nil {
		t.Fatalf("result %+v", res)
	}
}
