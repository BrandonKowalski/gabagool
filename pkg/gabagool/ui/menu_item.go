package ui

type MenuItem struct {
	Text               string
	Selected           bool
	Focused            bool
	NotMultiSelectable bool
	NotReorderable     bool
	Metadata           interface{}
	ImageFilename      string
	BackgroundFilename string
	Header             bool
	Value              string
}
