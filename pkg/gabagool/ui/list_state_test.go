package ui

import (
	"fmt"
	"reflect"
	"testing"
)

func items(n int) []MenuItem {
	out := make([]MenuItem, n)
	for i := range out {
		out[i] = MenuItem{Text: fmt.Sprintf("Item %02d", i+1)}
	}
	return out
}

func TestDownOnLastWrapsToTop(t *testing.T) {
	s := NewListState(items(20), 19, 11, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	if s.Selected != 0 || s.VisibleStart != 0 || s.LastJump() != JumpFar {
		t.Fatalf("%+v", s)
	}
}

func TestUpOnFirstWrapsToLastPage(t *testing.T) {
	s := NewListState(items(20), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-1)
	if s.Selected != 19 || s.VisibleStart != 11 || s.LastJump() != JumpFar {
		t.Fatalf("%+v", s)
	}
}

func TestUpOnFirstWithShortListKeepsStart(t *testing.T) {
	s := NewListState(items(5), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-1)
	if s.Selected != 4 || s.VisibleStart != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestSingleRowMoveIsStepJump(t *testing.T) {
	s := NewListState(items(20), 3, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	if s.Selected != 4 || s.LastJump() != JumpStep {
		t.Fatalf("%+v", s)
	}
}

func TestPageRightSkipsToFirstOffscreen(t *testing.T) {
	s := NewListState(items(30), 4, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(9)
	if s.Selected != 9 || s.VisibleStart != 9 || s.LastJump() != JumpFar {
		t.Fatalf("%+v", s)
	}
}

func TestPageRightOnLastPageGoesToBottomOfPage(t *testing.T) {
	s := NewListState(items(20), 12, 11, false)
	s.SetPageSize(9)
	s.MoveSelection(9)
	if s.Selected != 19 || s.VisibleStart != 11 {
		t.Fatalf("%+v", s)
	}
}

func TestPageRightOnShortLastPageClampsToLastItem(t *testing.T) {
	s := NewListState(items(12), 10, 9, false)
	s.SetPageSize(9)
	s.MoveSelection(9)
	if s.Selected != 11 || s.VisibleStart != 9 {
		t.Fatalf("%+v", s)
	}
}

func TestPageLeftGoesToTopOfPageFirst(t *testing.T) {
	s := NewListState(items(30), 14, 9, false)
	s.SetPageSize(9)
	s.MoveSelection(-9)
	if s.Selected != 9 || s.VisibleStart != 9 {
		t.Fatalf("%+v", s)
	}
}

func TestPageLeftFromTopOfPageGoesBackAPage(t *testing.T) {
	s := NewListState(items(30), 9, 9, false)
	s.SetPageSize(9)
	s.MoveSelection(-9)
	if s.Selected != 0 || s.VisibleStart != 0 {
		t.Fatalf("%+v", s)
	}
	s = NewListState(items(30), 18, 18, false)
	s.SetPageSize(9)
	s.MoveSelection(-9)
	if s.Selected != 9 || s.VisibleStart != 9 {
		t.Fatalf("%+v", s)
	}
}

func TestPageLeftOnFirstPageTopStays(t *testing.T) {
	s := NewListState(items(30), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-9)
	if s.Selected != 0 || s.VisibleStart != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestMoveItemSkipsNotReorderable(t *testing.T) {
	list := items(5)
	list[2].NotReorderable = true
	s := NewListState(list, 1, 0, false)
	s.SetPageSize(9)
	s.MoveItem(1)
	if s.Selected != 1 || s.Items[1].Text != "Item 02" || s.Items[2].Text != "Item 03" {
		t.Fatalf("%+v", s)
	}
	s.Selected = 3
	s.MoveItem(-1)
	if s.Selected != 3 || s.Items[3].Text != "Item 04" {
		t.Fatalf("%+v", s)
	}
}

func TestMoveItemPageJumpStopsAtNotReorderable(t *testing.T) {
	list := items(10)
	list[4].NotReorderable = true
	s := NewListState(list, 1, 0, false)
	s.SetPageSize(9)
	s.MoveItem(5)
	if s.Selected != 3 || s.Items[3].Text != "Item 02" {
		t.Fatalf("%+v", s)
	}
}

func TestMoveItemCarriesChosenState(t *testing.T) {
	list := items(4)
	list[1].Selected = true
	s := NewListState(list, 1, 0, true)
	s.SetPageSize(9)
	s.MoveItem(1)
	if s.Selected != 2 || !s.Chosen[2] || s.Chosen[1] || len(s.Chosen) != 1 {
		t.Fatalf("%+v", s)
	}
	if s.Items[2].Text != "Item 02" {
		t.Fatalf("%+v", s.Items)
	}
}

func TestMoveItemCallsOnReorder(t *testing.T) {
	var calls [][2]int
	s := NewListState(items(5), 1, 0, false)
	s.SetPageSize(9)
	s.OnReorder = func(from, to int) { calls = append(calls, [2]int{from, to}) }
	s.MoveItem(1)
	s.MoveItem(2)
	want := [][2]int{{1, 2}, {2, 3}, {3, 4}}
	if !reflect.DeepEqual(calls, want) || s.Selected != 4 {
		t.Fatalf("%v %+v", calls, s)
	}
}

func TestMoveItemAtEdgesIsNoOp(t *testing.T) {
	called := false
	s := NewListState(items(3), 0, 0, false)
	s.SetPageSize(9)
	s.OnReorder = func(from, to int) { called = true }
	s.MoveItem(-1)
	s.Selected = 2
	s.MoveItem(1)
	if called || s.Selected != 2 || s.Items[0].Text != "Item 01" {
		t.Fatalf("%+v", s)
	}
}

func TestLeavingMultiSelectClearsChosen(t *testing.T) {
	list := items(4)
	list[0].Selected = true
	list[2].Selected = true
	s := NewListState(list, 1, 0, true)
	s.SetPageSize(9)
	s.ToggleMultiSelect()
	if s.MultiSelect {
		t.Fatalf("%+v", s)
	}
	if !reflect.DeepEqual(s.Chosen, map[int]bool{1: true}) {
		t.Fatalf("%v", s.Chosen)
	}
	for i, it := range s.Items {
		if it.Selected != (i == 1) {
			t.Fatalf("item %d selected=%v", i, it.Selected)
		}
	}
}

func TestEnteringMultiSelectKeepsChosen(t *testing.T) {
	s := NewListState(items(4), 1, 0, false)
	s.SetPageSize(9)
	s.updateSelectionState()
	s.ToggleMultiSelect()
	if !s.MultiSelect || !reflect.DeepEqual(s.Chosen, map[int]bool{1: true}) {
		t.Fatalf("%+v", s)
	}
}

func TestToggleSelectionIgnoresNotMultiSelectable(t *testing.T) {
	list := items(3)
	list[1].NotMultiSelectable = true
	s := NewListState(list, 0, 0, true)
	s.ToggleSelection(1)
	s.ToggleSelection(-1)
	s.ToggleSelection(3)
	if len(s.Chosen) != 0 || s.Items[1].Selected {
		t.Fatalf("%+v", s)
	}
	s.ToggleSelection(0)
	if !s.Chosen[0] || !s.Items[0].Selected {
		t.Fatalf("%+v", s)
	}
	s.ToggleSelection(0)
	if len(s.Chosen) != 0 || s.Items[0].Selected {
		t.Fatalf("%+v", s)
	}
}

func TestSelectAllAndDeselectAllSkipNotMultiSelectable(t *testing.T) {
	list := items(4)
	list[2].NotMultiSelectable = true
	s := NewListState(list, 0, 0, true)
	s.SelectAll()
	if !reflect.DeepEqual(s.SelectedIndices(), []int{0, 1, 3}) {
		t.Fatalf("%v", s.SelectedIndices())
	}
	s.DeselectAll()
	if len(s.Chosen) != 0 {
		t.Fatalf("%v", s.Chosen)
	}
	for _, it := range s.Items {
		if it.Selected {
			t.Fatalf("%+v", s.Items)
		}
	}
}

func TestSingleSelectMarksOnlyFocused(t *testing.T) {
	s := NewListState(items(5), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	s.MoveSelection(1)
	for i, it := range s.Items {
		if it.Selected != (i == 2) {
			t.Fatalf("item %d selected=%v", i, it.Selected)
		}
	}
	if !reflect.DeepEqual(s.Chosen, map[int]bool{2: true}) {
		t.Fatalf("%v", s.Chosen)
	}
}

func TestMultiSelectMovesDoNotTouchChosen(t *testing.T) {
	s := NewListState(items(5), 0, 0, true)
	s.SetPageSize(9)
	s.ToggleSelection(0)
	s.MoveSelection(1)
	if !reflect.DeepEqual(s.Chosen, map[int]bool{0: true}) {
		t.Fatalf("%v", s.Chosen)
	}
}

func TestSelectedIndicesSorted(t *testing.T) {
	s := NewListState(items(40), 0, 0, true)
	for _, i := range []int{31, 2, 17, 9, 25, 4, 38, 0, 13} {
		s.ToggleSelection(i)
	}
	want := []int{0, 2, 4, 9, 13, 17, 25, 31, 38}
	for n := 0; n < 20; n++ {
		if got := s.SelectedIndices(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%v", got)
		}
	}
}

func TestNewListStateSeedsChosenAndClampsSelected(t *testing.T) {
	list := items(4)
	list[3].Selected = true
	s := NewListState(list, 9, 0, true)
	if s.Selected != 0 || !reflect.DeepEqual(s.Chosen, map[int]bool{3: true}) {
		t.Fatalf("%+v", s)
	}
	s = NewListState(list, -2, 0, true)
	if s.Selected != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestSetPageSizeKeepsSelectionVisible(t *testing.T) {
	s := NewListState(items(30), 12, 8, false)
	s.SetPageSize(9)
	if s.VisibleStart != 8 {
		t.Fatalf("%+v", s)
	}
	s.SetPageSize(3)
	if s.PageSize != 3 || s.VisibleStart != 10 {
		t.Fatalf("%+v", s)
	}
	s.SetPageSize(20)
	if s.VisibleStart != 10 {
		t.Fatalf("%+v", s)
	}
}

func TestScrollToMovesWindowMinimally(t *testing.T) {
	s := NewListState(items(30), 0, 5, false)
	s.SetPageSize(9)
	s.ScrollTo(7)
	if s.VisibleStart != 5 {
		t.Fatalf("%+v", s)
	}
	s.ScrollTo(2)
	if s.VisibleStart != 2 || s.LastJump() != JumpFar {
		t.Fatalf("%+v", s)
	}
	s.ScrollTo(15)
	if s.VisibleStart != 7 {
		t.Fatalf("%+v", s)
	}
}

func TestClampFixesBounds(t *testing.T) {
	s := NewListState(items(5), 0, 0, false)
	s.Selected = 9
	s.VisibleStart = 7
	s.Clamp()
	if s.Selected != 4 || s.VisibleStart != 4 {
		t.Fatalf("%+v", s)
	}
}

func TestRowTextPrefixes(t *testing.T) {
	list := items(3)
	list[1].Selected = true
	list[2].NotMultiSelectable = true
	s := NewListState(list, 0, 0, false)
	if got := s.RowText(0); got != "Item 01" {
		t.Fatal(got)
	}
	s.MultiSelect = true
	if got := s.RowText(0); got != "☐ Item 01" {
		t.Fatal(got)
	}
	if got := s.RowText(1); got != "☑ Item 02" {
		t.Fatal(got)
	}
	if got := s.RowText(2); got != "Item 03" {
		t.Fatal(got)
	}
	s.Reorder = true
	if got := s.RowText(0); got != "☐ ↕ Item 01" {
		t.Fatal(got)
	}
	if got := s.RowText(1); got != "☑ Item 02" {
		t.Fatal(got)
	}
	s.MultiSelect = false
	if got := s.RowText(0); got != "↕ Item 01" {
		t.Fatal(got)
	}
}

func TestEmptyListMovesAreNoOps(t *testing.T) {
	s := NewListState(nil, 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	s.MoveSelection(-1)
	s.MoveSelection(9)
	s.MoveSelection(-9)
	s.MoveItem(1)
	s.MoveItem(-9)
	s.ToggleSelection(0)
	s.SelectAll()
	s.DeselectAll()
	s.Clamp()
	if s.Selected != 0 || s.VisibleStart != 0 || len(s.Chosen) != 0 || len(s.SelectedIndices()) != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestPageLeftAtTopOfFirstPageIsNoJump(t *testing.T) {
	s := NewListState(items(30), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-1)
	s.MoveSelection(1)
	if s.LastJump() != JumpFar {
		t.Fatalf("wrap back %v", s.LastJump())
	}
	s.MoveSelection(-9)
	if s.Selected != 0 || s.VisibleStart != 0 || s.LastJump() != JumpNone {
		t.Fatalf("%+v %v", s, s.LastJump())
	}
}

func TestScrollToWithoutMoveClearsJump(t *testing.T) {
	s := NewListState(items(30), 0, 5, false)
	s.SetPageSize(9)
	s.ScrollTo(2)
	if s.LastJump() != JumpFar {
		t.Fatalf("%v", s.LastJump())
	}
	s.ScrollTo(4)
	if s.VisibleStart != 2 || s.LastJump() != JumpNone {
		t.Fatalf("%+v %v", s, s.LastJump())
	}
}

func TestMoveItemSetsJump(t *testing.T) {
	s := NewListState(items(30), 29, 21, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	if s.LastJump() != JumpFar {
		t.Fatalf("%v", s.LastJump())
	}
	s.MoveItem(1)
	if s.Selected != 1 || s.LastJump() != JumpStep {
		t.Fatalf("%+v %v", s, s.LastJump())
	}
	s.MoveItem(-1)
	s.MoveItem(-1)
	if s.Selected != 0 || s.LastJump() != JumpNone {
		t.Fatalf("%+v %v", s, s.LastJump())
	}
	s.MoveItem(9)
	if s.Selected != 9 || s.LastJump() != JumpFar {
		t.Fatalf("%+v %v", s, s.LastJump())
	}
}

func TestSingleItemWrapIsNoJump(t *testing.T) {
	s := NewListState(items(1), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	if s.LastJump() != JumpNone {
		t.Fatalf("%v", s.LastJump())
	}
}

func TestUnchangedPageSizeLeavesStateAlone(t *testing.T) {
	s := NewListState(items(30), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-1)
	seq := s.jumpSeq
	s.Selected = 3
	s.SetPageSize(9)
	if s.VisibleStart != 21 || s.LastJump() != JumpFar || s.jumpSeq != seq {
		t.Fatalf("%+v %v", s, s.LastJump())
	}
}

func TestStructLiteralListStateWritersDoNotPanic(t *testing.T) {
	s := &ListState{Items: items(4), PageSize: 9, MultiSelect: true}
	s.ToggleSelection(1)
	if !reflect.DeepEqual(s.SelectedIndices(), []int{1}) {
		t.Fatalf("%v", s.Chosen)
	}
	s = &ListState{Items: items(4), PageSize: 9, MultiSelect: true}
	s.SelectAll()
	if len(s.SelectedIndices()) != 4 {
		t.Fatalf("%v", s.Chosen)
	}
	s = &ListState{Items: items(4), PageSize: 9, MultiSelect: true}
	s.MoveItem(1)
	if s.Selected != 1 || s.Items[1].Text != "Item 01" {
		t.Fatalf("%+v", s.Items)
	}
}

func withHeaders(n int, headers ...int) []MenuItem {
	out := items(n)
	for _, h := range headers {
		out[h].Header = true
	}
	return out
}

func TestDownStepsOverHeader(t *testing.T) {
	s := NewListState(withHeaders(8, 0, 3), 2, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	if s.Selected != 4 {
		t.Fatalf("%+v", s)
	}
}

func TestUpStepsOverHeaders(t *testing.T) {
	s := NewListState(withHeaders(8, 0, 3, 4), 5, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-1)
	if s.Selected != 2 {
		t.Fatalf("%+v", s)
	}
}

func TestDownWrapsPastLeadingHeader(t *testing.T) {
	s := NewListState(withHeaders(8, 0, 4), 7, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	if s.Selected != 1 || s.LastJump() != JumpFar {
		t.Fatalf("%+v", s)
	}
}

func TestUpWrapsPastTrailingHeader(t *testing.T) {
	s := NewListState(withHeaders(10, 0, 9), 1, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-1)
	if s.Selected != 8 {
		t.Fatalf("%+v", s)
	}
}

func TestPageRightLandsOnRowAfterHeader(t *testing.T) {
	s := NewListState(withHeaders(30, 9), 4, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(9)
	if s.Selected != 10 || s.VisibleStart != 9 {
		t.Fatalf("%+v", s)
	}
}

func TestPageLeftLandsOffHeader(t *testing.T) {
	s := NewListState(withHeaders(30, 9), 12, 9, false)
	s.SetPageSize(9)
	s.MoveSelection(-9)
	if s.Selected != 8 || s.VisibleStart != 8 {
		t.Fatalf("%+v", s)
	}
}

func TestPageLeftFallsForwardAtTop(t *testing.T) {
	s := NewListState(withHeaders(20, 0), 3, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(-9)
	if s.Selected != 1 {
		t.Fatalf("%+v", s)
	}
}

func TestInitialSelectionOnHeaderMovesToNextRow(t *testing.T) {
	rows := withHeaders(8, 0, 3)
	if s := NewListState(rows, 3, 0, false); s.Selected != 4 {
		t.Fatalf("%+v", s)
	}
	if s := NewListState(rows, 0, 0, false); s.Selected != 1 {
		t.Fatalf("%+v", s)
	}
}

func TestClampMovesOffHeader(t *testing.T) {
	s := NewListState(withHeaders(6, 0, 5), 2, 0, false)
	s.Selected = 0
	s.Clamp()
	if s.Selected != 1 {
		t.Fatalf("%+v", s)
	}
	s.Selected = 5
	s.Clamp()
	if s.Selected != 4 {
		t.Fatalf("%+v", s)
	}
}

func TestSelectAllSkipsHeaders(t *testing.T) {
	s := NewListState(withHeaders(5, 0, 3), 1, 0, true)
	s.SelectAll()
	if got := s.SelectedIndices(); !reflect.DeepEqual(got, []int{1, 2, 4}) {
		t.Fatalf("%v", got)
	}
}

func TestToggleSelectionIgnoresHeader(t *testing.T) {
	s := NewListState(withHeaders(5, 0), 1, 0, true)
	s.ToggleSelection(0)
	if len(s.Chosen) != 0 || s.Items[0].Selected {
		t.Fatalf("%+v", s)
	}
}

func TestHeaderIsNotReorderable(t *testing.T) {
	s := NewListState(withHeaders(4, 2), 1, 0, false)
	s.SetPageSize(9)
	s.MoveItem(1)
	if s.Selected != 1 || !s.Items[2].Header {
		t.Fatalf("%+v", s)
	}
}

func TestOnlyHeadersNeverMoves(t *testing.T) {
	s := NewListState(withHeaders(3, 0, 1, 2), 0, 0, false)
	s.SetPageSize(9)
	s.MoveSelection(1)
	s.MoveSelection(9)
	if s.Selected != 0 || s.Selectable(0) || len(s.Chosen) != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestRowTextHeaderHasNoCheckbox(t *testing.T) {
	s := NewListState(withHeaders(3, 0), 1, 0, false)
	s.MultiSelect = true
	if got := s.RowText(0); got != "Item 01" {
		t.Fatal(got)
	}
	if got := s.RowText(1); got != "☐ Item 02" {
		t.Fatal(got)
	}
}
