package gabagool

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type downloadHarness struct {
	s   *DownloadScreen
	now time.Time
}

func newDownloadHarness(t *testing.T, downloads []Download, opts DownloadManagerOptions) *downloadHarness {
	t.Helper()
	useTestUI(t)
	h := &downloadHarness{s: NewDownloadScreen(downloads, nil, opts), now: time.Unix(1000, 0)}
	h.s.now = func() time.Time { return h.now }
	t.Cleanup(h.s.Close)
	return h
}

func (h *downloadHarness) frame() Outcome {
	o := h.s.Tick(testFrame)
	root := h.s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	root.Update(testFrame)
	return o
}

func (h *downloadHarness) press(b constants.VirtualButton) Outcome {
	h.now = h.now.Add(time.Second)
	return h.s.HandleInput(press(b))
}

func (h *downloadHarness) tickUntil(t *testing.T, cond func(o Outcome) bool) Outcome {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		o := h.frame()
		if cond(o) {
			return o
		}
		if time.Now().After(deadline) {
			t.Fatal("condition never met")
		}
		time.Sleep(time.Millisecond)
	}
}

func (h *downloadHarness) footerButtons() []string {
	h.s.Root()
	var names []string
	for _, item := range h.s.Footer.Items {
		names = append(names, item.ButtonName)
	}
	return names
}

func downloadFetchDone(name string) Download {
	return Download{DisplayName: name, Fetch: func(ctx context.Context, report func(done, total int64)) error {
		report(10, 10)
		return nil
	}}
}

func downloadNoFiles(t *testing.T, path string) {
	t.Helper()
	for _, p := range []string{path, path + ".part"} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s exists (err %v)", p, err)
		}
	}
}

func TestDownloadScreenAutoContinue(t *testing.T) {
	h := newDownloadHarness(t, []Download{downloadFetchDone("One"), downloadFetchDone("Two")}, DownloadManagerOptions{AutoContinueOnComplete: true})
	h.tickUntil(t, func(o Outcome) bool { return o.Done })
	res, err := h.s.finish(nil)
	if err != nil || res == nil || len(res.Completed) != 2 || len(res.Failed) != 0 {
		t.Fatalf("result %+v err %v", res, err)
	}
}

func TestDownloadScreenAnyButtonClosesWhenComplete(t *testing.T) {
	h := newDownloadHarness(t, []Download{downloadFetchDone("One")}, DownloadManagerOptions{})
	h.tickUntil(t, func(o Outcome) bool {
		if o.Done || o.Err != nil {
			t.Fatalf("ended without auto-continue %+v", o)
		}
		return h.s.dm.isAllComplete
	})
	if got := h.footerButtons(); len(got) != 1 || got[0] != "A" {
		t.Fatalf("footer %v", got)
	}
	if o := h.frame(); o.Done {
		t.Fatal("ended without a press")
	}
	if o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonB, Pressed: true, Repeat: true}); o.Done {
		t.Fatal("a repeat ended the screen")
	}
	if o := h.press(constants.VirtualButtonB); !o.Done {
		t.Fatalf("B did not end %+v", o)
	}
	res, err := h.s.finish(nil)
	if err != nil || len(res.Completed) != 1 || res.Completed[0].DisplayName != "One" {
		t.Fatalf("result %+v err %v", res, err)
	}
}

func TestDownloadScreenSpeedToggle(t *testing.T) {
	release := make(chan struct{})
	h := newDownloadHarness(t, []Download{{DisplayName: "Slow", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		<-release
		return nil
	}}}, DownloadManagerOptions{ShowSpeedText: "Faster", HideSpeedText: "Slower"})
	defer close(release)
	h.frame()
	help := func() string {
		h.s.Root()
		for _, item := range h.s.Footer.Items {
			if item.ButtonName == "X" {
				return item.HelpText
			}
		}
		return ""
	}
	if got := help(); got != "Faster" {
		t.Fatalf("X help %q", got)
	}
	h.press(constants.VirtualButtonX)
	h.frame()
	if got := help(); got != "Slower" || !h.s.showSpeed {
		t.Fatalf("X help %q show %v", got, h.s.showSpeed)
	}
}

func TestDownloadScreenCancelReturnsCancelled(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var returned atomic.Bool
	h := newDownloadHarness(t, []Download{{DisplayName: "Slow", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		close(started)
		<-ctx.Done()
		<-release
		returned.Store(true)
		return ctx.Err()
	}}}, DownloadManagerOptions{})
	h.frame()
	<-started
	if got := h.footerButtons(); len(got) != 2 || got[0] != "Y" || got[1] != "X" {
		t.Fatalf("footer before cancel %v", got)
	}
	if o := h.press(constants.VirtualButtonY); o.Done || o.Err != nil {
		t.Fatalf("Y ended %+v", o)
	}
	for range 5 {
		h.frame()
	}
	if len(h.s.dm.activeJobs) != 1 || h.s.dm.isAllComplete {
		t.Fatalf("row left before Fetch returned: active %d complete %v", len(h.s.dm.activeJobs), h.s.dm.isAllComplete)
	}
	if got := h.footerButtons(); len(got) != 1 || got[0] != "X" {
		t.Fatalf("footer while cancelling %v", got)
	}
	if o := h.press(constants.VirtualButtonY); o.Done || o.Err != nil {
		t.Fatalf("second Y ended %+v", o)
	}
	close(release)
	h.tickUntil(t, func(Outcome) bool { return h.s.dm.isAllComplete })
	if !returned.Load() {
		t.Fatal("complete before Fetch returned")
	}
	res, err := h.s.finish(nil)
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("result %+v err %v", res, err)
	}
}

func TestDownloadScreenQuitWaitsForWorkers(t *testing.T) {
	started := make(chan struct{})
	var returned atomic.Bool
	h := newDownloadHarness(t, []Download{{DisplayName: "Slow", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		close(started)
		<-ctx.Done()
		time.Sleep(50 * time.Millisecond)
		returned.Store(true)
		return ctx.Err()
	}}}, DownloadManagerOptions{})
	h.frame()
	<-started
	res, err := h.s.finish(ErrQuit)
	if !returned.Load() {
		t.Fatal("finish returned before Fetch")
	}
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("result %+v err %v", res, err)
	}
}

func TestHTTPCancelAbortsBlockedRequest(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(entered) })
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "sub", "file.bin")
	h := newDownloadHarness(t, []Download{{URL: srv.URL, Location: path}}, DownloadManagerOptions{})
	t.Cleanup(func() { close(release) })
	job := h.s.dm.downloadQueue[0]
	h.frame()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("request never reached the server")
	}
	h.press(constants.VirtualButtonY)
	done := make(chan struct{})
	go func() {
		h.s.dm.wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("wait blocked on the request")
	}
	if _, _, err := job.outcome(); !errors.Is(err, ErrDownloadCancelled) {
		t.Fatalf("error %v", err)
	}
	downloadNoFiles(t, path)
}

func TestHTTPDownloadRenamesOnSuccess(t *testing.T) {
	body := make([]byte, 64*1024)
	if _, err := rand.Read(body); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "file.bin")
	h := newDownloadHarness(t, []Download{{URL: srv.URL, Location: path}}, DownloadManagerOptions{})
	h.tickUntil(t, func(Outcome) bool { return h.s.dm.isAllComplete })
	res, err := h.s.finish(nil)
	if err != nil || len(res.Completed) != 1 || len(res.Failed) != 0 {
		t.Fatalf("result %+v err %v", res, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("file mismatch: %d bytes, err %v", len(got), err)
	}
	if _, err := os.Stat(path + ".part"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("part file left: %v", err)
	}
	if c := newDownloadClient(newDownloadJob(Download{}).timeout, false); c.Timeout != 120*time.Minute {
		t.Fatalf("timeout %v", c.Timeout)
	}
}

func TestHTTPBadStatusFailsAndCleansUp(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "file.bin")
	h := newDownloadHarness(t, []Download{{URL: srv.URL, Location: path}}, DownloadManagerOptions{})
	h.tickUntil(t, func(Outcome) bool { return h.s.dm.isAllComplete })
	res, err := h.s.finish(nil)
	if err != nil || len(res.Failed) != 1 || res.Failed[0].Error.Error() != "bad status: 404 Not Found" {
		t.Fatalf("result %+v err %v", res, err)
	}
	downloadNoFiles(t, path)
}

func TestDownloadQueuedCount(t *testing.T) {
	tests := []struct {
		name string
		max  int
		want string
	}{
		{"one slot", 1, "4 Additional Downloads Queued"},
		{"five slots", 5, "2 Additional Downloads Queued"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var downloads []Download
			for range 5 {
				downloads = append(downloads, Download{DisplayName: "Row", Fetch: func(ctx context.Context, report func(done, total int64)) error {
					<-ctx.Done()
					return ctx.Err()
				}})
			}
			h := newDownloadHarness(t, downloads, DownloadManagerOptions{MaxConcurrent: tc.max})
			h.frame()
			if got := h.s.queuedText(); got != tc.want {
				t.Fatalf("queued %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDownloadRowsLayOutOnWholePixels(t *testing.T) {
	release := make(chan struct{})
	h := newDownloadHarness(t, []Download{
		{DisplayName: strings.Repeat("Ünïcödé ", 40), Fetch: func(ctx context.Context, report func(done, total int64)) error {
			report(3, 7)
			<-release
			return nil
		}},
		{Location: "/tmp/x/game.zip", Fetch: func(ctx context.Context, report func(done, total int64)) error {
			<-release
			return nil
		}},
	}, DownloadManagerOptions{})
	defer close(release)
	h.press(constants.VirtualButtonX)
	h.frame()
	h.frame()
	if len(h.s.rows) != 2 {
		t.Fatalf("rows %d", len(h.s.rows))
	}
	for job, row := range h.s.rows {
		for _, r := range []sdl.FRect{row.nameRect(), row.barRect()} {
			if !isWhole(r) || r.W <= 0 {
				t.Fatalf("row %q rect %+v", job.download.DisplayName, r)
			}
		}
		if row.barRect().W > ui.T().BarMaxWidth {
			t.Fatalf("bar %+v wider than the cap", row.barRect())
		}
	}
}

func TestDownloadPercentText(t *testing.T) {
	if got := downloadPercentText(jobView{progress: 0.5}); got != "50%" {
		t.Fatalf("unknown total %q", got)
	}
	if got := downloadPercentText(jobView{progress: 0.5, downloadedSize: 1048576, totalSize: 2097152}); got != "50% (1.0MB/2.0MB)" {
		t.Fatalf("known total %q", got)
	}
}

func TestDownloadHeading(t *testing.T) {
	useTestUI(t)
	labels := resolveDownloadLabels(DownloadManagerOptions{})
	other := errors.New("boom")
	accent := internal.GetTheme().AccentColor
	tests := []struct {
		name      string
		total     int
		errs      []error
		wantText  string
		wantColor sdl.Color
	}{
		{"completed single", 1, nil, "Download Completed!", accent},
		{"completed all", 2, nil, "All Downloads Completed!", accent},
		{"cancelled single", 1, []error{ErrDownloadCancelled}, "Download Canceled!", errorColor},
		{"cancelled all", 2, []error{ErrDownloadCancelled, ErrDownloadCancelled}, "All Downloads Canceled!", errorColor},
		{"cancelled one of two", 2, []error{ErrDownloadCancelled}, "Download Canceled!", errorColor},
		{"failed and cancelled", 2, []error{ErrDownloadCancelled, other}, "Download Failed!", errorColor},
		{"failed single", 1, []error{other}, "Download Failed!", errorColor},
		{"failed one of two", 2, []error{other}, "Download Failed!", errorColor},
		{"failed all", 3, []error{other, other, other}, "All Downloads Failed!", errorColor},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			text, color := downloadHeading(labels, tc.total, tc.errs)
			if text != tc.wantText || color != tc.wantColor {
				t.Fatalf("got %q %+v", text, color)
			}
		})
	}
}

func TestDownloadManagerEmptyNeedsNoWindow(t *testing.T) {
	res, err := DownloadManager(nil, nil, DownloadManagerOptions{})
	if err != nil || res == nil || res.Completed == nil || res.Failed == nil || len(res.Completed)+len(res.Failed) != 0 {
		t.Fatalf("result %+v err %v", res, err)
	}
}

func TestDownloadScreenResultWithoutRun(t *testing.T) {
	h := newDownloadHarness(t, []Download{downloadFetchDone("One"), downloadFetchDone("Two")}, DownloadManagerOptions{})
	h.tickUntil(t, func(Outcome) bool { return h.s.dm.isAllComplete })
	res, err := h.s.Result()
	if err != nil || res == nil {
		t.Fatalf("result %+v err %v", res, err)
	}
	if len(res.Completed) != 2 || len(res.Failed) != 0 {
		t.Fatalf("completed %d failed %d", len(res.Completed), len(res.Failed))
	}
	names := map[string]bool{}
	for _, d := range res.Completed {
		names[d.DisplayName] = true
	}
	if !names["One"] || !names["Two"] {
		t.Fatalf("completed %v", names)
	}
}

func TestDownloadScreenResultAfterCancel(t *testing.T) {
	started := make(chan struct{})
	h := newDownloadHarness(t, []Download{{DisplayName: "Slow", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}}}, DownloadManagerOptions{})
	h.frame()
	<-started
	h.press(constants.VirtualButtonY)
	res, err := h.s.Result()
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("result %+v err %v", res, err)
	}
}
