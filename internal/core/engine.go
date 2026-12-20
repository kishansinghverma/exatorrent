package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/varbhat/exatorrent/internal/db"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

type Eng struct {
	Tconfig TorConfig
	Econfig EngConfig

	Torc    *torrent.Client
	Storage storage.ClientImplCloser

	completionMu    sync.Mutex
	shuttingDown    bool
	onCloseMap      map[metainfo.Hash]chan struct{}
	completionWG    sync.WaitGroup
	downloadQueueMu sync.Mutex
	downloadQueue   []metainfo.Hash
	backgroundCtx   context.Context
	routineCancel context.CancelFunc
	routineWG     sync.WaitGroup
	prepareOnce   sync.Once
	prepareErr    error
	recoveryWG    sync.WaitGroup
	taskWG        sync.WaitGroup

	PcDb      db.PcDb
	TorDb     db.TorrentDb
	TrackerDB db.TrackerDb
	FsDb      db.FileStateDb
	LsDb      db.LockStateDb
	UDb       db.UserDb
	TUDb      db.TorrentUserDb
}

func AddfromSpecAsync(User string, spec *torrent.TorrentSpec, dontstart bool, nofsdb bool) {
	goEngineTask(func() {
		AddfromSpec(User, spec, dontstart, nofsdb)
	})
}

func goEngineTask(task func()) {
	Engine.taskWG.Add(1)
	go func() {
		defer Engine.taskWG.Done()
		task()
	}()
}

func BeginShutdown() {
	Engine.completionMu.Lock()
	Engine.shuttingDown = true
	Engine.completionMu.Unlock()
	cancelCompletionListeners()
	MainHub.BeginShutdown()
}

func CloseWebSocketsAndWait() {
	MainHub.CloseSocketsAndWait()
}

func PrepareShutdown() error {
	BeginShutdown()
	Engine.prepareOnce.Do(func() {
		if Engine.routineCancel != nil {
			Engine.routineCancel()
		}
		Engine.routineWG.Wait()
		if Engine.Torc != nil {
			Engine.prepareErr = errors.Join(Engine.Torc.Close()...)
		}
	})
	return Engine.prepareErr
}

func Shutdown() error {
	prepareErr := PrepareShutdown()
	Engine.recoveryWG.Wait()
	Engine.taskWG.Wait()
	cancelCompletionListeners()
	Engine.completionWG.Wait()

	var errs []error
	if prepareErr != nil {
		errs = append(errs, prepareErr)
	}
	if Engine.Storage != nil {
		if err := Engine.Storage.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close torrent storage: %w", err))
		}
	}
	if Engine.PcDb != nil {
		if err := Engine.PcDb.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close piece completion database: %w", err))
		}
	}
	for _, database := range []struct {
		name  string
		close func() error
	}{
		{"torrent", Engine.TorDb.Close},
		{"tracker", Engine.TrackerDB.Close},
		{"torrent user", Engine.TUDb.Close},
		{"file state", Engine.FsDb.Close},
		{"lock state", Engine.LsDb.Close},
		{"user", Engine.UDb.Close},
	} {
		if err := database.close(); err != nil {
			errs = append(errs, fmt.Errorf("close %s database: %w", database.name, err))
		}
	}
	return errors.Join(errs...)
}

// AddfromSpec Adds Torrent by Torrent Spec
func AddfromSpec(User string, spec *torrent.TorrentSpec, dontstart bool, nofsdb bool) {
	if spec == nil {
		return
	}

	if Engine.Econfig.GetDTU() {
		RemTrackersSpec(spec)
	}

	Info.Println("Adding Torrent")
	var trnt *torrent.Torrent
	var new bool
	var err error

	// Add Torrent to Bittorrent Client
	if Engine.Torc != nil {
		trnt, new, err = Engine.Torc.AddTorrentSpec(spec)
		if err != nil {
			Warn.Println("Error adding Torrent Spec", err)
			MainHub.SendMsgU(User, "nfn", trnt.InfoHash().HexString(), "error", "Error adding Torrent Spec")
			return
		}

		if !new {
			Info.Printf("Torrent %s is not new", spec.InfoHash)
			MainHub.SendMsgU(User, "nfn", trnt.InfoHash().HexString(), "warning", "Torrent is not new")
			if User != "" {
				_ = Engine.TUDb.Add(User, trnt.InfoHash())
			}
			return
		}
		if Engine.Econfig.GetLBD() {
			_ = Engine.LsDb.Lock(spec.InfoHash)
			Info.Println("lock of torrent ", spec.InfoHash, " is set to true (due to config option)")
		}
	} else {
		Err.Println("Torrent Client is nil")
		return
	}

	if User != "" {
		_ = Engine.TUDb.Add(User, trnt.InfoHash())
		Info.Println("Torrent: ", spec.InfoHash, " User: ", User)
	}

	// Add Trackers to Torrent
	count := Engine.TrackerDB.Count()
	if count > 0 && (len(Engine.Econfig.TrackerListURLs) != 0 || len(trnt.Metainfo().AnnounceList) == 0) {
		trnt.AddTrackers([][]string{Engine.TrackerDB.Get()})
		Info.Println("Added ", count, " Trackers for Added Torrent")
	}

	ih := trnt.InfoHash()
	hasadded := Engine.TorDb.Exists(ih)
	if !hasadded {
		_ = Engine.TorDb.Add(ih)
		Info.Println("Added Torrent to Torrent Database")
	}

	var cancelled Mutbool

	goEngineTask(func() {
		defer func() {
			if err := recover(); err != nil {
				Warn.Println(err)
			}
		}()

		var notmerged bool = true
		if !Engine.Econfig.GetDLC() {
			Info.Println("Getting Metainfo from Local Cache")
			sp, err := GetMetaCache(ih)
			if err != nil {
				Info.Println("Torrent Metainfo is not present in Cache: ", err)
				notmerged = true
			} else {

				if !(cancelled.Get()) {
					if Engine.Econfig.GetDTC() {
						RemTrackersSpec(sp)
					}
					if sp != nil {
						err := trnt.MergeSpec(sp)
						if err != nil {
							Warn.Println(err)
							notmerged = true
						} else {
							Info.Println("Torrent Metainfo merged from Local Cache")
							MainHub.SendMsgU(User, "nfn", ih.HexString(), "info", "Metainfo of Torrent "+ih.HexString()+" merged from Local Cache")
							notmerged = false
						}
					}
				}
			}
		}

		if len(Engine.Econfig.GetOCU()) != 0 && notmerged {
			Info.Println("Torrent Metainfo requested from Online Cache")
			uspec, err := SpecfromURL(fmt.Sprintf(Engine.Econfig.GetOCU(), strings.TrimSpace(trnt.InfoHash().HexString())))
			if err != nil {
				Warn.Println(err)
			} else {
				if !(cancelled.Get()) {
					if Engine.Econfig.GetDTC() {
						RemTrackersSpec(uspec)
					}
					if uspec != nil {
						trmerr := trnt.MergeSpec(uspec)
						if trmerr != nil {
							Warn.Println(err)
							return
						}
						Info.Println("Torrent Metainfo merged form Online Cache")
						MainHub.SendMsgU(User, "nfn", ih.HexString(), "info", "Metainfo of Torrent merged from Online Cache")
					}
				}
			}
		}

	})

	select {
	case <-Engine.Torc.Closed():
		cancelled.Set(true)
		Warn.Println("Torrent Client Closed! So,Torrent Not Started")
		MainHub.SendMsgU(User, "nfn", ih.HexString(), "error", "Torrent Client Closed! So,Torrent Not Added")
	case <-trnt.Closed():
		cancelled.Set(true)
		Warn.Println("Torrent Task that was being added was Deleted !")
		MainHub.SendMsgU(User, "nfn", ih.HexString(), "warning", "Torrent Task		cancelled = true that was being added was Deleted !")
	case <-trnt.GotInfo():
		Info.Println("Torrent ", ih, " is Loaded")
		MainHub.SendMsgU(User, "nfn", ih.HexString(), "info", "Torrent is Loaded")
		if !dontstart {
			goEngineTask(func() { StartTorrent(User, ih, nofsdb) })
		}
		if !Engine.Econfig.GetDLC() {
			AddMetaCache(ih, trnt.Metainfo())
		}
	}
}

// StartTorrent Starts Torrent given infohash
func StartTorrent(User string, infohash metainfo.Hash, nofsdb bool) {
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	Info.Println("Starting Torrent for Infohash ", infohash)

	t, err := Engine.TorDb.GetTorrent(infohash)
	if err != nil {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println(err)
		return
	}
	if t.Started {
		Info.Println("Already Started")
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "info", "Torrent is Already Started")
	}

	trnt, ok := Engine.Torc.Torrent(infohash)
	if !ok {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println("Error fetching torrent of infohash ", infohash, " from the client")
		return
	}

	if trnt.Info() == nil {
		Warn.Println("Torrent couldn't be Started Because Metainfo is not yet loaded")
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent couldn't be Started Because Metainfo is not yet loaded")
		return
	}

	maxActive := Engine.Econfig.GetMAD()
	Engine.downloadQueueMu.Lock()
	if maxActive > 0 && !t.Started && trnt.BytesMissing() > 0 && countActiveDownloads() >= maxActive {
		pos := enqueueDownloadLocked(infohash)
		trnt.CancelPieces(0, trnt.NumPieces())
		Engine.downloadQueueMu.Unlock()
		Info.Printf("Torrent %s queued (#%d); active download limit (%d) reached\n", infohash, pos, maxActive)
		MainHub.SendMsgU(User, "resp", infohash.HexString(), "info", fmt.Sprintf("Torrent queued (#%d) — waiting for a download slot", pos))
		return
	}
	dequeueDownloadLocked(infohash)
	trnt.DownloadAll()
	err = Engine.TorDb.Start(infohash)
	Engine.downloadQueueMu.Unlock()
	if err != nil {
		Warn.Println(err)
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent couldn't be Started")
		return
	}

	if !nofsdb {
		err = Engine.FsDb.Delete(infohash)
		if err != nil {
			Warn.Println(err)
		}
	}

	Info.Println("Torrent ", infohash, " Started by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "Torrent Started")

	if Engine.Econfig.GetListenC() || maxActive > 0 || FileJumpSync.HasWaitingJobs(infohash) {
		listenForCompletion(trnt)
	}
}

func countActiveDownloads() int {
	if Engine.Torc == nil {
		return 0
	}
	active := 0
	for _, t := range Engine.Torc.Torrents() {
		if t != nil && t.Info() != nil && Engine.TorDb.HasStarted(t.InfoHash().HexString()) && t.BytesMissing() > 0 {
			active++
		}
	}
	return active
}

func isTorrentQueued(ih metainfo.Hash) bool {
	Engine.downloadQueueMu.Lock()
	defer Engine.downloadQueueMu.Unlock()
	for _, queued := range Engine.downloadQueue {
		if queued == ih {
			return true
		}
	}
	return false
}

func enqueueDownloadLocked(ih metainfo.Hash) int {
	for idx, queued := range Engine.downloadQueue {
		if queued == ih {
			return idx + 1
		}
	}
	Engine.downloadQueue = append(Engine.downloadQueue, ih)
	return len(Engine.downloadQueue)
}

func dequeueDownloadLocked(ih metainfo.Hash) bool {
	for idx, queued := range Engine.downloadQueue {
		if queued == ih {
			Engine.downloadQueue = append(Engine.downloadQueue[:idx], Engine.downloadQueue[idx+1:]...)
			return true
		}
	}
	return false
}

func dequeueDownload(ih metainfo.Hash) bool {
	Engine.downloadQueueMu.Lock()
	defer Engine.downloadQueueMu.Unlock()
	return dequeueDownloadLocked(ih)
}

func promoteQueuedDownloads() {
	for {
		maxActive := Engine.Econfig.GetMAD()
		Engine.downloadQueueMu.Lock()
		if len(Engine.downloadQueue) == 0 || (maxActive > 0 && countActiveDownloads() >= maxActive) {
			Engine.downloadQueueMu.Unlock()
			return
		}
		next := Engine.downloadQueue[0]
		Engine.downloadQueue = Engine.downloadQueue[1:]
		Engine.downloadQueueMu.Unlock()

		StartTorrent("", next, false)
		if isTorrentQueued(next) {
			return
		}
	}
}

func listenForCompletion(trnt *torrent.Torrent) {
	if trnt == nil || trnt.Complete().Bool() {
		return
	}
	select {
	case <-trnt.Closed():
		return
	default:
	}

	infohash := trnt.InfoHash()
	cancel := make(chan struct{})
	Engine.completionMu.Lock()
	if Engine.shuttingDown {
		Engine.completionMu.Unlock()
		return
	}
	if Engine.onCloseMap == nil {
		Engine.onCloseMap = make(map[metainfo.Hash]chan struct{})
	}
	if _, exists := Engine.onCloseMap[infohash]; exists {
		Engine.completionMu.Unlock()
		return
	}
	Engine.onCloseMap[infohash] = cancel
	Engine.completionWG.Add(1)
	Engine.completionMu.Unlock()

	complete := trnt.Complete().On()
	go func() {
		defer Engine.completionWG.Done()
		select {
		case <-cancel:
			return
		case <-trnt.Closed():
			finishCompletionListener(infohash, cancel)
			return
		case <-complete:
		}
		if !finishCompletionListener(infohash, cancel) {
			return
		}
		if _, err := Engine.TorDb.GetTorrent(infohash); err != nil {
			Info.Println(infohash, " Removed")
			return
		}

		Info.Println(infohash, " Completed")
		if Engine.Econfig.GetListenC() {
			if Engine.Econfig.GetNOC() {
				for _, user := range Engine.TUDb.ListUsers(infohash) {
					MainHub.SendMsgU(user, "resp", infohash.HexString(), "success", "Torrent Completed")
				}
			}
			if hookURL := Engine.Econfig.GetHPU(); hookURL != "" {
				sendPostReq(infohash, hookURL, trnt.Name())
			}
		}
		goEngineTask(promoteQueuedDownloads)
		goEngineTask(func() { FileJumpSync.OnTorrentComplete(infohash) })
	}()
}

func finishCompletionListener(infohash metainfo.Hash, cancel chan struct{}) bool {
	Engine.completionMu.Lock()
	defer Engine.completionMu.Unlock()
	if Engine.onCloseMap[infohash] != cancel {
		return false
	}
	delete(Engine.onCloseMap, infohash)
	return true
}

func cancelCompletionListener(infohash metainfo.Hash) {
	Engine.completionMu.Lock()
	cancel, exists := Engine.onCloseMap[infohash]
	if exists {
		delete(Engine.onCloseMap, infohash)
	}
	Engine.completionMu.Unlock()
	if exists {
		close(cancel)
	}
}

func cancelCompletionListeners() {
	Engine.completionMu.Lock()
	listeners := Engine.onCloseMap
	Engine.onCloseMap = make(map[metainfo.Hash]chan struct{})
	Engine.completionMu.Unlock()
	for _, cancel := range listeners {
		close(cancel)
	}
}

// StopTorrent Stops Torrent given infohash
func StopTorrent(User string, infohash metainfo.Hash) {
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	Warn.Println("Stopping Torrent for Infohash ", infohash)

	t, err := Engine.TorDb.GetTorrent(infohash)
	if err != nil {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println(err)
		return
	}
	if !t.Started {
		if dequeueDownload(infohash) {
			MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "Removed from download queue")
			return
		}
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "info", "Torrent Already Stopped !")
		Warn.Println("Already stopped")
		return
	}

	trnt, ok := Engine.Torc.Torrent(infohash)
	if !ok {
		Warn.Println("Error fetching torrent of infohash ", infohash, " from the client")
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		return
	}

	if trnt.Info() != nil {
		trnt.CancelPieces(0, trnt.NumPieces())
	} else {
		Warn.Println("Torrent can't be Stopped Because Metainfo is not yet received")
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent couldn't be Stopped Because Metainfo is not yet received")
		return
	}

	err = Engine.TorDb.SetStarted(infohash, false)
	if err != nil {
		Warn.Println(err)
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent couldn't be Stopped")
		return
	}

	err = Engine.FsDb.Delete(infohash)
	if err != nil {
		Warn.Println(err)
	}

	Info.Println("Torrent ", infohash, " Stopped by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "Torrent Stopped")
	goEngineTask(promoteQueuedDownloads)
}

// RemoveTorrent Removes Torrent from Torrent Client
func RemoveTorrent(User string, infohash metainfo.Hash) {
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	StopTorrent(User, infohash)
	Warn.Println("Removing Torrent of Infohash ", infohash)

	trnt, ok := Engine.Torc.Torrent(infohash)
	if !ok {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println("Error fetching torrent of infohash ", infohash, " from the client")
		return
	}

	cancelCompletionListener(infohash)
	dequeueDownload(infohash)
	FileJumpSync.CancelSync(infohash, "")
	trnt.Drop()

	err := Engine.TorDb.Delete(infohash)
	if err != nil {
		Warn.Println(err)
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent couldn't be Removed")
	}

	err = Engine.FsDb.Delete(infohash)
	if err != nil {
		Warn.Println(err)
	}
	Info.Println("Torrent ", infohash, " Removed by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "Torrent Removed")
	goEngineTask(promoteQueuedDownloads)
}

// DeleteTorrent in addition to Removing Torrent from Client also Deletes it from Storage
func DeleteTorrent(User string, infohash metainfo.Hash) {
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	RemoveTorrent(User, infohash)

	var err error
	if infohash.HexString() != "" {
		err = os.RemoveAll(filepath.Join(Dirconfig.TrntDir, infohash.HexString()))
		if err != nil {
			Warn.Println(err)
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	} else {
		Warn.Println("Unknown Error")
		return
	}

	Engine.PcDb.Delete(infohash)

	err = Engine.TUDb.RemoveAllMi(infohash)
	if err != nil {
		Warn.Println(err)
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent couldn't be Deleted")
	}

	_ = Engine.LsDb.Unlock(infohash)

	if !Engine.Econfig.DRCI() {
		RemMetaCache(infohash)
	}
	Info.Println("Torrent ", infohash, " Deleted by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "Torrent Deleted")
}

// VerifyTorrent Verify Torrent given infohash
func VerifyTorrent(User string, infohash metainfo.Hash) {
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	Info.Println("Verifying Torrent for Infohash ", infohash)

	_, err := Engine.TorDb.GetTorrent(infohash)
	if err != nil {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println(err)
		return
	}

	trnt, ok := Engine.Torc.Torrent(infohash)
	if !ok {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println("Error fetching torrent of infohash ", infohash, " from the client")
		return
	}

	trnt.VerifyData()
	return
}

// StartFile Starts File in Torrent given infohash and Filepath
func StartFile(User string, infohash metainfo.Hash, fp string) {
	fp = filepath.ToSlash(fp)
	if fp == "" {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Filepath Invalid!")
		return
	}
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}
	Info.Println("Starting File in Torrent for Infohash ", infohash, "and Filepath ", fp)

	t, ok := Engine.Torc.Torrent(infohash)
	if !ok {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println("Error fetching torrent of infohash ", infohash, " from the client")
		return
	}

	// Get File from Given Torrent
	var f *torrent.File
	if t.Info() != nil {
		for _, file := range t.Files() {
			if file.Path() == fp {
				f = file
				break
			}
		}
	} else {
		Warn.Println("File ", fp, "can't be Started Because Metainfo is not yet received")
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "File "+fp+" couldn't be Started Because Metainfo is not yet received")
		return
	}

	// If File is missing , return the error
	if f == nil {
		Warn.Printf("%s not present", fp)
		MainHub.SendMsgU(User, "error", infohash.HexString(), "info", "File"+fp+" not present")
		return
	}

	// Set Priority to Normal / Start the Torrent
	f.SetPriority(torrent.PiecePriorityNormal)

	var err error
	err = Engine.FsDb.Deletefile(fp, infohash)
	if err != nil {
		Warn.Println(err)
	}

	if !Engine.TorDb.HasStarted(infohash.HexString()) {
		err = Engine.FsDb.Add(f.Path(), infohash)
		if err != nil {
			Warn.Println(err)
		}

	}

	Info.Println("File", fp, "of Torrent", infohash, " Started by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "File "+fp+" started")

}

// StopFile Stops File in Torrent given infohash and Filepath
func StopFile(User string, infohash metainfo.Hash, fp string) {
	fp = filepath.ToSlash(fp)
	if fp == "" {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Filepath Invalid!")
		return
	}
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	Warn.Println("Stopping File in Torrent for Infohash ", infohash, "and Filepath ", fp)

	t, ok := Engine.Torc.Torrent(infohash)
	if !ok {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println("Error fetching torrent of infohash ", infohash, " from the client")
		return
	}

	// Get File from Given Torrent
	var f *torrent.File
	if t.Info() != nil {
		for _, file := range t.Files() {
			if file.Path() == fp {
				f = file
				break
			}
		}
	} else {
		Warn.Println("File ", fp, "can't be Stopped Because Metainfo is not yet received")
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "File "+fp+" couldn't be Stopped Because Metainfo is not yet received")
		return
	}

	// If File is missing , return the error
	if f == nil {
		Warn.Printf("%s not present", fp)
		MainHub.SendMsgU(User, infohash.HexString(), "error", "info", "File"+fp+" not present")
		return
	}

	// Set Priority to None ( Stop the File)
	f.SetPriority(torrent.PiecePriorityNone)

	var err error
	err = Engine.FsDb.Deletefile(fp, infohash)
	if err != nil {
		Warn.Println(err)
	}

	if Engine.TorDb.HasStarted(infohash.HexString()) {
		err = Engine.FsDb.Add(f.Path(), infohash)
		if err != nil {
			Warn.Println(err)
		}
	}

	Info.Println("File", fp, "of Torrent", infohash, " Stopped by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "File "+fp+" stopped")
}

// DeleteFilePath deletes the file or Folder
func DeleteFilePath(User string, infohash metainfo.Hash, fp string) {
	if fp == "" {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Filepath Invalid!")
		return
	}
	if infohash.HexString() == "" {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Infohash Invalid!")
		return
	}

	fp = filepath.ToSlash(fp)
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	Warn.Println("Deleting File in Torrent for Infohash ", infohash, "and Filepath ", fp)

	_, ok := Engine.Torc.Torrent(infohash)
	if ok {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Currently Present in Client. Please Remove it from Torrent Client First!")
		return
	}

	file := filepath.Join(Dirconfig.TrntDir, infohash.HexString(), filepath.FromSlash(fp))
	if !strings.HasPrefix(file, filepath.Join(Dirconfig.TrntDir, infohash.HexString())) {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "FilePath Invalid!")
		return
	}
	if file == filepath.Join(Dirconfig.TrntDir, infohash.HexString()) {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Cannot Delete whole Torrent Directory")
		return
	}

	err := os.RemoveAll(file)
	if err != nil {
		Warn.Println("DeleteFile error by Username: ", User, "Filepath: ", fp, " ", err)
		MainHub.SendMsgU(User, "error", infohash.HexString(), "info", "Error removing File "+fp)
		return
	}

	Info.Println("File", fp, "of Torrent", infohash, " Deleted by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "File"+fp+" Deleted")
}

// AbandonTorrent unlinks Torrent from User
func AbandonTorrent(User string, infohash metainfo.Hash) {

	err := Engine.TUDb.Remove(User, infohash)
	if err != nil {
		Warn.Println("AbandonTorrent error", err)
		MainHub.SendMsgU(User, "error", infohash.HexString(), "info", "AbandonTorrent error")
		return
	}

	Info.Println("User ", User, "  abandoned ", infohash)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "Torrent Abandoned")
}

// AddTrackerstoTorrent Adds Tracker to Torrent
func AddTrackerstoTorrent(User string, infohash metainfo.Hash, announcelist [][]string) {
	if User != "" {
		if !Engine.TUDb.HasUser(User, infohash.HexString()) {
			MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
			return
		}
	}

	trnt, ok := Engine.Torc.Torrent(infohash)
	if !ok {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Torrent Not Present!")
		Warn.Println("Error fetching torrent of infohash ", infohash, " from the client")
		return
	}

	if !(Engine.Econfig.GetDTU()) {
		trnt.AddTrackers(announcelist)
	} else {
		MainHub.SendMsgU(User, "nfn", infohash.HexString(), "error", "Trackers Couldn't be Added!")
		return
	}

	Info.Println("Trackers added to torrent ", infohash, "by ", User)
	MainHub.SendMsgU(User, "resp", infohash.HexString(), "success", "Trackers added")
}

func CheckUserExists(username string) bool {
	return Engine.UDb.CheckUserExists(username)
}
