package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anacrolix/torrent/metainfo"
)

func TestNormalizeRelativeTorrentPath(t *testing.T) {
	if got, err := normalizeRelativeTorrentPath("/Show/Season 1/ep01.mkv"); err != nil || got != "Show/Season 1/ep01.mkv" {
		t.Fatalf("unexpected normalized path: got=%q err=%v", got, err)
	}
	for _, bad := range []string{"", ".", "../secret", "Show/../../etc/passwd", `a\..\b`} {
		if _, err := normalizeRelativeTorrentPath(bad); err == nil {
			t.Fatalf("expected error for invalid path %q", bad)
		}
	}
}

func TestBuildFileJumpFolderSegments(t *testing.T) {
	single := buildFileJumpFolderSegments("movie.mkv")
	if len(single) != 1 || single[0] != "ExaTorrent" {
		t.Fatalf("expected [ExaTorrent], got %v", single)
	}
	multi := buildFileJumpFolderSegments("Show/Season 1/ep01.mkv")
	want := []string{"ExaTorrent", "Show", "Season 1"}
	if len(multi) != len(want) {
		t.Fatalf("expected %v, got %v", want, multi)
	}
	for i := range want {
		if multi[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, multi)
		}
	}
}

func TestFileJumpFastUploadAndRetry(t *testing.T) {
	t.Setenv("FILEJUMP_TOKEN", "pat_test_secret")

	tmpDir := t.TempDir()
	oldTrntDir := Dirconfig.TrntDir
	Dirconfig.TrntDir = tmpDir
	defer func() { Dirconfig.TrntDir = oldTrntDir }()

	ih := metainfo.NewHashFromHex("0123456789abcdef0123456789abcdef01234567")
	relPath := "Bundle/movie.mkv"
	payload := bytes.Repeat([]byte("ABCDEF0123456789"), 2048) // 32 KiB
	partSize := int64(12 * 1024)                              // 3 parts: 12K + 12K + 8K

	targetFile := filepath.Join(tmpDir, ih.HexString(), filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(targetFile, payload, 0644); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	folders := map[string]int64{}
	var nextFolderID int64 = 100
	uploadedParts := map[int][]byte{}
	var failFirstPartOnce atomic.Bool
	var completePayload struct {
		UploadID string                  `json:"upload_id"`
		Parts    []fileJumpCompletedPart `json:"parts"`
	}

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/folders":
			if r.Header.Get("Authorization") != "Bearer pat_test_secret" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			mu.Lock()
			var list []fileJumpFolder
			parentQ := r.URL.Query().Get("parent_id")
			for key, id := range folders {
				var pID int64
				var name string
				_, _ = fmt.Sscanf(key, "%d/", &pID)
				if idx := bytes.IndexByte([]byte(key), '/'); idx >= 0 {
					name = key[idx+1:]
				}
				if (parentQ == "" && pID == 0) || parentQ == fmt.Sprintf("%d", pID) {
					var pPtr *int64
					if pID > 0 {
						cp := pID
						pPtr = &cp
					}
					list = append(list, fileJumpFolder{ID: id, Name: name, ParentID: pPtr})
				}
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": list})

		case r.Method == http.MethodGet && r.URL.Path == "/api/files":
			if r.Header.Get("Authorization") != "Bearer pat_test_secret" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": []fileJumpFile{}})

		case r.Method == http.MethodPost && r.URL.Path == "/api/folders":
			var req struct {
				Name     string `json:"name"`
				ParentID *int64 `json:"parent_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			var pID int64
			if req.ParentID != nil {
				pID = *req.ParentID
			}
			mu.Lock()
			nextFolderID++
			id := nextFolderID
			folders[fmt.Sprintf("%d/%s", pID, req.Name)] = id
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    fileJumpFolder{ID: id, Name: req.Name, ParentID: req.ParentID},
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/go-upload/token":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"token":         "jwt_ephemeral",
				"max_file_size": 53687091200,
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/upload/direct/init":
			if r.Header.Get("Authorization") != "Bearer jwt_ephemeral" {
				http.Error(w, "bad jwt", http.StatusUnauthorized)
				return
			}
			var req struct {
				Name     string `json:"name"`
				Size     int64  `json:"size"`
				FolderID int64  `json:"folder_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Name != "movie.mkv" || req.Size != int64(len(payload)) || req.FolderID == 0 {
				http.Error(w, "invalid init payload", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success":     true,
				"mode":        "multipart",
				"upload_id":   "up-123",
				"part_size":   partSize,
				"total_parts": 3,
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/upload/direct/part-url":
			var req struct {
				UploadID   string `json:"upload_id"`
				PartNumber int    `json:"part_number"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success":     true,
				"part_number": req.PartNumber,
				"url":         fmt.Sprintf("%s/s3/part/%d", server.URL, req.PartNumber),
			})

		case r.Method == http.MethodPut && bytes.HasPrefix([]byte(r.URL.Path), []byte("/s3/part/")):
			if r.Header.Get("Authorization") != "" {
				http.Error(w, "unexpected auth header on S3", http.StatusBadRequest)
				return
			}
			var partNum int
			_, _ = fmt.Sscanf(r.URL.Path, "/s3/part/%d", &partNum)
			body, _ := io.ReadAll(r.Body)
			if partNum == 1 && !failFirstPartOnce.Swap(true) {
				http.Error(w, "transient error", http.StatusInternalServerError)
				return
			}
			mu.Lock()
			uploadedParts[partNum] = body
			mu.Unlock()
			w.Header().Set("ETag", fmt.Sprintf(`"etag-%d"`, partNum))
			w.WriteHeader(http.StatusOK)

		case r.Method == http.MethodPost && r.URL.Path == "/api/upload/direct/complete":
			_ = json.NewDecoder(r.Body).Decode(&completePayload)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "status": "completed"})

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	mgr := NewSyncManager(server.URL)
	if err := mgr.StartFileSync("adminuser", ih, relPath); err != nil {
		t.Fatalf("StartFileSync failed: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	var finalJob SyncJob
	for time.Now().Before(deadline) {
		jobs := mgr.SnapshotForUser("adminuser", true)
		if len(jobs) == 1 && (jobs[0].State == "completed" || jobs[0].State == "error") {
			finalJob = jobs[0]
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	if finalJob.State != "completed" {
		t.Fatalf("expected completed job, got %+v", finalJob)
	}
	if finalJob.BytesSent != int64(len(payload)) || finalJob.TotalBytes != int64(len(payload)) {
		t.Fatalf("byte mismatch: sent=%d total=%d want=%d", finalJob.BytesSent, finalJob.TotalBytes, len(payload))
	}
	if finalJob.PartsDone != 3 || finalJob.TotalParts != 3 {
		t.Fatalf("part count mismatch: %+v", finalJob)
	}
	if completePayload.UploadID != "up-123" || len(completePayload.Parts) != 3 {
		t.Fatalf("unexpected complete payload: %+v", completePayload)
	}

	var reassembled bytes.Buffer
	for p := 1; p <= 3; p++ {
		reassembled.Write(uploadedParts[p])
	}
	if !bytes.Equal(reassembled.Bytes(), payload) {
		t.Fatalf("uploaded S3 payload does not match source file")
	}
}

func TestFileJumpSkipsExistingRemoteFile(t *testing.T) {
	t.Setenv("FILEJUMP_TOKEN", "pat_test_secret")

	tmpDir := t.TempDir()
	oldTrntDir := Dirconfig.TrntDir
	Dirconfig.TrntDir = tmpDir
	defer func() { Dirconfig.TrntDir = oldTrntDir }()

	ih := metainfo.NewHashFromHex("abcdef0123456789abcdef0123456789abcdef01")
	relPath := "Bundle/movie.mkv"
	payload := []byte("already-uploaded-content")

	targetFile := filepath.Join(tmpDir, ih.HexString(), filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(targetFile, payload, 0644); err != nil {
		t.Fatal(err)
	}

	var initCalled atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/folders":
			if r.URL.Query().Get("parent_id") == "" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"success": true,
					"data":    []fileJumpFolder{{ID: 10, Name: "ExaTorrent"}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    []fileJumpFolder{{ID: 20, Name: "Bundle"}},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/files":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    []fileJumpFile{{ID: 99, Name: "movie.mkv", Size: int64(len(payload))}},
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/upload/direct/init":
			initCalled.Store(true)
			http.Error(w, "should not upload duplicate", http.StatusConflict)

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	mgr := NewSyncManager(server.URL)
	if err := mgr.StartFileSync("adminuser", ih, relPath); err != nil {
		t.Fatalf("StartFileSync failed: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	var finalJob SyncJob
	for time.Now().Before(deadline) {
		jobs := mgr.SnapshotForUser("adminuser", true)
		if len(jobs) == 1 && (jobs[0].State == "completed" || jobs[0].State == "error") {
			finalJob = jobs[0]
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	if initCalled.Load() {
		t.Fatal("expected upload init to be skipped for existing remote file")
	}
	if finalJob.State != "completed" || finalJob.BytesSent != int64(len(payload)) || finalJob.SpeedBps != 0 {
		t.Fatalf("unexpected final job state: %+v", finalJob)
	}
}

func TestStartFileSyncRequiresToken(t *testing.T) {
	t.Setenv("FILEJUMP_TOKEN", "")
	tmpDir := t.TempDir()
	oldTrntDir := Dirconfig.TrntDir
	Dirconfig.TrntDir = tmpDir
	defer func() { Dirconfig.TrntDir = oldTrntDir }()

	ih := metainfo.NewHashFromHex("0123456789abcdef0123456789abcdef01234567")
	target := filepath.Join(tmpDir, ih.HexString(), "a.mkv")
	_ = os.MkdirAll(filepath.Dir(target), 0755)
	_ = os.WriteFile(target, []byte("x"), 0644)

	mgr := NewSyncManager("https://filejump.com")
	if err := mgr.StartFileSync("adminuser", ih, "a.mkv"); err == nil {
		t.Fatal("expected error when FILEJUMP_TOKEN is missing")
	}
}
