package ui

import "sort"

type JumpKind int

const (
	JumpNone JumpKind = iota
	JumpStep
	JumpFar
)

type ListState struct {
	Items        []MenuItem
	Selected     int
	VisibleStart int
	PageSize     int
	MultiSelect  bool
	Reorder      bool
	Chosen       map[int]bool
	OnReorder    func(from, to int)

	lastJump JumpKind
	jumpSeq  uint64
}

func NewListState(items []MenuItem, selected, visibleStart int, multiSelect bool) *ListState {
	if selected < 0 || selected >= len(items) {
		selected = 0
	}
	chosen := make(map[int]bool)
	for i := range items {
		if items[i].Selected && !items[i].Header {
			chosen[i] = true
		}
	}
	st := &ListState{
		Items:        items,
		Selected:     selected,
		VisibleStart: visibleStart,
		MultiSelect:  multiSelect,
		Chosen:       chosen,
	}
	st.Selected = st.settle(st.Selected)
	return st
}

func (s *ListState) Selectable(i int) bool {
	return i >= 0 && i < len(s.Items) && !s.Items[i].Header
}

func (s *ListState) nearestSelectable(i, dir int, wrap bool) int {
	n := len(s.Items)
	if n == 0 {
		return -1
	}
	if wrap {
		for k := 0; k < n; k++ {
			idx := ((i+k*dir)%n + n) % n
			if s.Selectable(idx) {
				return idx
			}
		}
		return -1
	}
	for idx := i; idx >= 0 && idx < n; idx += dir {
		if s.Selectable(idx) {
			return idx
		}
	}
	for idx := i - dir; idx >= 0 && idx < n; idx -= dir {
		if s.Selectable(idx) {
			return idx
		}
	}
	return -1
}

func (s *ListState) settle(i int) int {
	if s.Selectable(i) {
		return i
	}
	if found := s.nearestSelectable(i, 1, false); found >= 0 {
		return found
	}
	return i
}

func (s *ListState) chosen() map[int]bool {
	if s.Chosen == nil {
		s.Chosen = make(map[int]bool)
	}
	return s.Chosen
}

func (s *ListState) LastJump() JumpKind {
	return s.lastJump
}

func (s *ListState) record(jump JumpKind) {
	s.lastJump = jump
	s.jumpSeq++
}

func (s *ListState) SetPageSize(n int) {
	if n == s.PageSize {
		return
	}
	before := s.VisibleStart
	s.PageSize = n
	if s.Selected >= s.VisibleStart+s.PageSize {
		s.scrollTo(s.Selected)
	}
	if s.VisibleStart != before {
		s.record(JumpFar)
	}
}

func (s *ListState) MoveSelection(delta int) {
	if len(s.Items) == 0 {
		s.record(JumpNone)
		return
	}
	beforeSel, beforeStart := s.Selected, s.VisibleStart
	newIndex := s.Selected + delta
	jump := JumpStep
	dir := 1
	if delta < 0 {
		dir = -1
	}

	if delta == 1 {
		if newIndex >= len(s.Items) {
			newIndex = 0
			s.VisibleStart = 0
			jump = JumpFar
		}
	} else if delta == -1 {
		if newIndex < 0 {
			newIndex = len(s.Items) - 1
			if len(s.Items) > s.PageSize {
				s.VisibleStart = len(s.Items) - s.PageSize
			}
			jump = JumpFar
		}
	} else {
		jump = JumpFar
		if delta > 0 {
			firstOffScreen := s.VisibleStart + s.PageSize
			if firstOffScreen < len(s.Items) {
				newIndex = firstOffScreen
				s.VisibleStart = firstOffScreen
			} else {
				newIndex = min(s.VisibleStart+s.PageSize-1, len(s.Items)-1)
			}
		} else {
			if s.Selected != s.VisibleStart {
				newIndex = s.VisibleStart
			} else if s.VisibleStart > 0 {
				newStart := s.VisibleStart - s.PageSize
				if newStart < 0 {
					newStart = 0
				}
				newIndex = newStart
				s.VisibleStart = newStart
			} else {
				newIndex = 0
			}
		}
	}

	found := s.nearestSelectable(newIndex, dir, delta == 1 || delta == -1)
	if found < 0 {
		s.VisibleStart = beforeStart
		s.record(JumpNone)
		return
	}
	if delta == 1 && found < beforeSel {
		s.VisibleStart = 0
		jump = JumpFar
	} else if delta == -1 && found > beforeSel {
		if len(s.Items) > s.PageSize {
			s.VisibleStart = len(s.Items) - s.PageSize
		}
		jump = JumpFar
	}
	newIndex = found

	s.Selected = newIndex
	s.scrollTo(newIndex)
	s.updateSelectionState()
	if s.Selected == beforeSel && s.VisibleStart == beforeStart {
		jump = JumpNone
	}
	s.record(jump)
}

func (s *ListState) MoveItem(delta int) {
	before := s.Selected
	s.moveItem(delta)
	switch moved := s.Selected - before; {
	case moved == 0:
		s.record(JumpNone)
	case moved == 1 || moved == -1:
		s.record(JumpStep)
	default:
		s.record(JumpFar)
	}
}

func (s *ListState) moveItem(delta int) {
	if len(s.Items) == 0 {
		return
	}
	if delta == 1 && s.Selected >= len(s.Items)-1 {
		return
	}
	if delta == -1 && s.Selected <= 0 {
		return
	}

	steps := delta
	if delta > 1 || delta < -1 {
		if delta > 0 {
			steps = 1
		} else {
			steps = -1
		}
		targetIndex := s.Selected + delta
		targetIndex = max(0, min(targetIndex, len(s.Items)-1))

		for s.Selected != targetIndex {
			if !s.moveItemOneStep(steps) {
				break
			}
		}
		return
	}

	s.moveItemOneStep(steps)
}

func (s *ListState) moveItemOneStep(direction int) bool {
	currentIndex := s.Selected
	var targetIndex int

	if direction > 0 {
		if currentIndex >= len(s.Items)-1 {
			return false
		}
		targetIndex = currentIndex + 1
	} else {
		if currentIndex <= 0 {
			return false
		}
		targetIndex = currentIndex - 1
	}

	if s.Items[currentIndex].NotReorderable || s.Items[targetIndex].NotReorderable ||
		s.Items[currentIndex].Header || s.Items[targetIndex].Header {
		return false
	}

	s.Items[currentIndex], s.Items[targetIndex] = s.Items[targetIndex], s.Items[currentIndex]

	if s.MultiSelect {
		currentSelected := s.Chosen[currentIndex]
		targetSelected := s.Chosen[targetIndex]

		delete(s.Chosen, currentIndex)
		delete(s.Chosen, targetIndex)

		if currentSelected {
			s.chosen()[targetIndex] = true
		}
		if targetSelected {
			s.chosen()[currentIndex] = true
		}
	}

	s.Selected = targetIndex
	s.scrollTo(targetIndex)

	if s.OnReorder != nil {
		s.OnReorder(currentIndex, targetIndex)
	}

	return true
}

func (s *ListState) ToggleMultiSelect() {
	s.MultiSelect = !s.MultiSelect

	if !s.MultiSelect {
		for i := range s.Items {
			s.Items[i].Selected = false
		}
		s.Chosen = make(map[int]bool)
	}

	s.updateSelectionState()
}

func (s *ListState) ToggleSelection(i int) {
	if i < 0 || i >= len(s.Items) || s.Items[i].NotMultiSelectable || s.Items[i].Header {
		return
	}

	s.Items[i].Selected = !s.Items[i].Selected
	if s.Items[i].Selected {
		s.chosen()[i] = true
	} else {
		delete(s.Chosen, i)
	}
}

func (s *ListState) SelectAll() {
	for i := range s.Items {
		if !s.Items[i].NotMultiSelectable && !s.Items[i].Header {
			s.Items[i].Selected = true
			s.chosen()[i] = true
		}
	}
}

func (s *ListState) DeselectAll() {
	for i := range s.Items {
		s.Items[i].Selected = false
	}
	s.Chosen = make(map[int]bool)
}

func (s *ListState) updateSelectionState() {
	if !s.MultiSelect {
		for i := range s.Items {
			s.Items[i].Selected = i == s.Selected && !s.Items[i].Header
		}
		if s.Selectable(s.Selected) {
			s.Chosen = map[int]bool{s.Selected: true}
		} else {
			s.Chosen = make(map[int]bool)
		}
	}
}

func (s *ListState) SelectedIndices() []int {
	indices := make([]int, 0, len(s.Chosen))
	for idx := range s.Chosen {
		indices = append(indices, idx)
	}
	sort.Ints(indices)
	return indices
}

func (s *ListState) ScrollTo(i int) {
	before := s.VisibleStart
	s.scrollTo(i)
	if s.VisibleStart != before {
		s.record(JumpFar)
	} else {
		s.record(JumpNone)
	}
}

func (s *ListState) scrollTo(index int) {
	if index < s.VisibleStart {
		s.VisibleStart = index
	} else if index >= s.VisibleStart+s.PageSize {
		s.VisibleStart = index - s.PageSize + 1
		if s.VisibleStart < 0 {
			s.VisibleStart = 0
		}
	}
}

func (s *ListState) Clamp() {
	if len(s.Items) == 0 {
		return
	}
	beforeSel, beforeStart := s.Selected, s.VisibleStart
	if s.Selected >= len(s.Items) {
		s.Selected = max(0, len(s.Items)-1)
	}
	if s.VisibleStart >= len(s.Items) {
		s.VisibleStart = max(0, len(s.Items)-1)
	}
	s.Selected = s.settle(s.Selected)
	if s.Selected != beforeSel || s.VisibleStart != beforeStart {
		s.record(JumpFar)
	}
}

func (s *ListState) RowText(i int) string {
	if i < 0 || i >= len(s.Items) {
		return ""
	}
	item := s.Items[i]
	text := item.Text
	if s.Reorder && i == s.Selected {
		text = "↕ " + text
	}
	if !s.MultiSelect || item.NotMultiSelectable || item.Header {
		return text
	}
	if item.Selected {
		return "☑ " + text
	}
	return "☐ " + text
}
