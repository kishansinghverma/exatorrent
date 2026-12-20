package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/anacrolix/torrent/metainfo"
)

const (
	defaultFileJumpAPIBase     = "https://filejump.com"
	defaultFileJumpRootFolder  = "ExaTorrent"
	defaultFileJumpConcurrency = 4
	maxFileJumpPartRetries     = 3
)

type SyncJob struct {
	Key        string `json:"key"`
	Infohash   string `json:"infohash"`
	Path       string `json:"path"`
	Filename   string `json:"filename"`
	State      string `json:"state"`
	BytesSent  int64  `json:"bytessent"`
	TotalBytes int64  `json:"totalbytes"`
	SpeedBps   int64  `json:"speedbps"`
	PartsDone  int    `json:"partsdone"`
	TotalParts int    `json:"totalparts"`
	Error      string `json:"error,omitempty"`
	UpdatedAt  int64  `json:"updatedat"`
}

type syncJobRecord struct {
	username  string
	promoting bool
	job       SyncJob
	bytesSent atomic.Int64
	partsDone atomic.Int32
	cancel    context.CancelFunc
}

type fileJumpClient struct {
	apiBase    string
	token      string
	httpClient *http.Client
	s3Client   *http.Client

	folderMu    sync.Mutex
	folderCache map[string]int64
}

type fileJumpFolder struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type fileJumpFile struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type fileJumpPagination struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
}

type fileJumpEnvelope struct {
	Success    bool                `json:"success"`
	Data       json.RawMessage     `json:"data"`
	Folder     *fileJumpFolder     `json:"folder,omitempty"`
	Message    string              `json:"message,omitempty"`
	Pagination *fileJumpPagination `json:"pagination,omitempty"`
}

type fileJumpTokenResp struct {
	Token       string `json:"token"`
	MaxFileSize int64  `json:"max_file_size"`
}

type fileJumpInitResp struct {
	Success    bool   `json:"success"`
	Mode       string `json:"mode"`
	UploadID   string `json:"upload_id"`
	PartSize   int64  `json:"part_size"`
	TotalParts int    `json:"total_parts"`
}

type fileJumpPartURLResp struct {
	PartNumber int    `json:"part_number"`
	Success    bool   `json:"success"`
	URL        string `json:"url"`
}

type fileJumpCompletedPart struct {
	PartNumber int    `json:"part_number"`
	ETag       string `json:"etag"`
}

type fileJumpHTTPStatusError struct {
	StatusCode int
	Message    string
}

func (e *fileJumpHTTPStatusError) Error() string { return e.Message }

// SyncManager tracks active and completed FileJump upload jobs for torrent files.
type SyncManager struct {
	mu      sync.RWMutex
	jobs    map[string]*syncJobRecord
	apiBase string
	ticker  sync.Mutex
	ticking bool
}

var FileJumpSync = NewSyncManager(defaultFileJumpAPIBase)

// NewSyncManager constructs a SyncManager targeting the provided FileJump API base URL.
func NewSyncManager(apiBase string) *SyncManager {
	return &SyncManager{
		jobs:    make(map[string]*syncJobRecord),
		apiBase: strings.TrimRight(apiBase, "/"),
	}
}

func syncJobKey(infohash string, filePath string) string { return infohash + "|" + filePath }

func fileJumpTokenFromEnv() string { return strings.TrimSpace(os.Getenv("FILEJUMP_TOKEN")) }

// StartFileSync starts a background FileJump fast upload for a torrent file,
// or queues it to start automatically once the file finishes downloading.
func (m *SyncManager) StartFileSync(username string, ih metainfo.Hash, filePath string) error {
	cleanPath, err := normalizeRelativeTorrentPath(filePath)
	if err != nil {
		return err
	}
	if fileJumpTokenFromEnv() == "" {
		return errors.New("FILEJUMP_TOKEN is not configured")
	}
	if Engine.Torc != nil {
		if t, ok := Engine.Torc.Torrent(ih); ok && t != nil && t.Info() != nil {
			for _, f := range t.Files() {
				if f != nil && f.Path() == cleanPath && f.BytesCompleted() < f.Length() {
					m.queueWaitingJob(username, ih, cleanPath, filepath.Base(cleanPath), f.Length())
					listenForCompletion(t)
					return nil
				}
			}
		}
	}
	return m.startTargets(username, ih, []string{cleanPath}, false)
}

// StartTorrentSync starts background FileJump fast uploads for a completed torrent,
// or queues a waiting job to start automatically once the torrent finishes downloading.
func (m *SyncManager) StartTorrentSync(username string, ih metainfo.Hash) error {
	if fileJumpTokenFromEnv() == "" {
		return errors.New("FILEJUMP_TOKEN is not configured")
	}
	if Engine.Torc != nil {
		if t, ok := Engine.Torc.Torrent(ih); ok && t != nil && (t.Info() == nil || t.BytesMissing() > 0) {
			name := t.Name()
			if name == "" {
				name = ih.HexString()
			}
			var total int64
			if t.Info() != nil {
				total = t.Length()
			}
			m.queueWaitingJob(username, ih, "", name, total)
			if t.Info() != nil {
				listenForCompletion(t)
			}
			return nil
		}
	}
	targets, err := collectCompletedTorrentFiles(ih)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return errors.New("no completed files ready to sync")
	}
	return m.startTargets(username, ih, targets, true)
}

func (m *SyncManager) queueWaitingJob(username string, ih metainfo.Hash, relPath string, filename string, totalBytes int64) {
	ihHex := ih.HexString()
	key := syncJobKey(ihHex, relPath)

	m.mu.Lock()
	if existing, ok := m.jobs[key]; ok && (existing.job.State == "waiting" || existing.job.State == "queued" || existing.job.State == "uploading") {
		m.mu.Unlock()
		return
	}
	m.jobs[key] = &syncJobRecord{
		username: username,
		job: SyncJob{
			Key:        key,
			Infohash:   ihHex,
			Path:       relPath,
			Filename:   filename,
			State:      "waiting",
			TotalBytes: totalBytes,
			UpdatedAt:  time.Now().UnixMilli(),
		},
	}
	m.mu.Unlock()

	m.ensureTicker()
	m.broadcastSnapshot()
}

// IsWaiting reports whether the job for infohash/filePath is waiting for download completion.
func (m *SyncManager) IsWaiting(ih metainfo.Hash, filePath string) bool {
	relPath := ""
	if filePath != "" {
		clean, err := normalizeRelativeTorrentPath(filePath)
		if err != nil {
			return false
		}
		relPath = clean
	}
	key := syncJobKey(ih.HexString(), relPath)
	m.mu.RLock()
	rec, ok := m.jobs[key]
	waiting := ok && rec.job.State == "waiting"
	m.mu.RUnlock()
	return waiting
}

// HasWaitingJobs reports whether any FileJump upload jobs for infohash are waiting on download completion.
func (m *SyncManager) HasWaitingJobs(ih metainfo.Hash) bool {
	ihHex := ih.HexString()
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, rec := range m.jobs {
		if rec.job.Infohash == ihHex && rec.job.State == "waiting" {
			return true
		}
	}
	return false
}

// OnTorrentComplete promotes any waiting FileJump upload jobs belonging to infohash.
func (m *SyncManager) OnTorrentComplete(ih metainfo.Hash) {
	ihHex := ih.HexString()
	m.mu.RLock()
	var ready []struct {
		username string
		path     string
	}
	for _, rec := range m.jobs {
		if rec.job.Infohash == ihHex && rec.job.State == "waiting" {
			ready = append(ready, struct {
				username string
				path     string
			}{username: rec.username, path: rec.job.Path})
		}
	}
	m.mu.RUnlock()
	for _, item := range ready {
		m.promoteWaitingJob(ih, item.username, item.path)
	}
}

func (m *SyncManager) promoteWaitingJob(ih metainfo.Hash, username string, relPath string) {
	ihHex := ih.HexString()
	key := syncJobKey(ihHex, relPath)

	m.mu.Lock()
	rec, ok := m.jobs[key]
	if !ok || rec.job.State != "waiting" || rec.promoting {
		m.mu.Unlock()
		return
	}
	rec.promoting = true
	if relPath == "" {
		delete(m.jobs, key)
	}
	m.mu.Unlock()

	var err error
	if relPath == "" {
		err = m.StartTorrentSync(username, ih)
	} else {
		err = m.startTargets(username, ih, []string{relPath}, false)
	}
	if err != nil {
		m.mu.Lock()
		if cur, exists := m.jobs[key]; exists && cur == rec {
			cur.promoting = false
		}
		m.mu.Unlock()
		sendSyncToast(username, ihHex, "error", fmt.Sprintf("Queued FileJump upload failed to start: %v", err))
		m.broadcastSnapshot()
	}
}

func (m *SyncManager) startTargets(username string, ih metainfo.Hash, targets []string, torrentBatch bool) error {
	token := fileJumpTokenFromEnv()
	if token == "" {
		return errors.New("FILEJUMP_TOKEN is not configured")
	}

	type resolvedItem struct {
		relPath string
		absPath string
		size    int64
		mtimeMs int64
	}
	type syncTask struct {
		rec  *syncJobRecord
		item resolvedItem
		ctx  context.Context
	}

	ihHex := ih.HexString()
	resolved := make([]resolvedItem, 0, len(targets))

	for _, rel := range targets {
		absPath, info, err := resolveCompletedTorrentFile(ihHex, rel)
		if err != nil {
			return err
		}
		resolved = append(resolved, resolvedItem{
			relPath: rel,
			absPath: absPath,
			size:    info.Size(),
			mtimeMs: info.ModTime().UnixMilli(),
		})
	}

	baseCtx := Engine.backgroundCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}

	tasks := make([]syncTask, 0, len(resolved))
	m.mu.Lock()
	for _, item := range resolved {
		key := syncJobKey(ihHex, item.relPath)
		if existing, ok := m.jobs[key]; ok {
			if existing.job.State == "queued" || existing.job.State == "uploading" {
				if !torrentBatch {
					m.mu.Unlock()
					return fmt.Errorf("%s is already syncing", filepath.Base(item.relPath))
				}
				continue
			}
			if torrentBatch && existing.job.State == "completed" && existing.job.TotalBytes == item.size {
				continue
			}
		}
		ctx, cancel := context.WithCancel(baseCtx)
		rec := &syncJobRecord{
			username: username,
			cancel:   cancel,
			job: SyncJob{
				Key:        key,
				Infohash:   ihHex,
				Path:       item.relPath,
				Filename:   filepath.Base(item.relPath),
				State:      "queued",
				TotalBytes: item.size,
				UpdatedAt:  time.Now().UnixMilli(),
			},
		}
		m.jobs[key] = rec
		tasks = append(tasks, syncTask{rec: rec, item: item, ctx: ctx})
	}
	m.mu.Unlock()

	if len(tasks) == 0 {
		return errors.New("all completed files are already synced or syncing")
	}

	m.ensureTicker()
	m.broadcastSnapshot()

	client := newFileJumpClient(m.apiBase, token)
	goEngineTask(func() {
		startedAt := time.Now()
		var totalUploaded int64
		var batchErr error
		completedCount := 0
		skippedCount := 0

		for _, task := range tasks {
			rec := task.rec
			if err := task.ctx.Err(); err != nil {
				m.finishJob(rec, "canceled", 0, "sync canceled")
				rec.cancel()
				continue
			}

			fileStart := time.Now()
			skipped, err := m.runSingleFileSync(task.ctx, client, rec, task.item.absPath, task.item.size, task.item.mtimeMs)
			rec.cancel()

			if err != nil {
				if errors.Is(err, context.Canceled) {
					m.finishJob(rec, "canceled", 0, "sync canceled")
				} else {
					m.finishJob(rec, "error", 0, err.Error())
					if !torrentBatch {
						sendSyncToast(username, ihHex, "error", fmt.Sprintf("FileJump sync failed for %s: %v", rec.job.Filename, err))
					} else if batchErr == nil {
						batchErr = err
					}
				}
				continue
			}

			if skipped {
				m.finishJob(rec, "completed", 0, "")
				skippedCount++
				if !torrentBatch {
					sendSyncToast(username, ihHex, "success", fmt.Sprintf("%s is already on FileJump (skipped)", rec.job.Filename))
				}
				continue
			}

			elapsed := time.Since(fileStart).Seconds()
			if elapsed <= 0 {
				elapsed = 0.001
			}
			avgSpeed := int64(float64(task.item.size) / elapsed)
			m.finishJob(rec, "completed", avgSpeed, "")
			totalUploaded += task.item.size
			completedCount++

			if !torrentBatch {
				sendSyncToast(username, ihHex, "success", fmt.Sprintf("Synced %s to FileJump (avg %.2f MB/s)", rec.job.Filename, float64(avgSpeed)/1e6))
			}
		}

		if torrentBatch {
			if batchErr != nil {
				sendSyncToast(username, ihHex, "error", fmt.Sprintf("FileJump sync completed %d/%d file(s); error: %v", completedCount, len(tasks), batchErr))
			} else if completedCount > 0 {
				elapsed := time.Since(startedAt).Seconds()
				if elapsed <= 0 {
					elapsed = 0.001
				}
				avgMBs := float64(totalUploaded) / 1e6 / elapsed
				if skippedCount > 0 {
					sendSyncToast(username, ihHex, "success", fmt.Sprintf("Synced %d file(s) to FileJump, skipped %d already synced (avg %.2f MB/s)", completedCount, skippedCount, avgMBs))
				} else {
					sendSyncToast(username, ihHex, "success", fmt.Sprintf("Synced %d file(s) to FileJump (avg %.2f MB/s)", completedCount, avgMBs))
				}
			} else if skippedCount > 0 {
				sendSyncToast(username, ihHex, "success", fmt.Sprintf("%d file(s) already on FileJump (skipped)", skippedCount))
			}
		}
		m.broadcastSnapshot()
	})
	return nil
}

// CancelSync cancels an active or waiting FileJump upload for the specified file (or all files of infohash when filePath is empty).
func (m *SyncManager) CancelSync(ih metainfo.Hash, filePath string) bool {
	ihHex := ih.HexString()
	m.mu.Lock()
	var cancels []context.CancelFunc
	canceledWaiting := false
	now := time.Now().UnixMilli()
	for _, rec := range m.jobs {
		if rec.job.Infohash != ihHex {
			continue
		}
		if filePath != "" && rec.job.Path != filePath {
			continue
		}
		if rec.job.State == "waiting" {
			rec.job.State = "canceled"
			rec.job.SpeedBps = 0
			rec.job.Error = "sync canceled"
			rec.job.UpdatedAt = now
			canceledWaiting = true
			continue
		}
		if rec.job.State == "queued" || rec.job.State == "uploading" {
			if rec.cancel != nil {
				cancels = append(cancels, rec.cancel)
			}
		}
	}
	m.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
	if canceledWaiting {
		m.broadcastSnapshot()
	}
	return len(cancels) > 0 || canceledWaiting
}

// SnapshotForUser returns sync jobs visible to the requesting user.
func (m *SyncManager) SnapshotForUser(username string, isAdmin bool) []SyncJob {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]SyncJob, 0, len(m.jobs))
	for _, rec := range m.jobs {
		if !canUserViewInfohash(username, isAdmin, rec.job.Infohash) {
			continue
		}
		jobCopy := rec.job
		if jobCopy.State == "uploading" {
			jobCopy.BytesSent = rec.bytesSent.Load()
			jobCopy.PartsDone = int(rec.partsDone.Load())
		}
		out = append(out, jobCopy)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func (m *SyncManager) runSingleFileSync(ctx context.Context, client *fileJumpClient, rec *syncJobRecord, absPath string, fileSize int64, mtimeMs int64) (bool, error) {
	folderSegments := buildFileJumpFolderSegments(rec.job.Path)
	folderID, err := client.ensureFolderPath(ctx, folderSegments)
	if err != nil {
		return false, err
	}

	exists, err := client.findExistingFile(ctx, folderID, filepath.Base(absPath), fileSize)
	if err != nil {
		return false, err
	}
	if exists {
		return true, nil
	}

	m.mu.Lock()
	rec.job.State = "uploading"
	rec.job.UpdatedAt = time.Now().UnixMilli()
	m.mu.Unlock()
	m.broadcastSnapshot()

	return false, client.uploadFile(ctx, absPath, fileSize, mtimeMs, folderID, func(totalParts int) {
		m.mu.Lock()
		rec.job.TotalParts = totalParts
		m.mu.Unlock()
	}, func(delta int64) {
		rec.bytesSent.Add(delta)
	}, func() {
		rec.partsDone.Add(1)
	})
}

func (m *SyncManager) finishJob(rec *syncJobRecord, state string, speedBps int64, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if state == "completed" {
		rec.bytesSent.Store(rec.job.TotalBytes)
		rec.job.BytesSent = rec.job.TotalBytes
		rec.job.PartsDone = rec.job.TotalParts
	} else {
		rec.job.BytesSent = rec.bytesSent.Load()
		rec.job.PartsDone = int(rec.partsDone.Load())
	}
	rec.job.State = state
	rec.job.SpeedBps = speedBps
	rec.job.Error = errMsg
	rec.job.UpdatedAt = time.Now().UnixMilli()
}

func (m *SyncManager) ensureTicker() {
	m.ticker.Lock()
	if m.ticking {
		m.ticker.Unlock()
		return
	}
	m.ticking = true
	m.ticker.Unlock()

	goEngineTask(func() {
		defer func() {
			m.ticker.Lock()
			m.ticking = false
			m.ticker.Unlock()
		}()

		type sample struct {
			bytes int64
			at    time.Time
		}
		samples := make(map[string]sample)
		lastWaitCheck := time.Time{}
		tick := time.NewTicker(750 * time.Millisecond)
		defer tick.Stop()

		ctx := Engine.backgroundCtx
		if ctx == nil {
			ctx = context.Background()
		}

		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				now := time.Now()
				active := false
				checkWaiting := now.Sub(lastWaitCheck) >= 1500*time.Millisecond
				if checkWaiting {
					lastWaitCheck = now
				}
				var waitingItems []struct {
					infohash string
					username string
					path     string
				}

				m.mu.Lock()
				for key, rec := range m.jobs {
					if rec.job.State == "waiting" {
						active = true
						if checkWaiting {
							waitingItems = append(waitingItems, struct {
								infohash string
								username string
								path     string
							}{infohash: rec.job.Infohash, username: rec.username, path: rec.job.Path})
						}
						continue
					}
					if rec.job.State != "uploading" && rec.job.State != "queued" {
						delete(samples, key)
						continue
					}
					active = true
					curBytes := rec.bytesSent.Load()
					rec.job.BytesSent = curBytes
					rec.job.PartsDone = int(rec.partsDone.Load())
					rec.job.UpdatedAt = now.UnixMilli()

					prev, ok := samples[key]
					if !ok {
						samples[key] = sample{bytes: curBytes, at: now}
						continue
					}
					dt := now.Sub(prev.at).Seconds()
					if dt >= 1.5 {
						delta := curBytes - prev.bytes
						if delta < 0 {
							delta = 0
						}
						rec.job.SpeedBps = int64(float64(delta) / dt)
						samples[key] = sample{bytes: curBytes, at: now}
					}
				}
				m.mu.Unlock()

				for _, item := range waitingItems {
					ih, err := MetafromHex(item.infohash)
					if err != nil {
						continue
					}
					if item.path == "" {
						if Engine.Torc != nil {
							if t, ok := Engine.Torc.Torrent(ih); ok && t != nil && t.Info() != nil && t.BytesMissing() == 0 {
								goEngineTask(func() { m.promoteWaitingJob(ih, item.username, "") })
							}
						}
					} else if _, _, err := resolveCompletedTorrentFile(item.infohash, item.path); err == nil {
						goEngineTask(func() { m.promoteWaitingJob(ih, item.username, item.path) })
					}
				}

				m.broadcastSnapshot()
				if !active {
					return
				}
			}
		}
	})
}

func (m *SyncManager) broadcastSnapshot() {
	MainHub.BroadcastSync(func(uc *UserConn) []byte {
		jobs := m.SnapshotForUser(uc.Username, uc.IsAdmin)
		payload, err := json.Marshal(DataMsg{Type: "syncstatus", Data: jobs})
		if err != nil {
			return nil
		}
		return payload
	})
}

func sendSyncToast(username string, infohash string, state string, msg string) {
	MainHub.BroadcastSync(func(uc *UserConn) []byte {
		if username != "" && uc.Username != username && !uc.IsAdmin {
			return nil
		}
		if !canUserViewInfohash(uc.Username, uc.IsAdmin, infohash) {
			return nil
		}
		payload, err := json.Marshal(Resp{Type: "resp", State: state, Infohash: infohash, Msg: msg})
		if err != nil {
			return nil
		}
		return payload
	})
}

func canUserViewInfohash(username string, isAdmin bool, infohash string) bool {
	if isAdmin {
		return true
	}
	if Engine.LsDb != nil && Engine.LsDb.IsLocked(infohash) {
		return Engine.TUDb != nil && Engine.TUDb.HasUser(username, infohash)
	}
	return Engine.TUDb == nil || Engine.TUDb.HasUser(username, infohash)
}

func normalizeRelativeTorrentPath(raw string) (string, error) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(filepath.ToSlash(raw), "/"))
	if trimmed == "" || trimmed == "." {
		return "", errors.New("invalid file path")
	}
	parts := strings.Split(trimmed, "/")
	for _, seg := range parts {
		if seg == "" || seg == "." || seg == ".." || strings.Contains(seg, `\`) {
			return "", errors.New("invalid file path segment")
		}
	}
	return strings.Join(parts, "/"), nil
}

func resolveCompletedTorrentFile(infohash string, relSlashPath string) (string, os.FileInfo, error) {
	baseDir := filepath.Join(Dirconfig.TrntDir, infohash)
	absPath := filepath.Join(baseDir, filepath.FromSlash(relSlashPath))
	relCheck, err := filepath.Rel(baseDir, absPath)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) {
		return "", nil, errors.New("invalid torrent file path")
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return "", nil, err
	}
	if !info.Mode().IsRegular() {
		return "", nil, errors.New("not a regular file")
	}

	if ih, err := MetafromHex(infohash); err == nil && Engine.Torc != nil {
		if t, ok := Engine.Torc.Torrent(ih); ok && t != nil && t.Info() != nil {
			for _, f := range t.Files() {
				if f != nil && f.Path() == relSlashPath && f.BytesCompleted() < f.Length() {
					return "", nil, fmt.Errorf("%s is not fully downloaded yet", filepath.Base(relSlashPath))
				}
			}
		}
	}
	return absPath, info, nil
}

func collectCompletedTorrentFiles(ih metainfo.Hash) ([]string, error) {
	ihHex := ih.HexString()
	if Engine.Torc != nil {
		if t, ok := Engine.Torc.Torrent(ih); ok && t != nil && t.Info() != nil {
			var paths []string
			for _, f := range t.Files() {
				if f != nil && f.Length() >= 0 && f.BytesCompleted() >= f.Length() {
					paths = append(paths, f.Path())
				}
			}
			return paths, nil
		}
	}

	baseDir := filepath.Join(Dirconfig.TrntDir, ihHex)
	var paths []string
	err := filepath.WalkDir(baseDir, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(baseDir, p)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	return paths, err
}

func buildFileJumpFolderSegments(relSlashPath string) []string {
	segments := []string{defaultFileJumpRootFolder}
	dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(relSlashPath)))
	if dir == "." || dir == "" || dir == "/" {
		return segments
	}
	for _, seg := range strings.Split(dir, "/") {
		if seg != "" && seg != "." {
			segments = append(segments, seg)
		}
	}
	return segments
}

func newFileJumpClient(apiBase string, token string) *fileJumpClient {
	return &fileJumpClient{
		apiBase:     strings.TrimRight(apiBase, "/"),
		token:       token,
		httpClient:  &http.Client{Timeout: 60 * time.Second},
		s3Client:    &http.Client{Timeout: 30 * time.Minute},
		folderCache: make(map[string]int64),
	}
}

func (c *fileJumpClient) ensureFolderPath(ctx context.Context, segments []string) (int64, error) {
	c.folderMu.Lock()
	defer c.folderMu.Unlock()

	var parentID int64
	for _, name := range segments {
		cacheKey := strconv.FormatInt(parentID, 10) + "/" + name
		if cachedID, ok := c.folderCache[cacheKey]; ok {
			parentID = cachedID
			continue
		}

		folders, err := c.listFolders(ctx, parentID)
		if err != nil {
			return 0, err
		}
		var foundID int64
		for _, f := range folders {
			if f.Name == name {
				foundID = f.ID
				break
			}
		}
		if foundID == 0 {
			createdID, err := c.createFolder(ctx, name, parentID)
			if err != nil {
				return 0, err
			}
			foundID = createdID
		}
		c.folderCache[cacheKey] = foundID
		parentID = foundID
	}
	return parentID, nil
}

func (c *fileJumpClient) listFolders(ctx context.Context, parentID int64) ([]fileJumpFolder, error) {
	var all []fileJumpFolder
	page := 1
	for {
		q := url.Values{}
		q.Set("per_page", "100")
		q.Set("page", strconv.Itoa(page))
		if parentID > 0 {
			q.Set("parent_id", strconv.FormatInt(parentID, 10))
		}
		raw, err := c.doJSON(ctx, http.MethodGet, "/api/folders?"+q.Encode(), nil, "")
		if err != nil {
			return nil, fmt.Errorf("list FileJump folders: %w", err)
		}
		var env fileJumpEnvelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, fmt.Errorf("decode FileJump folders: %w", err)
		}
		var batch []fileJumpFolder
		if len(env.Data) > 0 && string(env.Data) != "null" {
			if err := json.Unmarshal(env.Data, &batch); err != nil {
				return nil, fmt.Errorf("decode FileJump folder batch: %w", err)
			}
		}
		all = append(all, batch...)
		if env.Pagination == nil || env.Pagination.CurrentPage >= env.Pagination.LastPage {
			break
		}
		page++
	}
	return all, nil
}

func (c *fileJumpClient) findExistingFile(ctx context.Context, folderID int64, fileName string, fileSize int64) (bool, error) {
	files, err := c.listFiles(ctx, folderID)
	if err != nil {
		return false, err
	}
	for _, f := range files {
		if f.Name == fileName && f.Size == fileSize {
			return true, nil
		}
	}
	return false, nil
}

func (c *fileJumpClient) listFiles(ctx context.Context, folderID int64) ([]fileJumpFile, error) {
	var all []fileJumpFile
	page := 1
	for {
		q := url.Values{}
		q.Set("per_page", "100")
		q.Set("page", strconv.Itoa(page))
		if folderID > 0 {
			q.Set("folder_id", strconv.FormatInt(folderID, 10))
		}
		raw, err := c.doJSON(ctx, http.MethodGet, "/api/files?"+q.Encode(), nil, "")
		if err != nil {
			return nil, fmt.Errorf("list FileJump files: %w", err)
		}
		var env fileJumpEnvelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, fmt.Errorf("decode FileJump files: %w", err)
		}
		var batch []fileJumpFile
		if len(env.Data) > 0 && string(env.Data) != "null" {
			if err := json.Unmarshal(env.Data, &batch); err != nil {
				return nil, fmt.Errorf("decode FileJump file batch: %w", err)
			}
		}
		all = append(all, batch...)
		if env.Pagination == nil || env.Pagination.CurrentPage >= env.Pagination.LastPage {
			break
		}
		page++
	}
	return all, nil
}

func (c *fileJumpClient) createFolder(ctx context.Context, name string, parentID int64) (int64, error) {
	var parentPtr *int64
	if parentID > 0 {
		parentPtr = &parentID
	}
	raw, err := c.doJSON(ctx, http.MethodPost, "/api/folders", map[string]any{
		"name":      name,
		"parent_id": parentPtr,
	}, "")
	if err != nil {
		return 0, fmt.Errorf("create FileJump folder %q: %w", name, err)
	}

	var env fileJumpEnvelope
	if err := json.Unmarshal(raw, &env); err == nil {
		if env.Folder != nil && env.Folder.ID > 0 {
			return env.Folder.ID, nil
		}
		var f fileJumpFolder
		if len(env.Data) > 0 && json.Unmarshal(env.Data, &f) == nil && f.ID > 0 {
			return f.ID, nil
		}
	}

	folders, listErr := c.listFolders(ctx, parentID)
	if listErr == nil {
		for _, f := range folders {
			if f.Name == name {
				return f.ID, nil
			}
		}
	}
	return 0, fmt.Errorf("could not resolve ID for created folder %q", name)
}

func (c *fileJumpClient) uploadFile(
	ctx context.Context,
	absPath string,
	fileSize int64,
	mtimeMs int64,
	folderID int64,
	onInit func(totalParts int),
	onBytesDelta func(delta int64),
	onPartDone func(),
) error {
	fileName := filepath.Base(absPath)
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(fileName)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	jwt, maxSize, err := c.fetchUploadToken(ctx, folderID)
	if err != nil {
		return err
	}
	if maxSize > 0 && fileSize > maxSize {
		return fmt.Errorf("file size %d exceeds FileJump max_file_size %d", fileSize, maxSize)
	}

	initRaw, err := c.doJSON(ctx, http.MethodPost, "/api/upload/direct/init", map[string]any{
		"name":          fileName,
		"size":          fileSize,
		"content_type":  contentType,
		"folder_id":     folderID,
		"workspace_id":  0,
		"last_modified": mtimeMs,
	}, jwt)
	if err != nil {
		return fmt.Errorf("direct init failed: %w", err)
	}

	var initResp fileJumpInitResp
	if err := json.Unmarshal(initRaw, &initResp); err != nil {
		return fmt.Errorf("decode direct init: %w", err)
	}
	if !initResp.Success || initResp.UploadID == "" || initResp.PartSize <= 0 || initResp.TotalParts <= 0 {
		return c.uploadFallbackSinglePost(ctx, absPath, fileSize, folderID, onInit, onBytesDelta, onPartDone)
	}
	onInit(initResp.TotalParts)

	fileHandle, err := os.Open(absPath)
	if err != nil {
		return err
	}
	defer fileHandle.Close()

	completed := make([]fileJumpCompletedPart, initResp.TotalParts)
	nextPart := atomic.Int32{}
	workerCount := min(defaultFileJumpConcurrency, initResp.TotalParts)

	uploadCtx, cancelUpload := context.WithCancel(ctx)
	defer cancelUpload()

	var errOnce sync.Once
	var firstErr error
	var wg sync.WaitGroup

	for range workerCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				partNum := int(nextPart.Add(1))
				if partNum > initResp.TotalParts || uploadCtx.Err() != nil {
					return
				}
				etag, partErr := c.uploadSinglePart(uploadCtx, fileHandle, fileSize, initResp.UploadID, initResp.PartSize, partNum, jwt, onBytesDelta)
				if partErr != nil {
					errOnce.Do(func() {
						firstErr = partErr
						cancelUpload()
					})
					return
				}
				completed[partNum-1] = fileJumpCompletedPart{PartNumber: partNum, ETag: etag}
				onPartDone()
			}
		}()
	}
	wg.Wait()

	if firstErr != nil {
		return firstErr
	}

	if _, err := c.doJSON(ctx, http.MethodPost, "/api/upload/direct/complete", map[string]any{
		"upload_id": initResp.UploadID,
		"parts":     completed,
	}, jwt); err != nil {
		return fmt.Errorf("direct complete failed: %w", err)
	}
	return nil
}

func (c *fileJumpClient) fetchUploadToken(ctx context.Context, folderID int64) (string, int64, error) {
	var folderPtr *int64
	if folderID > 0 {
		folderPtr = &folderID
	}
	raw, err := c.doJSON(ctx, http.MethodPost, "/api/go-upload/token", map[string]any{
		"folder_id":    folderPtr,
		"workspace_id": nil,
	}, "")
	if err != nil {
		var statusErr *fileJumpHTTPStatusError
		if errors.As(err, &statusErr) && (statusErr.StatusCode == http.StatusUnauthorized || statusErr.StatusCode == http.StatusForbidden || statusErr.StatusCode == 419) {
			return c.token, 0, nil
		}
		return "", 0, fmt.Errorf("fetch go-upload token failed: %w", err)
	}
	var resp fileJumpTokenResp
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Token == "" {
		return c.token, 0, nil
	}
	return resp.Token, resp.MaxFileSize, nil
}

func (c *fileJumpClient) uploadSinglePart(
	ctx context.Context,
	fileHandle *os.File,
	fileSize int64,
	uploadID string,
	partSize int64,
	partNumber int,
	jwt string,
	onBytesDelta func(delta int64),
) (string, error) {
	offset := int64(partNumber-1) * partSize
	chunkLen := min(partSize, fileSize-offset)

	var lastErr error
	for attempt := 1; attempt <= maxFileJumpPartRetries; attempt++ {
		partURL, err := c.fetchPartURL(ctx, uploadID, partNumber, jwt)
		if err == nil {
			var etag string
			etag, err = c.putSectionToPresignedURL(ctx, partURL, fileHandle, offset, chunkLen, onBytesDelta)
			if err == nil {
				return etag, nil
			}
		}
		lastErr = err
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if attempt < maxFileJumpPartRetries {
			timer := time.NewTimer(time.Duration(attempt) * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return "", ctx.Err()
			case <-timer.C:
			}
		}
	}
	return "", fmt.Errorf("part %d failed after %d attempts: %w", partNumber, maxFileJumpPartRetries, lastErr)
}

func (c *fileJumpClient) fetchPartURL(ctx context.Context, uploadID string, partNumber int, jwt string) (string, error) {
	raw, err := c.doJSON(ctx, http.MethodPost, "/api/upload/direct/part-url", map[string]any{
		"upload_id":   uploadID,
		"part_number": partNumber,
	}, jwt)
	if err != nil {
		return "", err
	}
	var resp fileJumpPartURLResp
	if err := json.Unmarshal(raw, &resp); err != nil || resp.URL == "" {
		return "", fmt.Errorf("missing presigned url for part %d", partNumber)
	}
	return resp.URL, nil
}

func (c *fileJumpClient) putSectionToPresignedURL(
	ctx context.Context,
	presignedURL string,
	fileHandle *os.File,
	offset int64,
	chunkLen int64,
	onBytesDelta func(delta int64),
) (string, error) {
	sr := io.NewSectionReader(fileHandle, offset, chunkLen)
	cr := &progressReader{r: sr, onDelta: onBytesDelta}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, presignedURL, cr)
	if err != nil {
		return "", err
	}
	req.ContentLength = chunkLen

	resp, err := c.s3Client.Do(req)
	if err != nil {
		cr.rollback()
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		cr.rollback()
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return "", fmt.Errorf("S3 PUT failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	etag := resp.Header.Get("ETag")
	if etag == "" {
		cr.rollback()
		return "", errors.New("S3 PUT succeeded without ETag header")
	}
	return etag, nil
}

func (c *fileJumpClient) uploadFallbackSinglePost(
	ctx context.Context,
	absPath string,
	fileSize int64,
	folderID int64,
	onInit func(totalParts int),
	onBytesDelta func(delta int64),
	onPartDone func(),
) error {
	onInit(1)
	f, err := os.Open(absPath)
	if err != nil {
		return err
	}
	defer f.Close()

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	cr := &progressReader{r: f, onDelta: onBytesDelta}

	go func() {
		var writeErr error
		defer func() {
			_ = mw.Close()
			_ = pw.CloseWithError(writeErr)
		}()
		if folderID > 0 {
			if writeErr = mw.WriteField("folder_id", strconv.FormatInt(folderID, 10)); writeErr != nil {
				return
			}
		}
		part, err := mw.CreateFormFile("file", filepath.Base(absPath))
		if err != nil {
			writeErr = err
			return
		}
		_, writeErr = io.Copy(part, cr)
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiBase+"/api/files/upload", pr)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Accept", "application/json")

	resp, err := c.s3Client.Do(req)
	if err != nil {
		cr.rollback()
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		cr.rollback()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("fallback upload failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	_ = fileSize
	onPartDone()
	return nil
}

func (c *fileJumpClient) doJSON(ctx context.Context, method string, pathname string, payload any, bearerOverride string) ([]byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.apiBase+pathname, bodyReader)
	if err != nil {
		return nil, err
	}
	token := bearerOverride
	if token == "" {
		token = c.token
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := strings.TrimSpace(string(raw))
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return nil, &fileJumpHTTPStatusError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("%s %s failed (%d): %s", method, pathname, resp.StatusCode, snippet),
		}
	}
	return raw, nil
}

type progressReader struct {
	r       io.Reader
	sent    int64
	onDelta func(int64)
}

func (p *progressReader) Read(buf []byte) (int, error) {
	n, err := p.r.Read(buf)
	if n > 0 {
		p.sent += int64(n)
		if p.onDelta != nil {
			p.onDelta(int64(n))
		}
	}
	return n, err
}

func (p *progressReader) rollback() {
	if p.sent > 0 && p.onDelta != nil {
		p.onDelta(-p.sent)
		p.sent = 0
	}
}
