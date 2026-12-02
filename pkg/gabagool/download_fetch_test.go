package gabagool

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func fetchManager(downloads ...Download) *downloadManager {
	dm := &downloadManager{maxConcurrent: 3}
	for _, d := range downloads {
		dm.downloadQueue = append(dm.downloadQueue, newDownloadJob(d))
	}
	return dm
}

func TestFetchRowRunsFetchAndRecordsProgress(t *testing.T) {
	var seen *downloadJob
	dm := fetchManager(Download{DisplayName: "Zelda", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		report(50, 100)
		return nil
	}})
	seen = dm.downloadQueue[0]
	dm.startNextDownloads()
	dm.wait()
	dm.updateJobStatus()
	if len(dm.completedDownloads) != 1 || dm.completedDownloads[0].DisplayName != "Zelda" {
		t.Fatalf("completed = %+v", dm.completedDownloads)
	}
	if seen.downloadedSize != 50 || seen.totalSize != 100 || seen.progress != 0.5 {
		t.Fatalf("progress = %d/%d %.2f", seen.downloadedSize, seen.totalSize, seen.progress)
	}
}

func TestFetchUnknownTotalLeavesProgressAtZero(t *testing.T) {
	dm := fetchManager(Download{Fetch: func(ctx context.Context, report func(done, total int64)) error {
		report(70, 0)
		return nil
	}})
	job := dm.downloadQueue[0]
	dm.startNextDownloads()
	dm.wait()
	if job.downloadedSize != 70 || job.progress != 0 {
		t.Fatalf("progress = %d %.2f", job.downloadedSize, job.progress)
	}
}

func TestFetchErrorFailsTheRow(t *testing.T) {
	boom := errors.New("boom")
	dm := fetchManager(Download{DisplayName: "Bad", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		return boom
	}})
	dm.startNextDownloads()
	dm.wait()
	dm.updateJobStatus()
	if len(dm.failedDownloads) != 1 || !errors.Is(dm.errors[0], boom) {
		t.Fatalf("failed = %+v errors = %v", dm.failedDownloads, dm.errors)
	}
}

func TestCancelCancelsFetchContextAndWaitsForReturn(t *testing.T) {
	started := make(chan struct{})
	var returned atomic.Bool
	dm := fetchManager(Download{DisplayName: "Slow", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		close(started)
		<-ctx.Done()
		returned.Store(true)
		return ctx.Err()
	}}, Download{DisplayName: "Queued", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		t.Error("queued fetch ran after cancel")
		return nil
	}})
	dm.maxConcurrent = 1
	dm.startNextDownloads()
	<-started
	dm.cancelAllDownloads()
	dm.wait()
	dm.updateJobStatus()
	if !returned.Load() {
		t.Fatal("wait returned before Fetch did")
	}
	if len(dm.failedDownloads) != 2 {
		t.Fatalf("failed = %+v", dm.failedDownloads)
	}
	for _, err := range dm.errors {
		if !errors.Is(err, ErrDownloadCancelled) {
			t.Fatalf("error = %v", err)
		}
	}
}

func TestFetchHonorsMaxConcurrent(t *testing.T) {
	release := make(chan struct{})
	var running, peak atomic.Int32
	fetch := func(ctx context.Context, report func(done, total int64)) error {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		<-release
		running.Add(-1)
		return nil
	}
	dm := fetchManager(Download{Fetch: fetch}, Download{Fetch: fetch}, Download{Fetch: fetch})
	dm.maxConcurrent = 2
	dm.startNextDownloads()
	if len(dm.activeJobs) != 2 || len(dm.downloadQueue) != 1 {
		t.Fatalf("active %d queued %d", len(dm.activeJobs), len(dm.downloadQueue))
	}
	close(release)
	dm.wait()
	dm.updateJobStatus()
	dm.startNextDownloads()
	dm.wait()
	dm.updateJobStatus()
	if peak.Load() > 2 || len(dm.completedDownloads) != 3 {
		t.Fatalf("peak %d completed %d", peak.Load(), len(dm.completedDownloads))
	}
}

func TestCancelKeepsARowThatAlreadyFinished(t *testing.T) {
	dm := fetchManager(Download{DisplayName: "Done", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		return nil
	}})
	dm.startNextDownloads()
	dm.wait()
	dm.cancelAllDownloads()
	dm.updateJobStatus()
	if len(dm.completedDownloads) != 1 || len(dm.failedDownloads) != 0 {
		t.Fatalf("completed %d failed %d", len(dm.completedDownloads), len(dm.failedDownloads))
	}
}

func TestCancelLetsAFetchThatFinishesComplete(t *testing.T) {
	started := make(chan struct{})
	dm := fetchManager(Download{DisplayName: "Placed", Fetch: func(ctx context.Context, report func(done, total int64)) error {
		close(started)
		<-ctx.Done()
		return nil
	}})
	dm.startNextDownloads()
	<-started
	dm.cancelAllDownloads()
	if dm.isAllComplete {
		t.Fatal("complete before the fetch returned")
	}
	dm.wait()
	dm.updateJobStatus()
	if len(dm.completedDownloads) != 1 || len(dm.failedDownloads) != 0 {
		t.Fatalf("completed %d failed %d", len(dm.completedDownloads), len(dm.failedDownloads))
	}
}

func TestCancelTwiceWhileFetchesStop(t *testing.T) {
	started := make(chan struct{})
	dm := fetchManager(Download{Fetch: func(ctx context.Context, report func(done, total int64)) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}})
	dm.startNextDownloads()
	<-started
	dm.cancelAllDownloads()
	dm.cancelAllDownloads()
	dm.wait()
	dm.updateJobStatus()
	if len(dm.failedDownloads) != 1 {
		t.Fatalf("failed %d", len(dm.failedDownloads))
	}
}
