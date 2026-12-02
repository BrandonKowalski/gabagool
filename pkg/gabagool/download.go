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

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/ttf"

	"github.com/veandco/go-sdl2/sdl"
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
	window             *internal.Window
	downloads          []Download
	downloadQueue      []*downloadJob
	activeJobs         []*downloadJob
	completedDownloads []Download
	failedDownloads    []Download
	errors             []error
	isAllComplete      bool
	maxConcurrent      int
	cancellationError  error

	progressBarWidth  int32
	progressBarHeight int32
	progressBarX      int32

	scrollOffset int32

	headers            map[string]string
	lastInputTime      time.Time
	inputDelay         time.Duration
	insecureSkipVerify bool

	showSpeed bool

	labels downloadLabels

	workers    sync.WaitGroup
	cancelling bool
}

func newDownloadManager(downloads []Download, headers map[string]string) *downloadManager {
	window := internal.GetWindow()

	responsiveBarWidth := window.GetWidth() * 3 / 4
	if responsiveBarWidth > 900 {
		responsiveBarWidth = 900
	}
	progressBarHeight := int32(40)
	progressBarX := (window.GetWidth() - responsiveBarWidth) / 2

	return &downloadManager{
		window:             window,
		downloads:          downloads,
		downloadQueue:      []*downloadJob{},
		activeJobs:         []*downloadJob{},
		completedDownloads: []Download{},
		failedDownloads:    []Download{},
		errors:             []error{},
		isAllComplete:      false,
		maxConcurrent:      3,
		headers:            headers,
		progressBarWidth:   responsiveBarWidth,
		progressBarHeight:  progressBarHeight,
		progressBarX:       progressBarX,
		scrollOffset:       0,
		inputDelay:         constants.DefaultInputDelay,
		showSpeed:          false,
	}
}

// DownloadManager manages and displays download progress.
// Returns ErrCancelled if the user cancels the downloads.
func DownloadManager(downloads []Download, headers map[string]string, opts DownloadManagerOptions) (*DownloadResult, error) {
	downloadManager := newDownloadManager(downloads, headers)

	if opts.MaxConcurrent > 0 {
		downloadManager.maxConcurrent = opts.MaxConcurrent
	}
	downloadManager.insecureSkipVerify = opts.SkipSSLVerification
	downloadManager.labels = resolveDownloadLabels(opts)

	result := DownloadResult{
		Completed: []Download{},
		Failed:    []DownloadError{},
	}
	cancelled := false

	if len(downloads) == 0 {
		return &result, nil
	}

	window := internal.GetWindow()
	renderer := window.Renderer
	processor := internal.GetInputProcessor()

	for _, download := range downloads {
		downloadManager.downloadQueue = append(downloadManager.downloadQueue, newDownloadJob(download))
	}

	downloadManager.startNextDownloads()

	downloadManager.render(renderer)
	window.Present()

	running := true
	var err error

	for running {
		if event := sdl.WaitEventTimeout(16); event != nil {
			switch event.(type) {
			case *sdl.QuitEvent:
				running = false
				err = sdl.GetError()
				downloadManager.cancelAllDownloads()
				cancelled = true

			case *sdl.KeyboardEvent, *sdl.ControllerButtonEvent, *sdl.ControllerAxisEvent, *sdl.JoyButtonEvent, *sdl.JoyAxisEvent, *sdl.JoyHatEvent:
				inputEvent := processor.ProcessSDLEvent(event.(sdl.Event))
				if inputEvent != nil && inputEvent.Pressed && downloadManager.isInputAllowed() {
					downloadManager.lastInputTime = time.Now()

					if downloadManager.isAllComplete {
						running = false
					} else if inputEvent.Button == constants.VirtualButtonY {
						downloadManager.cancelAllDownloads()
						cancelled = true
					} else if inputEvent.Button == constants.VirtualButtonX {
						downloadManager.showSpeed = !downloadManager.showSpeed
					}
				}
			}
		}

		downloadManager.updateJobStatus()

		if len(downloadManager.activeJobs) < downloadManager.maxConcurrent && len(downloadManager.downloadQueue) > 0 {
			downloadManager.startNextDownloads()
		}

		if len(downloadManager.activeJobs) == 0 && len(downloadManager.downloadQueue) == 0 && !downloadManager.isAllComplete {
			downloadManager.isAllComplete = true

			if opts.AutoContinueOnComplete && len(downloadManager.failedDownloads) == 0 {
				running = false
			}
		}

		downloadManager.render(renderer)
		window.Present()
	}

	downloadManager.wait()

	if err != nil {
		return nil, err
	}

	if cancelled {
		return nil, ErrCancelled
	}

	result.Completed = downloadManager.completedDownloads

	result.Failed = make([]DownloadError, len(downloadManager.failedDownloads))
	for i, download := range downloadManager.failedDownloads {
		var downloadErr error
		if i < len(downloadManager.errors) {
			downloadErr = downloadManager.errors[i]
		}
		result.Failed[i] = DownloadError{
			Download: download,
			Error:    downloadErr,
		}
	}

	return &result, nil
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

func (dm *downloadManager) isInputAllowed() bool {
	return time.Since(dm.lastInputTime) >= dm.inputDelay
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
	url := job.download.URL
	filePath := job.download.Location

	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		job.finish(err)
		return
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		job.finish(err)
		return
	}

	if dm.headers != nil {
		for k, v := range dm.headers {
			req.Header.Add(k, v)
		}
	}

	// Clone the default transport to preserve certifiable's root CA configuration
	transport := http.DefaultTransport.(*http.Transport).Clone()

	// Apply custom pooling and timeout settings
	transport.MaxIdleConns = 100
	transport.IdleConnTimeout = 90 * time.Second
	transport.MaxIdleConnsPerHost = 10

	// Apply InsecureSkipVerify if configured
	if dm.insecureSkipVerify {
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{}
		}
		transport.TLSClientConfig.InsecureSkipVerify = true
	}

	client := &http.Client{
		Timeout:   job.timeout,
		Transport: transport,
	}
	resp, err := client.Do(req)
	if err != nil {
		job.finish(err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		job.finish(fmt.Errorf("bad status: %s", resp.Status))
		return
	}

	total := resp.ContentLength
	job.record(0, total)

	out, err := os.Create(filePath)
	if err != nil {
		job.finish(err)
		return
	}
	defer out.Close()

	job.start()

	reader := &progressReader{
		reader: resp.Body,
		onProgress: func(bytesRead int64) {
			job.record(bytesRead, total)
		},
		reportInterval: 1024,
	}

	done := make(chan error, 1)
	go func() {
		_, err := io.Copy(out, reader)
		done <- err
	}()

	select {
	case err := <-done:
		job.finish(err)
	case <-job.cancelChan:
		job.finish(ErrDownloadCancelled)
	}
}

func truncateFilename(filename string, maxWidth int32, font *ttf.Font) string {
	surface, _ := font.RenderUTF8Blended(filename, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	if surface == nil {
		return filename
	}
	defer surface.Free()

	if surface.W <= maxWidth {
		return filename
	}

	ellipsis := "..."
	for len(filename) > 5 {
		filename = filename[:len(filename)-1]
		surface, _ := font.RenderUTF8Blended(filename+ellipsis, sdl.Color{R: 255, G: 255, B: 255, A: 255})
		if surface == nil {
			break
		}
		if surface.W <= maxWidth {
			surface.Free()
			return filename + ellipsis
		}
		surface.Free()
	}

	return filename + ellipsis
}

func (dm *downloadManager) render(renderer *sdl.Renderer) {
	renderer.SetDrawColor(0, 0, 0, 255)
	renderer.Clear()

	font := internal.Fonts.SmallFont
	windowWidth := dm.window.GetWidth()
	windowHeight := dm.window.GetHeight()

	contentAreaStart := int32(20)
	contentAreaHeight := windowHeight - 20

	if len(dm.activeJobs) == 0 && dm.isAllComplete {
		var completeColor sdl.Color
		var completeText string

		multiple := len(dm.downloads) > 1

		if dm.failedDownloads != nil && len(dm.failedDownloads) > 0 {
			if dm.errors != nil && len(dm.errors) > 0 && dm.errors[0] != nil && dm.errors[0].Error() != "download cancelled by user" {
				completeText = dm.labels.downloadFailed
				if multiple {
					completeText = dm.labels.allDownloadsFailed
				}
				completeColor = sdl.Color{R: 255, G: 0, B: 0, A: 255}
			} else {
				completeText = dm.labels.downloadCanceled
				if multiple {
					completeText = dm.labels.allDownloadsCanceled
				}
				completeColor = sdl.Color{R: 255, G: 0, B: 0, A: 255}
			}
		} else {
			completeText = dm.labels.downloadCompleted
			if multiple {
				completeText = dm.labels.allDownloadsCompleted
			}
			completeColor = sdl.Color{R: 100, G: 255, B: 100, A: 255}
		}

		completeSurface, err := font.RenderUTF8Blended(completeText, completeColor)
		if err == nil && completeSurface != nil {
			completeTexture, err := renderer.CreateTextureFromSurface(completeSurface)
			if err == nil {
				centerY := (windowHeight - completeSurface.H) / 2
				completeRect := &sdl.Rect{
					X: (windowWidth - completeSurface.W) / 2,
					Y: centerY,
					W: completeSurface.W,
					H: completeSurface.H,
				}
				renderer.Copy(completeTexture, nil, completeRect)
				completeTexture.Destroy()
			}
			completeSurface.Free()
		}
	} else {
		maxFilenameSurface, _ := font.RenderUTF8Blended("Sample", sdl.Color{R: 255, G: 255, B: 255, A: 255})
		filenameHeight := int32(0)
		if maxFilenameSurface != nil {
			filenameHeight = maxFilenameSurface.H
			maxFilenameSurface.Free()
		}

		spacingBetweenFilenameAndBar := int32(5)
		spacingBetweenDownloads := int32(25)

		singleDownloadHeight := filenameHeight + spacingBetweenFilenameAndBar + dm.progressBarHeight

		// Only add space for individual speed display when there's a single download
		if dm.showSpeed && len(dm.activeJobs) == 1 {
			speedTextHeight := filenameHeight
			singleDownloadHeight += speedTextHeight + 5
		}

		averageSpeedHeight := int32(0)
		if dm.showSpeed && len(dm.activeJobs) > 1 {
			avgSpeed := dm.getAverageSpeed()
			if avgSpeed > 0 {
				avgSpeedMBps := avgSpeed / 1048576.0
				avgSpeedText := fmt.Sprintf("%s: %.2f MB/s", dm.labels.averageSpeed, avgSpeedMBps)
				avgSpeedSurface, err := font.RenderUTF8Blended(avgSpeedText, sdl.Color{R: 100, G: 200, B: 255, A: 255})
				if err == nil && avgSpeedSurface != nil {
					avgSpeedTexture, err := renderer.CreateTextureFromSurface(avgSpeedSurface)
					if err == nil {
						avgSpeedRect := &sdl.Rect{
							X: (windowWidth - avgSpeedSurface.W) / 2,
							Y: contentAreaStart,
							W: avgSpeedSurface.W,
							H: avgSpeedSurface.H,
						}
						renderer.Copy(avgSpeedTexture, nil, avgSpeedRect)
						avgSpeedTexture.Destroy()
						averageSpeedHeight = avgSpeedSurface.H + 15 // Add spacing
					}
					avgSpeedSurface.Free()
				}
			}
		}

		if len(dm.activeJobs) > 0 {
			// Check if we have no queued downloads and 1-3 active jobs
			hasNoQueue := len(dm.downloadQueue) == 0

			if hasNoQueue && len(dm.activeJobs) <= 3 {
				// Center 1-3 downloads vertically when no queue
				footerHeight := int32(80)
				availableHeight := contentAreaHeight - footerHeight - averageSpeedHeight

				totalHeight := int32(len(dm.activeJobs))*singleDownloadHeight + int32(len(dm.activeJobs)-1)*spacingBetweenDownloads
				startY := contentAreaStart + averageSpeedHeight + (availableHeight-totalHeight)/2
				if startY < contentAreaStart+averageSpeedHeight {
					startY = contentAreaStart + averageSpeedHeight + 10
				}

				for i, job := range dm.activeJobs {
					itemY := startY + int32(i)*(singleDownloadHeight+spacingBetweenDownloads)
					dm.renderDownloadItem(renderer, job, windowWidth, itemY, filenameHeight, spacingBetweenFilenameAndBar)
				}
			} else {
				dm.renderMultipleDownloads(renderer, windowWidth, contentAreaStart+averageSpeedHeight, contentAreaHeight-averageSpeedHeight, filenameHeight, spacingBetweenFilenameAndBar, spacingBetweenDownloads, singleDownloadHeight)
			}
		}
	}

	var footerHelpItems []FooterHelpItem
	if dm.isAllComplete {
		footerHelpItems = append(footerHelpItems, FooterHelpItem{ButtonName: "A", HelpText: dm.labels.close})
	} else {
		helpText := dm.labels.cancelDownload
		if len(dm.downloads) > 1 {
			helpText = dm.labels.cancelAllDownloads
		}
		footerHelpItems = append(footerHelpItems, FooterHelpItem{ButtonName: "Y", HelpText: helpText})

		speedToggleText := dm.labels.showSpeed
		if dm.showSpeed {
			speedToggleText = dm.labels.hideSpeed
		}
		footerHelpItems = append(footerHelpItems, FooterHelpItem{ButtonName: "X", HelpText: speedToggleText})
	}

	renderFooter(renderer, internal.Fonts.SmallFont, footerHelpItems, 20, true, true)
}

func (dm *downloadManager) renderMultipleDownloads(renderer *sdl.Renderer, windowWidth int32, contentAreaStart int32, contentAreaHeight int32, filenameHeight int32, spacingBetweenFilenameAndBar int32, spacingBetweenDownloads int32, singleDownloadHeight int32) {
	maxVisibleDownloads := 3

	remainingTextHeight := int32(0)
	totalRemaining := len(dm.activeJobs) - maxVisibleDownloads + len(dm.downloadQueue)
	if totalRemaining > 0 {
		remainingSurface, _ := internal.Fonts.SmallFont.RenderUTF8Blended("Sample", sdl.Color{R: 150, G: 150, B: 150, A: 255})
		if remainingSurface != nil {
			remainingTextHeight = remainingSurface.H + 15
			remainingSurface.Free()
		}
	}

	totalHeight := int32(maxVisibleDownloads)*singleDownloadHeight + int32(maxVisibleDownloads-1)*spacingBetweenDownloads + remainingTextHeight

	footerHeight := int32(80)
	availableHeight := contentAreaHeight - footerHeight

	startY := contentAreaStart + (availableHeight-totalHeight)/2
	if startY < contentAreaStart {
		startY = contentAreaStart + 10
	}

	renderCount := 0
	for _, job := range dm.activeJobs {
		if renderCount >= maxVisibleDownloads {
			break
		}

		itemY := startY + int32(renderCount)*(singleDownloadHeight+spacingBetweenDownloads)
		dm.renderDownloadItem(renderer, job, windowWidth, itemY, filenameHeight, spacingBetweenFilenameAndBar)
		renderCount++
	}

	if totalRemaining > 0 {
		remainingText := fmt.Sprintf("%d Additional Download%s Queued", totalRemaining, func() string {
			if totalRemaining == 1 {
				return ""
			}
			return "s"
		}())

		remainingSurface, err := internal.Fonts.SmallFont.RenderUTF8Blended(remainingText, sdl.Color{R: 150, G: 150, B: 150, A: 255})
		if err == nil && remainingSurface != nil {
			remainingTexture, err := renderer.CreateTextureFromSurface(remainingSurface)
			if err == nil {
				remainingY := startY + int32(maxVisibleDownloads)*(singleDownloadHeight+spacingBetweenDownloads) + 10
				remainingRect := &sdl.Rect{
					X: (windowWidth - remainingSurface.W) / 2,
					Y: remainingY,
					W: remainingSurface.W,
					H: remainingSurface.H,
				}
				renderer.Copy(remainingTexture, nil, remainingRect)
				remainingTexture.Destroy()
			}
			remainingSurface.Free()
		}
	}
}

func (dm *downloadManager) renderDownloadItem(renderer *sdl.Renderer, job *downloadJob, windowWidth int32, startY int32, filenameHeight int32, spacingBetweenFilenameAndBar int32) {
	v := job.view()
	font := internal.Fonts.SmallFont

	var displayText string
	if job.download.DisplayName != "" {
		displayText = job.download.DisplayName
	} else {
		displayText = filepath.Base(job.download.Location)
	}

	maxWidth := windowWidth * 3 / 4
	if maxWidth > 900 {
		maxWidth = 900
	}
	displayText = truncateFilename(displayText, maxWidth, font)

	filenameSurface, err := font.RenderUTF8Blended(displayText, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	if err == nil && filenameSurface != nil {
		filenameTexture, err := renderer.CreateTextureFromSurface(filenameSurface)
		if err == nil {
			filenameRect := &sdl.Rect{
				X: (windowWidth - filenameSurface.W) / 2,
				Y: startY,
				W: filenameSurface.W,
				H: filenameSurface.H,
			}
			renderer.Copy(filenameTexture, nil, filenameRect)
			filenameTexture.Destroy()
		}
		filenameSurface.Free()
	}

	progressBarY := startY + filenameHeight + spacingBetweenFilenameAndBar

	progressBarBg := sdl.Rect{
		X: dm.progressBarX,
		Y: progressBarY,
		W: dm.progressBarWidth,
		H: dm.progressBarHeight,
	}

	progressWidth := int32(float64(dm.progressBarWidth) * v.progress)

	// Use smooth progress bar with anti-aliased rounded edges
	internal.DrawSmoothProgressBar(
		renderer,
		&progressBarBg,
		progressWidth,
		sdl.Color{R: 50, G: 50, B: 50, A: 255},
		sdl.Color{R: 100, G: 150, B: 255, A: 255},
	)

	percentText := fmt.Sprintf("%.0f%%", v.progress*100)
	if v.totalSize > 0 {
		downloadedMB := float64(v.downloadedSize) / 1048576.0
		totalMB := float64(v.totalSize) / 1048576.0
		percentText = fmt.Sprintf("%.0f%% (%.1fMB/%.1fMB)", v.progress*100, downloadedMB, totalMB)
	}

	percentSurface, err := font.RenderUTF8Blended(percentText, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	if err == nil && percentSurface != nil {
		percentTexture, err := renderer.CreateTextureFromSurface(percentSurface)
		if err == nil {
			textX := dm.progressBarX + (dm.progressBarWidth-percentSurface.W)/2
			textY := progressBarY + (dm.progressBarHeight-percentSurface.H)/2

			percentRect := &sdl.Rect{
				X: textX,
				Y: textY,
				W: percentSurface.W,
				H: percentSurface.H,
			}
			renderer.Copy(percentTexture, nil, percentRect)
			percentTexture.Destroy()
		}
		percentSurface.Free()
	}

	// Only show individual speed for single downloads; use average speed for multiple
	if dm.showSpeed && v.currentSpeed > 0 && len(dm.activeJobs) == 1 {
		speedMBps := v.currentSpeed / 1048576.0
		speedText := fmt.Sprintf("%.2f MB/s", speedMBps)
		speedSurface, err := font.RenderUTF8Blended(speedText, sdl.Color{R: 150, G: 200, B: 255, A: 255})
		if err == nil && speedSurface != nil {
			speedTexture, err := renderer.CreateTextureFromSurface(speedSurface)
			if err == nil {
				speedX := dm.progressBarX + (dm.progressBarWidth-speedSurface.W)/2
				speedY := progressBarY + dm.progressBarHeight + 5 // 5px below the progress bar

				speedRect := &sdl.Rect{
					X: speedX,
					Y: speedY,
					W: speedSurface.W,
					H: speedSurface.H,
				}
				renderer.Copy(speedTexture, nil, speedRect)
				speedTexture.Destroy()
			}
			speedSurface.Free()
		}
	}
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
