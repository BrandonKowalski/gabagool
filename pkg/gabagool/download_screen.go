package gabagool

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	downloadVisibleRows = 3
	downloadMiB         = 1048576.0
)

type DownloadScreen struct {
	Footer *ui.Footer

	dm        *downloadManager
	auto      bool
	cancelled bool
	showSpeed bool
	gate      pressGate
	now       func() time.Time
	rows      map[*downloadJob]*downloadRow
	heading   *ui.Label
	average   *ui.Label
	queued    *ui.Label
}

func NewDownloadScreen(downloads []Download, headers map[string]string, opts DownloadManagerOptions) *DownloadScreen {
	dm := newDownloadManager(downloads, headers)
	if opts.MaxConcurrent > 0 {
		dm.maxConcurrent = opts.MaxConcurrent
	}
	dm.insecureSkipVerify = opts.SkipSSLVerification
	dm.labels = resolveDownloadLabels(opts)
	font := internal.Fonts.SmallFont
	text := internal.GetTheme().TextColor
	hint := text
	hint.A = 150
	return &DownloadScreen{
		Footer:  &ui.Footer{Transparent: true, CenterSingle: true},
		dm:      dm,
		auto:    opts.AutoContinueOnComplete,
		now:     time.Now,
		rows:    map[*downloadJob]*downloadRow{},
		heading: &ui.Label{Font: font, Color: text, Align: constants.TextAlignCenter},
		average: &ui.Label{Font: font, Color: text, Align: constants.TextAlignCenter},
		queued:  &ui.Label{Font: font, Color: hint, Align: constants.TextAlignCenter},
	}
}

func (s *DownloadScreen) Tick(dt time.Duration) Outcome {
	dm := s.dm
	dm.updateJobStatus()
	if len(dm.activeJobs) < dm.maxConcurrent && len(dm.downloadQueue) > 0 {
		dm.startNextDownloads()
	}
	if len(dm.activeJobs) == 0 && len(dm.downloadQueue) == 0 && !dm.isAllComplete {
		dm.isAllComplete = true
		if s.auto && len(dm.failedDownloads) == 0 {
			return Outcome{Done: true}
		}
	}
	return Outcome{}
}

func (s *DownloadScreen) HandleInput(ev ui.Event) Outcome {
	if !s.gate.accept(ev, s.now) {
		return Outcome{}
	}
	switch {
	case s.dm.isAllComplete:
		return Outcome{Done: true}
	case ev.Button == constants.VirtualButtonY:
		s.dm.cancelAllDownloads()
		s.cancelled = true
	case ev.Button == constants.VirtualButtonX:
		s.showSpeed = !s.showSpeed
	}
	return Outcome{}
}

func (s *DownloadScreen) Root() ui.Component {
	t := ui.T()
	s.Footer.Items = s.footerItems()
	var body ui.Component
	if len(s.dm.activeJobs) == 0 && s.dm.isAllComplete {
		text, color := downloadHeading(s.dm.labels, len(s.dm.downloads), s.dm.errors)
		s.heading.Text, s.heading.Color = text, color
		body = centered(ui.Unbounded, s.heading)
	} else {
		body = centered(s.barWidth(), ui.Column(t.SpaceL, s.progressParts()...))
	}
	m := t.ScreenMargin
	return ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, ui.Column(t.FooterGap, ui.Grow(body), s.Footer))
}

func (s *DownloadScreen) barWidth() float32 {
	w := ui.T().BarMaxWidth
	if window := internal.GetWindow(); window != nil {
		w = min(w, float32(math.Floor(float64(window.GetWidth())*3/4)))
	}
	return w
}

func (s *DownloadScreen) progressParts() []ui.Component {
	dm := s.dm
	var parts []ui.Component
	multiple := len(dm.activeJobs) > 1
	if s.showSpeed && multiple {
		s.average.Text = fmt.Sprintf("%s: %.2f MB/s", dm.labels.averageSpeed, dm.getAverageSpeed()/downloadMiB)
		parts = append(parts, s.average)
	}
	visible := dm.activeJobs[:min(len(dm.activeJobs), downloadVisibleRows)]
	kept := make(map[*downloadJob]*downloadRow, len(visible))
	for _, job := range visible {
		row := s.rows[job]
		if row == nil {
			row = newDownloadRow(job)
		}
		row.sync(s.showSpeed && !multiple)
		kept[job] = row
		parts = append(parts, row)
	}
	s.rows = kept
	if text := s.queuedText(); text != "" {
		s.queued.Text = text
		parts = append(parts, s.queued)
	}
	return parts
}

func (s *DownloadScreen) queuedText() string {
	n := len(s.dm.downloadQueue) + max(0, len(s.dm.activeJobs)-downloadVisibleRows)
	if n <= 0 {
		return ""
	}
	plural := "s"
	if n == 1 {
		plural = ""
	}
	return fmt.Sprintf("%d Additional Download%s Queued", n, plural)
}

func (s *DownloadScreen) footerItems() []FooterHelpItem {
	labels := s.dm.labels
	if s.dm.isAllComplete {
		return []FooterHelpItem{{ButtonName: "A", HelpText: labels.close}}
	}
	var items []FooterHelpItem
	if !s.dm.cancelling {
		help := labels.cancelDownload
		if len(s.dm.downloads) > 1 {
			help = labels.cancelAllDownloads
		}
		items = append(items, FooterHelpItem{ButtonName: "Y", HelpText: help})
	}
	speed := labels.showSpeed
	if s.showSpeed {
		speed = labels.hideSpeed
	}
	return append(items, FooterHelpItem{ButtonName: "X", HelpText: speed})
}

func (s *DownloadScreen) finish(err error) (*DownloadResult, error) {
	if err != nil {
		s.dm.cancelAllDownloads()
		s.cancelled = true
	}
	if err != nil && !errors.Is(err, ErrQuit) {
		s.dm.wait()
		return nil, err
	}
	return s.Result()
}

func (s *DownloadScreen) Result() (*DownloadResult, error) {
	s.dm.wait()
	s.dm.updateJobStatus()
	if s.cancelled {
		return nil, ErrCancelled
	}
	return s.dm.result(), nil
}

func (s *DownloadScreen) Close() {
	s.dm.cancelAllDownloads()
	s.dm.wait()
}

func downloadHeading(labels downloadLabels, total int, errs []error) (string, sdl.Color) {
	failed, cancelled := 0, 0
	for _, err := range errs {
		if errors.Is(err, ErrDownloadCancelled) {
			cancelled++
		} else {
			failed++
		}
	}
	pick := func(single, all string, n int) string {
		if total > 1 && n == total {
			return all
		}
		return single
	}
	switch {
	case failed > 0:
		return pick(labels.downloadFailed, labels.allDownloadsFailed, failed), errorColor
	case cancelled > 0:
		return pick(labels.downloadCanceled, labels.allDownloadsCanceled, cancelled), errorColor
	}
	return pick(labels.downloadCompleted, labels.allDownloadsCompleted, total), internal.GetTheme().AccentColor
}

func downloadPercentText(v jobView) string {
	percent := math.Min(math.Max(v.progress, 0), 1) * 100
	if math.IsNaN(percent) {
		percent = 0
	}
	if v.totalSize > 0 {
		return fmt.Sprintf("%.0f%% (%.1fMB/%.1fMB)", percent, float64(v.downloadedSize)/downloadMiB, float64(v.totalSize)/downloadMiB)
	}
	return fmt.Sprintf("%.0f%%", percent)
}

type downloadRow struct {
	job     *downloadJob
	view    jobView
	speed   bool
	name    *ui.Label
	bar     *ui.ProgressBar
	percent *ui.Label
	rate    *ui.Label
	rects   [3]sdl.FRect
}

func newDownloadRow(job *downloadJob) *downloadRow {
	font := internal.Fonts.SmallFont
	text := internal.GetTheme().TextColor
	name := job.download.DisplayName
	if name == "" {
		name = filepath.Base(job.download.Location)
	}
	r := &downloadRow{
		job:     job,
		name:    &ui.Label{Text: name, Font: font, Color: text, Align: constants.TextAlignCenter},
		percent: &ui.Label{Font: font, Color: text, Align: constants.TextAlignCenter},
		rate:    &ui.Label{Font: font, Color: text, Align: constants.TextAlignCenter},
	}
	r.bar = &ui.ProgressBar{Value: func() float64 { return r.view.progress }}
	return r
}

func (r *downloadRow) sync(speed bool) {
	r.view = r.job.view()
	r.speed = speed
	r.percent.Text = downloadPercentText(r.view)
	r.rate.Text = fmt.Sprintf("%.2f MB/s", r.view.currentSpeed/downloadMiB)
}

func (r *downloadRow) heights() (float32, float32, float32) {
	t := ui.T()
	nameH := r.name.Measure(ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded}).H
	var rateH float32
	if r.speed {
		rateH = r.rate.Measure(ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded}).H
	}
	return nameH, t.RowHeight, rateH
}

func (r *downloadRow) Measure(c ui.Constraints) ui.Size {
	gap := ui.T().SpaceXS
	nameH, barH, rateH := r.heights()
	h := nameH + gap + barH
	if r.speed {
		h += gap + rateH
	}
	w := c.MaxW
	if w == ui.Unbounded {
		w = 0
	}
	return ui.Size{W: w, H: h}
}

func (r *downloadRow) Layout(rect sdl.FRect) {
	rect = roundRect(rect)
	gap := ui.T().SpaceXS
	nameH, barH, rateH := r.heights()
	r.rects[0] = roundRect(sdl.FRect{X: rect.X, Y: rect.Y, W: rect.W, H: nameH})
	r.rects[1] = roundRect(sdl.FRect{X: rect.X, Y: rect.Y + nameH + gap, W: rect.W, H: barH})
	r.rects[2] = roundRect(sdl.FRect{X: rect.X, Y: rect.Y + nameH + gap + barH + gap, W: rect.W, H: rateH})
	r.name.Layout(r.rects[0])
	r.bar.Layout(r.rects[1])
	r.percent.Layout(r.rects[1])
	r.rate.Layout(r.rects[2])
}

func (r *downloadRow) Update(dt time.Duration) {
	r.name.Update(dt)
	r.percent.Update(dt)
	r.rate.Update(dt)
}

func (r *downloadRow) Draw(d *ui.Drawer) {
	r.name.Draw(d)
	r.bar.Draw(d)
	r.percent.Draw(d)
	if r.speed {
		r.rate.Draw(d)
	}
}

func (r *downloadRow) nameRect() sdl.FRect { return r.rects[0] }

func (r *downloadRow) barRect() sdl.FRect { return r.rects[1] }
