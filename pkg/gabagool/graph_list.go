package gabagool

import "errors"

type GraphRow struct {
	ID       int
	ParentID int
	Lane     int
	Current  bool
	Text     string
	Metadata any
}

type GraphListOptions struct {
	Title             string
	Rows              []GraphRow
	Lanes             int
	SelectedIndex     int
	VisibleStartIndex int
	MoreAvailable     bool
	UseSmallTitle     bool
	EmptyMessage      string
	FooterHelpItems   []FooterHelpItem
	StatusBar         StatusBarOptions
}

type GraphListAction int

const (
	GraphListSelected GraphListAction = iota
	GraphListLoadMore
)

type GraphListResult struct {
	Action            GraphListAction
	Selected          int
	VisibleStartIndex int
}

func DefaultGraphListOptions(title string, rows []GraphRow, lanes int) GraphListOptions {
	return GraphListOptions{
		Title:        title,
		Rows:         rows,
		Lanes:        lanes,
		EmptyMessage: "No items available",
		StatusBar:    DefaultStatusBarOptions(),
	}
}

func GraphList(o GraphListOptions) (*GraphListResult, error) {
	s := newGraphListScreen(o)
	err := Run(s)
	if errors.Is(err, ErrQuit) {
		return nil, ErrCancelled
	}
	if err != nil {
		return nil, err
	}
	return s.Result()
}

type graphCell struct {
	Up      bool
	Down    bool
	Dot     bool
	Current bool
	Fork    bool
}

func graphCells(rows []GraphRow, lanes int) [][]graphCell {
	lanes = max(lanes, 0)
	out := make([][]graphCell, len(rows))
	for i := range out {
		out[i] = make([]graphCell, lanes)
	}
	index := make(map[int]int, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		index[rows[i].ID] = i
	}
	last := len(rows) - 1
	for i, r := range rows {
		lane := r.Lane
		if lane < 0 || lane >= lanes {
			continue
		}
		out[i][lane].Dot = true
		out[i][lane].Current = r.Current
		end, fork := i, false
		if r.ParentID != 0 {
			end = last
			if j, ok := index[r.ParentID]; ok && j > i {
				end, fork = j, rows[j].Lane != lane
			}
		}
		if end <= i {
			continue
		}
		out[i][lane].Down = true
		for k := i + 1; k < end; k++ {
			out[k][lane].Up = true
			out[k][lane].Down = true
		}
		out[end][lane].Up = true
		if fork {
			out[end][lane].Fork = true
		}
	}
	return out
}
