package gabagool

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/img"
	"github.com/veandco/go-sdl2/sdl"
)

type sectionFrame struct {
	body ui.Component
}

func newSectionFrame(title string, opts DetailScreenOptions, content ui.Component) *sectionFrame {
	t := ui.T()
	var children []ui.Component
	if title != "" {
		children = append(children, ui.NewLabel(title, internal.Fonts.MediumFont, opts.TitleColor))
	}
	children = append(children, &sectionDivider{})
	if content != nil {
		children = append(children, ui.Inset(ui.Insets{Bottom: t.SpaceM}, content))
	}
	return &sectionFrame{body: ui.Column(t.SpaceS, children...)}
}

func (f *sectionFrame) Measure(c ui.Constraints) ui.Size { return f.body.Measure(c) }

func (f *sectionFrame) Layout(r sdl.FRect) { f.body.Layout(r) }

func (f *sectionFrame) Update(dt time.Duration) { f.body.Update(dt) }

func (f *sectionFrame) Draw(d *ui.Drawer) { f.body.Draw(d) }

type sectionDivider struct{ rect sdl.FRect }

func (v *sectionDivider) Measure(c ui.Constraints) ui.Size { return ui.Size{H: 1} }

func (v *sectionDivider) Layout(r sdl.FRect) { v.rect = roundRect(r) }

func (v *sectionDivider) Update(dt time.Duration) {}

func (v *sectionDivider) Draw(d *ui.Drawer) {
	d.FillRect(v.rect, fade(internal.GetTheme().TextColor, 60))
}

type sectionBody struct {
	measure func(c ui.Constraints) ui.Size
	layout  func(r sdl.FRect)
	draw    func(d *ui.Drawer)
}

func (b *sectionBody) Measure(c ui.Constraints) ui.Size { return b.measure(c) }

func (b *sectionBody) Layout(r sdl.FRect) { b.layout(roundRect(r)) }

func (b *sectionBody) Update(dt time.Duration) {}

func (b *sectionBody) Draw(d *ui.Drawer) { b.draw(d) }

func fade(c sdl.Color, a uint8) sdl.Color {
	c.A = a
	return c
}

func leftText(text string, color sdl.Color) *ui.Text {
	t := ui.NewText(text, internal.Fonts.SmallFont, color)
	t.Align = constants.TextAlignLeft
	return t
}

func buildSection(sec Section, opts DetailScreenOptions, maxImgW, maxImgH float32) ui.Component {
	switch sec.Type {
	case SectionTypeInfo:
		return newInfoSection(sec, opts)
	case SectionTypeDescription:
		return newDescriptionSection(sec, opts)
	case SectionTypeImage:
		maxW, maxH := imageLimits(sec, maxImgW, maxImgH)
		if sec.ImageLoad != nil {
			return newLoadingImageSection(sec, opts, maxW, maxH)
		}
		if len(sec.ImagePaths) > 0 {
			if v := loadDetailImage(sec.ImagePaths[0], maxW, maxH); v != nil {
				return newImageSection(sec, opts, v)
			}
		}
	case SectionTypeSlideshow:
		maxW, maxH := imageLimits(sec, maxImgW, maxImgH)
		var views []*imageView
		for _, p := range sec.ImagePaths {
			if v := loadDetailImage(p, maxW, maxH); v != nil {
				views = append(views, v)
			}
		}
		if len(views) > 0 {
			return newSlideshowSection(sec, opts, views)
		}
	case SectionTypeDropdown:
		return newDropdownSection(sec, opts)
	case SectionTypeTable:
		if s := newTableSection(sec, opts); s != nil {
			return s
		}
	}
	return newSectionFrame(sec.Title, opts, nil)
}

type infoSection struct {
	*sectionFrame
	rows []*infoRow
}

type infoRow struct {
	label ui.Component
	value *ui.Text
}

func newInfoSection(sec Section, opts DetailScreenOptions) *infoSection {
	s := &infoSection{}
	var rows []ui.Component
	for _, item := range sec.Metadata {
		row := &infoRow{}
		switch {
		case item.Label != "" && item.Value != "":
			label := ui.NewLabel(item.Label+":", internal.Fonts.SmallFont, opts.MetadataColor)
			label.Align = constants.TextAlignLeft
			row.label = label
		case item.Label != "":
			row.label = leftText(item.Label, opts.MetadataColor)
		}
		if item.Value != "" {
			row.value = leftText(item.Value, opts.MetadataColor)
		}
		if row.label == nil && row.value == nil {
			continue
		}
		rows = append(rows, row)
		s.rows = append(s.rows, row)
	}
	var content ui.Component
	if len(rows) > 0 {
		content = ui.Column(ui.T().SpaceS, rows...)
	}
	s.sectionFrame = newSectionFrame(sec.Title, opts, content)
	return s
}

func (r *infoRow) labelWidth(w float32) float32 {
	if r.label == nil {
		return 0
	}
	if r.value != nil && w != ui.Unbounded {
		w = max(float32(int32(w/2))-ui.T().SpaceS, 0)
	}
	return min(r.label.Measure(ui.Constraints{MaxW: w, MaxH: ui.Unbounded}).W, w)
}

func (r *infoRow) valueWidth(w, lw float32) float32 {
	if r.label == nil || w == ui.Unbounded {
		return w
	}
	return max(w-lw-ui.T().SpaceS, 0)
}

func (r *infoRow) Measure(c ui.Constraints) ui.Size {
	lw := r.labelWidth(c.MaxW)
	var size ui.Size
	if r.label != nil {
		size = r.label.Measure(ui.Constraints{MaxW: max(lw, 1), MaxH: ui.Unbounded})
	}
	if r.value != nil {
		v := r.value.Measure(ui.Constraints{MaxW: r.valueWidth(c.MaxW, lw), MaxH: ui.Unbounded})
		size.H = max(size.H, v.H)
		size.W += v.W
		if r.label != nil {
			size.W += ui.T().SpaceS
		}
	}
	return size
}

func (r *infoRow) Layout(rect sdl.FRect) {
	rect = roundRect(rect)
	lw := r.labelWidth(rect.W)
	if r.label != nil {
		lh := r.label.Measure(ui.Constraints{MaxW: max(lw, 1), MaxH: ui.Unbounded}).H
		r.label.Layout(sdl.FRect{X: rect.X, Y: rect.Y, W: lw, H: min(lh, rect.H)})
	}
	if r.value != nil {
		vw := r.valueWidth(rect.W, lw)
		r.value.Layout(sdl.FRect{X: rect.X + rect.W - vw, Y: rect.Y, W: vw, H: rect.H})
	}
}

func (r *infoRow) Update(dt time.Duration) {
	if r.label != nil {
		r.label.Update(dt)
	}
}

func (r *infoRow) Draw(d *ui.Drawer) {
	if r.label != nil {
		r.label.Draw(d)
	}
	if r.value != nil {
		r.value.Draw(d)
	}
}

type descriptionSection struct {
	*sectionFrame
	text *ui.Text
}

func newDescriptionSection(sec Section, opts DetailScreenOptions) *descriptionSection {
	s := &descriptionSection{}
	var content ui.Component
	if sec.Description != "" {
		s.text = leftText(sec.Description, opts.DescriptionColor)
		m := ui.T().SpaceM
		content = ui.Inset(ui.Insets{Left: m, Right: m}, s.text)
	}
	s.sectionFrame = newSectionFrame(sec.Title, opts, content)
	return s
}

func imageLimits(sec Section, maxImgW, maxImgH float32) (int32, int32) {
	w, h := sec.MaxWidth, sec.MaxHeight
	if w <= 0 {
		w = int32(maxImgW)
	}
	if h <= 0 {
		h = int32(maxImgH)
	}
	return w, h
}

func shrinkToFit(w, h, maxW, maxH int32) (int32, int32) {
	if maxW > 0 && w > maxW {
		h = int32(float32(h) * (float32(maxW) / float32(w)))
		w = maxW
	}
	if maxH > 0 && h > maxH {
		w = int32(float32(w) * (float32(maxH) / float32(h)))
		h = maxH
	}
	return max(w, 1), max(h, 1)
}

func loadDetailImage(path string, maxW, maxH int32) *imageView {
	win := internal.GetWindow()
	if win == nil || win.Renderer == nil || path == "" {
		return nil
	}
	surface, err := img.Load(path)
	if err != nil || surface == nil {
		return nil
	}
	defer surface.Free()
	w, h := shrinkToFit(surface.W, surface.H, maxW, maxH)
	source := surface
	if w < surface.W || h < surface.H {
		scaled, err := sdl.CreateRGBSurfaceWithFormat(0, w, h, 32, uint32(sdl.PIXELFORMAT_RGBA32))
		if err == nil {
			_ = surface.SetBlendMode(sdl.BLENDMODE_NONE)
			if err := surface.BlitScaled(nil, scaled, &sdl.Rect{W: w, H: h}); err == nil {
				source = scaled
				defer scaled.Free()
			} else {
				scaled.Free()
			}
		}
	}
	tex, err := win.Renderer.CreateTextureFromSurface(source)
	if err != nil {
		return nil
	}
	return &imageView{tex: tex, w: w, h: h, maxW: float32(maxW), maxH: float32(maxH)}
}

type alignedImage struct {
	view  *imageView
	align constants.TextAlign
	rect  sdl.FRect
}

func (a *alignedImage) Measure(c ui.Constraints) ui.Size {
	return a.view.Measure(ui.Constraints{MaxW: c.MaxW, MaxH: ui.Unbounded})
}

func (a *alignedImage) Layout(r sdl.FRect) {
	r = roundRect(r)
	sz := a.view.Measure(ui.Constraints{MaxW: r.W, MaxH: ui.Unbounded})
	x := r.X + round32((r.W-sz.W)/2)
	switch a.align {
	case constants.TextAlignLeft:
		x = r.X
	case constants.TextAlignRight:
		x = r.X + r.W - sz.W
	}
	a.rect = sdl.FRect{X: x, Y: r.Y, W: sz.W, H: sz.H}
	a.view.Layout(a.rect)
}

func (a *alignedImage) Update(dt time.Duration) {}

func (a *alignedImage) Draw(d *ui.Drawer) { a.view.Draw(d) }

type imageSection struct {
	*sectionFrame
	view *imageView
}

func newImageSection(sec Section, opts DetailScreenOptions, view *imageView) *imageSection {
	s := &imageSection{view: view}
	s.sectionFrame = newSectionFrame(sec.Title, opts, &alignedImage{view: view, align: constants.TextAlign(sec.Alignment)})
	return s
}

func (s *imageSection) Close() {
	s.view.Close()
}

type slideshowSection struct {
	*sectionFrame
	index int
	views []*imageView
	slot  *alignedImage
	dots  sdl.FRect
}

func newSlideshowSection(sec Section, opts DetailScreenOptions, views []*imageView) *slideshowSection {
	s := &slideshowSection{views: views, slot: &alignedImage{view: views[0], align: constants.TextAlignCenter}}
	var content ui.Component = s.slot
	if len(views) > 1 {
		content = ui.Column(ui.T().SpaceS, s.slot, &sectionBody{
			measure: s.measureDots,
			layout:  func(r sdl.FRect) { s.dots = r },
			draw:    s.drawDots,
		})
	}
	s.sectionFrame = newSectionFrame(sec.Title, opts, content)
	return s
}

func (s *slideshowSection) step(delta int) bool {
	n := len(s.views)
	if n == 0 {
		return false
	}
	s.index = ((s.index+delta)%n + n) % n
	s.slot.view = s.views[s.index]
	return true
}

func (s *slideshowSection) Bounds() sdl.FRect { return s.slot.rect }

func (s *slideshowSection) Close() {
	for _, v := range s.views {
		v.Close()
	}
}

func (s *slideshowSection) measureDots(c ui.Constraints) ui.Size {
	size := ui.T().SpaceS
	n := float32(len(s.views))
	return ui.Size{W: n*size + (n-1)*size, H: size}
}

func (s *slideshowSection) drawDots(d *ui.Drawer) {
	size := ui.T().SpaceS
	text := internal.GetTheme().TextColor
	total := s.measureDots(ui.Constraints{}).W
	x := s.dots.X + round32((s.dots.W-total)/2)
	for i := range s.views {
		c := fade(text, 150)
		if i == s.index {
			c = fade(text, 255)
		}
		internal.FillRounded(d, sdl.FRect{X: x, Y: s.dots.Y, W: size, H: size}, round32(size/2), c)
		x += 2 * size
	}
}

type dropdownSection struct {
	*sectionFrame
	id          string
	options     []DropdownOption
	selected    int
	highlighted int
	expanded    bool
	onChange    func(DropdownOption)
	back        sdl.Color
	labels      []*ui.Label
	current     *ui.Label
	rect        sdl.FRect
}

func newDropdownSection(sec Section, opts DetailScreenOptions) *dropdownSection {
	s := &dropdownSection{id: sec.DropdownID, options: sec.DropdownOptions, onChange: sec.OnChange, back: fade(opts.BackgroundColor, 255)}
	if s.active() {
		if sec.DefaultIndex >= 0 && sec.DefaultIndex < len(s.options) {
			s.selected = sec.DefaultIndex
		}
		s.highlighted = s.selected
		font := internal.Fonts.SmallFont
		s.current = ui.NewLabel("", font, sdl.Color{})
		for _, o := range s.options {
			s.labels = append(s.labels, ui.NewLabel(o.Label, font, sdl.Color{}))
		}
	}
	var content ui.Component
	if s.active() {
		content = &sectionBody{measure: s.measureBox, layout: s.layoutBox, draw: s.drawBox}
	}
	s.sectionFrame = newSectionFrame(sec.Title, opts, content)
	return s
}

func (d *dropdownSection) active() bool {
	return d.id != "" && len(d.options) > 0
}

func (d *dropdownSection) open() {
	if !d.active() {
		return
	}
	d.expanded = true
	d.highlighted = d.selected
}

func (d *dropdownSection) Bounds() sdl.FRect { return d.rect }

func (d *dropdownSection) selection() (DropdownSelection, bool) {
	if !d.active() {
		return DropdownSelection{}, false
	}
	return DropdownSelection{ID: d.id, Option: d.options[d.selected], Index: d.selected}, true
}

func (d *dropdownSection) HandleInput(ev ui.Event) bool {
	if !d.expanded || !ev.Pressed {
		return false
	}
	switch ev.Button {
	case constants.VirtualButtonUp:
		if !ev.Repeat && d.highlighted > 0 {
			d.highlighted--
		}
		return true
	case constants.VirtualButtonDown:
		if !ev.Repeat && d.highlighted < len(d.options)-1 {
			d.highlighted++
		}
		return true
	}
	if ev.Repeat {
		return false
	}
	switch ev.Button {
	case constants.VirtualButtonA:
		d.selected = d.highlighted
		d.expanded = false
		if d.onChange != nil {
			d.onChange(d.options[d.selected])
		}
		return true
	case constants.VirtualButtonB:
		d.highlighted = d.selected
		d.expanded = false
		return true
	}
	return false
}

func (d *dropdownSection) rows() int {
	if d.expanded {
		return len(d.options)
	}
	return 1
}

func (d *dropdownSection) measureBox(c ui.Constraints) ui.Size {
	w := c.MaxW
	if w == ui.Unbounded {
		w = 0
	}
	return ui.Size{W: w, H: float32(d.rows()) * ui.T().RowHeight}
}

func (d *dropdownSection) markX() (float32, float32) {
	t := ui.T()
	return d.rect.X + t.TextPaddingX, d.rect.X + t.TextPaddingX + 2*t.SpaceS
}

func (d *dropdownSection) layoutBox(r sdl.FRect) {
	t := ui.T()
	d.rect = sdl.FRect{X: r.X, Y: r.Y, W: r.W, H: float32(d.rows()) * t.RowHeight}
	arrow := t.SpaceM + t.SpaceS
	d.current.Text = d.options[d.selected].Label
	d.current.Layout(sdl.FRect{X: r.X + t.TextPaddingX, Y: r.Y, W: max(r.W-2*t.TextPaddingX-arrow, 0), H: t.RowHeight})
	_, textX := d.markX()
	for i, l := range d.labels {
		l.Layout(sdl.FRect{X: textX, Y: r.Y + float32(i)*t.RowHeight, W: max(r.X+r.W-t.TextPaddingX-textX, 0), H: t.RowHeight})
	}
}

func (d *dropdownSection) drawBox(dr *ui.Drawer) {
	t := ui.T()
	theme := internal.GetTheme()
	if !d.expanded {
		internal.FillRounded(dr, d.rect, t.PillRadius, fade(theme.TextColor, 40))
		d.current.Color = theme.TextColor
		d.current.Draw(dr)
		d.drawArrow(dr, theme.TextColor)
		return
	}
	internal.FillRounded(dr, d.rect, t.PillRadius, fade(theme.AccentColor, 255))
	inner := sdl.FRect{X: d.rect.X + 1, Y: d.rect.Y + 1, W: max(d.rect.W-2, 0), H: max(d.rect.H-2, 0)}
	internal.FillRounded(dr, inner, max(t.PillRadius-1, 0), d.back)
	internal.FillRounded(dr, inner, max(t.PillRadius-1, 0), fade(theme.AccentColor, 60))
	dotX, _ := d.markX()
	dot := t.SpaceS
	for i, l := range d.labels {
		y := d.rect.Y + float32(i)*t.RowHeight
		l.Color = theme.TextColor
		if i == d.highlighted {
			internal.FillRounded(dr, sdl.FRect{X: d.rect.X, Y: y, W: d.rect.W, H: t.RowHeight}, t.PillRadius, theme.HighlightColor)
			l.Color = theme.HighlightedTextColor
		}
		if i == d.selected {
			internal.FillRounded(dr, sdl.FRect{X: dotX, Y: y + round32((t.RowHeight-dot)/2), W: dot, H: dot}, round32(dot/2), theme.AccentColor)
		}
		l.Draw(dr)
	}
}

func (d *dropdownSection) drawArrow(dr *ui.Drawer, c sdl.Color) {
	t := ui.T()
	w := t.SpaceM
	h := round32(w / 2)
	x := d.rect.X + d.rect.W - t.TextPaddingX - w
	y := d.rect.Y + round32((t.RowHeight-h)/2)
	for i := float32(0); i < h; i++ {
		dr.FillRect(sdl.FRect{X: x + i, Y: y + i, W: w - 2*i, H: 1}, c)
	}
}

type tableSection struct {
	*sectionFrame
	grid       int
	natural    []int32
	headers    []*ui.Text
	cells      [][]*ui.Text
	colX       []float32
	rect       sdl.FRect
	headerRect sdl.FRect
	rowRects   []sdl.FRect
}

func newTableSection(sec Section, opts DetailScreenOptions) *tableSection {
	numCols := len(sec.TableHeaders)
	for _, row := range sec.TableRows {
		numCols = max(numCols, len(row.Cells))
	}
	if len(sec.TableRows) == 0 || numCols == 0 {
		return nil
	}
	pad := int32(2 * ui.T().SpaceM)
	s := &tableSection{grid: sec.TableGrid, natural: make([]int32, numCols)}
	grow := func(col int, txt *ui.Text) {
		w := int32(txt.Measure(ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded}).W)
		s.natural[col] = max(s.natural[col], w+pad)
	}
	for i, h := range sec.TableHeaders {
		txt := leftText(h, opts.TitleColor)
		s.headers = append(s.headers, txt)
		grow(i, txt)
	}
	for _, row := range sec.TableRows {
		var cells []*ui.Text
		for i, cell := range row.Cells {
			txt := leftText(cell, opts.DescriptionColor)
			cells = append(cells, txt)
			grow(i, txt)
		}
		s.cells = append(s.cells, cells)
	}
	s.sectionFrame = newSectionFrame(sec.Title, opts, &sectionBody{measure: s.measureBody, layout: s.layoutBody, draw: s.drawBody})
	return s
}

func (s *tableSection) columns(w float32) []int32 {
	if w == ui.Unbounded {
		return s.natural
	}
	t := ui.T()
	return internal.FitColumns(s.natural, int32(w), int32(2*t.SpaceM+t.SpaceS))
}

func (s *tableSection) lineHeight(texts []*ui.Text, cols []int32) float32 {
	t := ui.T()
	h := float32(internal.Fonts.SmallFont.Height())
	for i, txt := range texts {
		w := max(float32(cols[i])-2*t.SpaceM, 1)
		h = max(h, txt.Measure(ui.Constraints{MaxW: w, MaxH: ui.Unbounded}).H)
	}
	return h + 2*t.SpaceM
}

func (s *tableSection) heights(cols []int32) (float32, []float32) {
	var header float32
	if len(s.headers) > 0 {
		header = s.lineHeight(s.headers, cols)
	}
	rows := make([]float32, len(s.cells))
	for i, cells := range s.cells {
		rows[i] = s.lineHeight(cells, cols)
	}
	return header, rows
}

func (s *tableSection) measureBody(c ui.Constraints) ui.Size {
	cols := s.columns(c.MaxW)
	header, rows := s.heights(cols)
	var w int32
	for _, cw := range cols {
		w += cw
	}
	h := header
	for _, rh := range rows {
		h += rh
	}
	return ui.Size{W: float32(w), H: h}
}

func (s *tableSection) layoutBody(r sdl.FRect) {
	t := ui.T()
	cols := s.columns(r.W)
	header, rows := s.heights(cols)
	s.rect = r
	s.colX = make([]float32, len(cols))
	x := r.X
	for i, cw := range cols {
		s.colX[i] = x
		x += float32(cw)
	}
	place := func(texts []*ui.Text, y, h float32) {
		for i, txt := range texts {
			txt.Layout(sdl.FRect{X: s.colX[i] + t.SpaceM, Y: y + t.SpaceM, W: max(float32(cols[i])-2*t.SpaceM, 1), H: max(h-2*t.SpaceM, 0)})
		}
	}
	y := r.Y
	s.headerRect = sdl.FRect{X: r.X, Y: y, W: r.W, H: header}
	place(s.headers, y, header)
	y += header
	s.rowRects = make([]sdl.FRect, len(rows))
	for i, rh := range rows {
		s.rowRects[i] = sdl.FRect{X: r.X, Y: y, W: r.W, H: rh}
		place(s.cells[i], y, rh)
		y += rh
	}
	s.rect.H = y - r.Y
}

func (s *tableSection) drawBody(d *ui.Drawer) {
	theme := internal.GetTheme()
	line := fade(theme.TextColor, 60)
	if len(s.headers) > 0 {
		d.FillRect(s.headerRect, fade(theme.TextColor, 40))
		if s.grid != TableGridNone {
			d.FillRect(sdl.FRect{X: s.rect.X, Y: s.headerRect.Y + s.headerRect.H - 1, W: s.rect.W, H: 1}, line)
		}
	}
	for i, rr := range s.rowRects {
		if s.grid == TableGridAlternatingRows && i%2 == 1 {
			d.FillRect(rr, fade(theme.TextColor, 20))
		}
		if s.grid == TableGridRowDividers || s.grid == TableGridFull {
			d.FillRect(sdl.FRect{X: rr.X, Y: rr.Y + rr.H - 1, W: rr.W, H: 1}, line)
		}
	}
	if s.grid == TableGridFull {
		for _, x := range s.colX[1:] {
			d.FillRect(sdl.FRect{X: x, Y: s.rect.Y, W: 1, H: s.rect.H}, line)
		}
	}
	for _, txt := range s.headers {
		txt.Draw(d)
	}
	for _, cells := range s.cells {
		for _, txt := range cells {
			txt.Draw(d)
		}
	}
}
