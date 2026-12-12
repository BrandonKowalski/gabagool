package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	gaba "github.com/BrandonKowalski/gabagool/v3/pkg/gabagool"
)

const (
	httpBodySize  = 5 << 20
	httpChunkSize = 64 << 10
	httpChunkWait = 40 * time.Millisecond
)

func simulatedFetch(total int64, steps int, step time.Duration, failAt int) func(context.Context, func(done, total int64)) error {
	return func(ctx context.Context, report func(done, total int64)) error {
		for i := 1; i <= steps; i++ {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(step):
			}
			if failAt > 0 && i == failAt {
				return errors.New("simulated server error")
			}
			report(total*int64(i)/int64(steps), total)
		}
		return nil
	}
}

func stubbornFetch(ctx context.Context, report func(done, total int64)) error {
	const total = 10 << 20
	for i := 1; i <= 100; i++ {
		time.Sleep(100 * time.Millisecond)
		report(total*int64(i)/100, total)
		if ctx.Err() != nil {
			time.Sleep(3 * time.Second)
			return ctx.Err()
		}
	}
	return nil
}

func fetchRow(name string, fetch func(context.Context, func(done, total int64)) error) gaba.Download {
	return gaba.Download{DisplayName: name, Location: filepath.Join(os.TempDir(), "gabagool-test", name), Fetch: fetch}
}

func downloadSummary(res *gaba.DownloadResult, err error) (string, error) {
	if err != nil {
		return "", err
	}
	lines := []string{fmt.Sprintf("Completed %d, failed %d", len(res.Completed), len(res.Failed))}
	for _, f := range res.Failed {
		name := f.Download.DisplayName
		if name == "" {
			name = filepath.Base(f.Download.Location)
		}
		lines = append(lines, fmt.Sprintf("%s: %v", name, f.Error))
	}
	return strings.Join(lines, "\n"), nil
}

func throttledServer() (*httptest.Server, error) {
	body := make([]byte, httpBodySize)
	if _, err := rand.Read(body); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		flusher, _ := w.(http.Flusher)
		for off := 0; off < len(body); off += httpChunkSize {
			end := min(off+httpChunkSize, len(body))
			if _, err := w.Write(body[off:end]); err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
			select {
			case <-r.Context().Done():
				return
			case <-time.After(httpChunkWait):
			}
		}
	}))
	srv.Listener.Close()
	srv.Listener = ln
	srv.Start()
	return srv, nil
}

func httpScenario() (string, error) {
	srv, err := throttledServer()
	if err != nil {
		return "", err
	}
	defer srv.Close()
	dir := filepath.Join(os.TempDir(), "gabagool-test")
	defer os.RemoveAll(dir)
	downloads := []gaba.Download{
		{URL: srv.URL + "/first.bin", Location: filepath.Join(dir, "first.bin")},
		{URL: srv.URL + "/second.bin", Location: filepath.Join(dir, "second.bin"), DisplayName: "Second file, with a display name"},
	}
	res, err := gaba.DownloadManager(downloads, map[string]string{"X-Test": "gabagool"}, gaba.DownloadManagerOptions{})
	var lines []string
	for _, d := range downloads {
		for _, path := range []string{d.Location, d.Location + ".part"} {
			if info, statErr := os.Stat(path); statErr == nil {
				lines = append(lines, fmt.Sprintf("%s: %d bytes on disk", filepath.Base(path), info.Size()))
			} else {
				lines = append(lines, fmt.Sprintf("%s: not on disk", filepath.Base(path)))
			}
		}
	}
	if err != nil {
		return strings.Join(lines, "\n"), err
	}
	summary, err := downloadSummary(res, nil)
	if err != nil {
		return "", err
	}
	return summary + "\n" + strings.Join(lines, "\n"), nil
}

func downloadScenarios() []scenario {
	return []scenario{
		{"3 Fetch rows", func() (string, error) {
			return downloadSummary(gaba.DownloadManager([]gaba.Download{
				fetchRow("alpha.zip", simulatedFetch(8<<20, 40, 100*time.Millisecond, 0)),
				fetchRow("bravo.zip", simulatedFetch(24<<20, 60, 100*time.Millisecond, 0)),
				fetchRow("a-file-name-that-is-much-too-long-to-fit-on-one-row.zip", simulatedFetch(3<<20, 25, 100*time.Millisecond, 0)),
			}, nil, gaba.DownloadManagerOptions{}))
		}},
		{"8 rows, 2 at a time", func() (string, error) {
			rows := make([]gaba.Download, 8)
			for i := range rows {
				rows[i] = fetchRow(fmt.Sprintf("file-%d.bin", i+1), simulatedFetch(int64(i+2)<<20, 20+5*i, 80*time.Millisecond, 0))
			}
			return downloadSummary(gaba.DownloadManager(rows, nil, gaba.DownloadManagerOptions{MaxConcurrent: 2}))
		}},
		{"Fetch that fails", func() (string, error) {
			return downloadSummary(gaba.DownloadManager([]gaba.Download{
				fetchRow("fails-halfway.zip", simulatedFetch(6<<20, 30, 100*time.Millisecond, 15)),
				fetchRow("succeeds.zip", simulatedFetch(4<<20, 20, 100*time.Millisecond, 0)),
			}, nil, gaba.DownloadManagerOptions{}))
		}},
		{"Fetch ignores cancel for 3 s", func() (string, error) {
			return downloadSummary(gaba.DownloadManager([]gaba.Download{
				fetchRow("stubborn.zip (press Y)", stubbornFetch),
				fetchRow("polite.zip", simulatedFetch(10<<20, 100, 100*time.Millisecond, 0)),
			}, nil, gaba.DownloadManagerOptions{}))
		}},
		{"HTTP, throttled 5 MiB", httpScenario},
		{"Auto-continue", func() (string, error) {
			return downloadSummary(gaba.DownloadManager([]gaba.Download{
				fetchRow("quick-1.bin", simulatedFetch(2<<20, 15, 100*time.Millisecond, 0)),
				fetchRow("quick-2.bin", simulatedFetch(3<<20, 20, 100*time.Millisecond, 0)),
			}, nil, gaba.DownloadManagerOptions{AutoContinueOnComplete: true}))
		}},
	}
}
