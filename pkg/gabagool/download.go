package gabagool

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Download represents a single file to download.
type Download struct {
	URL         string        // URL to download from
	Location    string        // Local file path to save to
	DisplayName string        // Optional display name (uses filename if empty)
	Timeout     time.Duration // Request timeout (default: 120 minutes)
	Fetch       func(ctx context.Context, report func(done, total int64)) error
}

// DownloadError represents a failed download with its error.
type DownloadError struct {
	Download Download
	Error    error
}

// DownloadResult represents the result of the DownloadManager.
type DownloadResult struct {
	Completed []Download
	Failed    []DownloadError
}

// DownloadManagerOptions configures the download manager behavior.
type DownloadManagerOptions struct {
	AutoContinueOnComplete bool // Exit automatically when all downloads complete without errors
	MaxConcurrent          int  // Maximum concurrent downloads (default: 3)
	SkipSSLVerification    bool // Bypass SSL certificate validation (for self-signed certs)

	// Optional label overrides for localisation; empty uses the English default.
	CloseText                 string // "Close"
	CancelDownloadText        string // "Cancel Download"
	CancelAllDownloadsText    string // "Cancel All Downloads"
	ShowSpeedText             string // "Show Speed"
	HideSpeedText             string // "Hide Speed"
	DownloadCompletedText     string // "Download Completed!"
	AllDownloadsCompletedText string // "All Downloads Completed!"
	DownloadFailedText        string // "Download Failed!"
	AllDownloadsFailedText    string // "All Downloads Failed!"
	DownloadCanceledText      string // "Download Canceled!"
	AllDownloadsCanceledText  string // "All Downloads Canceled!"
	AverageSpeedText          string // "Average Speed", rendered as "<text>: 1.23 MB/s"
}

type downloadLabels struct {
	close, cancelDownload, cancelAllDownloads, showSpeed, hideSpeed string
	downloadCompleted, allDownloadsCompleted                        string
	downloadFailed, allDownloadsFailed                              string
	downloadCanceled, allDownloadsCanceled                          string
	averageSpeed                                                    string
}

func resolveDownloadLabels(opts DownloadManagerOptions) downloadLabels {
	or := func(override, fallback string) string {
		if override != "" {
			return override
		}
		return fallback
	}
	return downloadLabels{
		close:                 or(opts.CloseText, "Close"),
		cancelDownload:        or(opts.CancelDownloadText, "Cancel Download"),
		cancelAllDownloads:    or(opts.CancelAllDownloadsText, "Cancel All Downloads"),
		showSpeed:             or(opts.ShowSpeedText, "Show Speed"),
		hideSpeed:             or(opts.HideSpeedText, "Hide Speed"),
		downloadCompleted:     or(opts.DownloadCompletedText, "Download Completed!"),
		allDownloadsCompleted: or(opts.AllDownloadsCompletedText, "All Downloads Completed!"),
		downloadFailed:        or(opts.DownloadFailedText, "Download Failed!"),
		allDownloadsFailed:    or(opts.AllDownloadsFailedText, "All Downloads Failed!"),
		downloadCanceled:      or(opts.DownloadCanceledText, "Download Canceled!"),
		allDownloadsCanceled:  or(opts.AllDownloadsCanceledText, "All Downloads Canceled!"),
		averageSpeed:          or(opts.AverageSpeedText, "Average Speed"),
	}
}

type downloadJob struct {
	mu             sync.Mutex
	download       Download
	progress       float64
	totalSize      int64
	downloadedSize int64
	timeout        time.Duration
	isComplete     bool
	hasError       bool
	error          error
	cancelChan     chan struct{}

	lastSpeedUpdate time.Time
	lastSpeedBytes  int64
	currentSpeed    float64
}

type downloadManager struct {
	downloads          []Download
	downloadQueue      []*downloadJob
	activeJobs         []*downloadJob
	completedDownloads []Download
	failedDownloads    []Download
	errors             []error
	isAllComplete      bool
	maxConcurrent      int

	headers            map[string]string
	insecureSkipVerify bool

	labels downloadLabels

	workers    sync.WaitGroup
	cancelling bool
}

func newDownloadManager(downloads []Download, headers map[string]string) *downloadManager {
	dm := &downloadManager{
		downloads:          downloads,
		downloadQueue:      []*downloadJob{},
		activeJobs:         []*downloadJob{},
		completedDownloads: []Download{},
		failedDownloads:    []Download{},
		errors:             []error{},
		maxConcurrent:      3,
		headers:            headers,
	}
	for _, download := range downloads {
		dm.downloadQueue = append(dm.downloadQueue, newDownloadJob(download))
	}
	return dm
}

// DownloadManager manages and displays download progress.
// Returns ErrCancelled if the user cancels the downloads.
func DownloadManager(downloads []Download, headers map[string]string, opts DownloadManagerOptions) (*DownloadResult, error) {
	if len(downloads) == 0 {
		return &DownloadResult{Completed: []Download{}, Failed: []DownloadError{}}, nil
	}
	s := NewDownloadScreen(downloads, headers, opts)
	defer s.Close()
	return s.finish(Run(s))
}

func (dm *downloadManager) result() *DownloadResult {
	failed := make([]DownloadError, len(dm.failedDownloads))
	for i, download := range dm.failedDownloads {
		var downloadErr error
		if i < len(dm.errors) {
			downloadErr = dm.errors[i]
		}
		failed[i] = DownloadError{Download: download, Error: downloadErr}
	}
	return &DownloadResult{Completed: dm.completedDownloads, Failed: failed}
}

func newDownloadJob(download Download) *downloadJob {
	timeout := download.Timeout
	if timeout == 0 {
		timeout = 120 * time.Minute
	}
	return &downloadJob{
		download:   download,
		timeout:    timeout,
		cancelChan: make(chan struct{}),
	}
}

func (dm *downloadManager) wait() {
	dm.workers.Wait()
}

func (dm *downloadManager) getAverageSpeed() float64 {
	if len(dm.activeJobs) == 0 {
		return 0
	}

	var totalSpeed float64
	activeCount := 0
	for _, job := range dm.activeJobs {
		if speed := job.view().currentSpeed; speed > 0 {
			totalSpeed += speed
			activeCount++
		}
	}

	if activeCount == 0 {
		return 0
	}

	return totalSpeed / float64(activeCount)
}

func (dm *downloadManager) startNextDownloads() {
	availableSlots := dm.maxConcurrent - len(dm.activeJobs)
	if availableSlots <= 0 {
		return
	}

	for i := 0; i < availableSlots && len(dm.downloadQueue) > 0; i++ {
		job := dm.downloadQueue[0]
		dm.downloadQueue = dm.downloadQueue[1:]
		dm.activeJobs = append(dm.activeJobs, job)

		dm.workers.Add(1)
		go func() {
			defer dm.workers.Done()
			if job.download.Fetch != nil {
				dm.runFetch(job)
			} else {
				dm.downloadFile(job)
			}
		}()
	}
}

func (dm *downloadManager) updateJobStatus() {
	var remaining []*downloadJob

	for _, job := range dm.activeJobs {
		complete, failed, err := job.outcome()
		if complete {
			dm.completedDownloads = append(dm.completedDownloads, job.download)
		} else if failed {
			dm.failedDownloads = append(dm.failedDownloads, job.download)
			dm.errors = append(dm.errors, err)
		} else {
			remaining = append(remaining, job)
		}
	}

	dm.activeJobs = remaining
}

func (dm *downloadManager) cancelAllDownloads() {
	if dm.cancelling {
		return
	}
	dm.cancelling = true
	var fetching []*downloadJob
	for _, job := range dm.activeJobs {
		close(job.cancelChan)
		if job.download.Fetch != nil {
			fetching = append(fetching, job)
			continue
		}
		job.finish(ErrDownloadCancelled)
		if complete, _, err := job.outcome(); complete {
			dm.completedDownloads = append(dm.completedDownloads, job.download)
		} else {
			dm.failedDownloads = append(dm.failedDownloads, job.download)
			dm.errors = append(dm.errors, err)
		}
	}

	for _, job := range dm.downloadQueue {
		job.finish(ErrDownloadCancelled)
		dm.failedDownloads = append(dm.failedDownloads, job.download)
		dm.errors = append(dm.errors, ErrDownloadCancelled)
	}

	dm.activeJobs = fetching
	dm.downloadQueue = []*downloadJob{}
	dm.isAllComplete = len(fetching) == 0
}

type jobView struct {
	progress       float64
	totalSize      int64
	downloadedSize int64
	currentSpeed   float64
}

func (job *downloadJob) view() jobView {
	job.mu.Lock()
	defer job.mu.Unlock()
	return jobView{
		progress:       job.progress,
		totalSize:      job.totalSize,
		downloadedSize: job.downloadedSize,
		currentSpeed:   job.currentSpeed,
	}
}

func (job *downloadJob) outcome() (bool, bool, error) {
	job.mu.Lock()
	defer job.mu.Unlock()
	return job.isComplete, job.hasError, job.error
}

func (job *downloadJob) finish(err error) {
	job.mu.Lock()
	defer job.mu.Unlock()
	if job.isComplete || job.hasError {
		return
	}
	if err != nil {
		job.hasError = true
		job.error = err
		return
	}
	job.isComplete = true
}

func (job *downloadJob) start() {
	job.mu.Lock()
	defer job.mu.Unlock()
	job.lastSpeedUpdate = time.Now()
	job.lastSpeedBytes = 0
	job.currentSpeed = 0
}

func (job *downloadJob) record(done, total int64) {
	job.mu.Lock()
	defer job.mu.Unlock()
	job.downloadedSize = done
	job.totalSize = total
	if total > 0 {
		job.progress = float64(done) / float64(total)
	}
	now := time.Now()
	elapsed := now.Sub(job.lastSpeedUpdate).Seconds()
	if elapsed >= 0.5 {
		job.currentSpeed = float64(done-job.lastSpeedBytes) / elapsed
		job.lastSpeedUpdate = now
		job.lastSpeedBytes = done
	}
}

func (dm *downloadManager) runFetch(job *downloadJob) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-job.cancelChan:
			cancel()
		case <-ctx.Done():
		}
	}()
	job.start()
	err := job.download.Fetch(ctx, job.record)
	if err != nil && ctx.Err() != nil {
		err = ErrDownloadCancelled
	}
	job.finish(err)
}

func (dm *downloadManager) downloadFile(job *downloadJob) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-job.cancelChan:
			cancel()
		case <-ctx.Done():
		}
	}()
	err := dm.transfer(ctx, job)
	if err != nil && ctx.Err() != nil {
		err = ErrDownloadCancelled
	}
	job.finish(err)
	if err == nil {
		if complete, _, _ := job.outcome(); !complete {
			os.Remove(job.download.Location)
		}
	}
}

func newDownloadClient(timeout time.Duration, insecureSkipVerify bool) *http.Client {
	// Clone the default transport to preserve certifiable's root CA configuration
	transport := http.DefaultTransport.(*http.Transport).Clone()

	// Apply custom pooling and timeout settings
	transport.MaxIdleConns = 100
	transport.IdleConnTimeout = 90 * time.Second
	transport.MaxIdleConnsPerHost = 10

	// Apply InsecureSkipVerify if configured
	if insecureSkipVerify {
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{}
		}
		transport.TLSClientConfig.InsecureSkipVerify = true
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}
}

func (dm *downloadManager) transfer(ctx context.Context, job *downloadJob) error {
	filePath := job.download.Location

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.download.URL, nil)
	if err != nil {
		return err
	}
	for k, v := range dm.headers {
		req.Header.Add(k, v)
	}

	resp, err := newDownloadClient(job.timeout, dm.insecureSkipVerify).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	total := resp.ContentLength
	job.record(0, total)

	partPath := filePath + ".part"
	out, err := os.Create(partPath)
	if err != nil {
		return err
	}

	job.start()

	reader := &progressReader{
		reader: resp.Body,
		onProgress: func(bytesRead int64) {
			job.record(bytesRead, total)
		},
		reportInterval: 1024,
	}

	_, err = io.Copy(out, reader)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		err = os.Rename(partPath, filePath)
	}
	if err != nil {
		os.Remove(partPath)
		return err
	}
	return nil
}

type progressReader struct {
	reader         io.Reader
	onProgress     func(bytesRead int64)
	bytesRead      int64
	lastReported   int64
	reportInterval int64
}

func (r *progressReader) Read(p []byte) (n int, err error) {
	n, err = r.reader.Read(p)
	r.bytesRead += int64(n)

	if r.bytesRead-r.lastReported >= r.reportInterval {
		if r.onProgress != nil {
			r.onProgress(r.bytesRead)
		}
		r.lastReported = r.bytesRead
	}

	if err != nil && r.onProgress != nil {
		r.onProgress(r.bytesRead)
	}

	return
}
