package core

import (
	"bufio"
	"context"
	"math"
	"net/http"
	"strings"
	"time"
)

// UpdateTrackers Updates the Trackers from TrackerURL
func UpdateTrackers(ctx context.Context) {
	defer func() {
		if err := recover(); err != nil {
			Warn.Println(err)
		}
	}()
	for {
		if ctx.Err() != nil {
			return
		}
		updatetrackers(ctx)
		// Pause UpdateTrackers() every Engine.Econfig.TrackerRefresh Minutes
		timer := time.NewTimer(time.Minute * time.Duration(Engine.Econfig.GetTR()))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}

}

func updatetrackers(ctx context.Context) {
	for _, url := range Engine.Econfig.GetTLU() {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			Warn.Println("TrackerList URL: ", url, " is Invalid")
			continue
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			Warn.Println("TrackerList URL: ", url, " is Invalid")
			continue
		}

		// Add Trackers to txtlines string slice
		scanner := bufio.NewScanner(resp.Body)
		scanner.Split(bufio.ScanLines)

		var trackerpertrurl int
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			Engine.TrackerDB.Add(line)
			trackerpertrurl++
		}

		_ = resp.Body.Close()
		Info.Println("Loaded ", trackerpertrurl, " trackers from ", url)
		if ctx.Err() != nil {
			return
		}
	}

	Info.Println("Loaded ", Engine.TrackerDB.Count(), " trackers in total , eliminating duplicates")

	// Add Trackers to Every Torrents
	trckrs := [][]string{Engine.TrackerDB.Get()}
	en := Engine.Torc
	if en != nil && ctx.Err() == nil {
		for _, trnt := range en.Torrents() {
			if trnt != nil {
				trnt.AddTrackers(trckrs)
			}
		}
		Info.Println("Added Loaded Trackers to Torrents")
	}
}

func stoponseedratio(sr float64) {
	if sr <= 0 || math.IsNaN(sr) || math.IsInf(sr, 0) || Engine.Torc == nil {
		return
	}
	for _, trnt := range Engine.Torc.Torrents() {
		if trnt == nil || trnt.Info() == nil || !Engine.TorDb.HasStarted(trnt.InfoHash().HexString()) {
			continue
		}

		stats := trnt.Stats()
		downloaded := stats.BytesReadData.Int64()
		uploaded := stats.BytesWrittenData.Int64()
		if downloaded == 0 {
			if uploaded <= 0 {
				continue
			}
		} else if float64(uploaded)/float64(downloaded) < sr {
			continue
		}

		Warn.Printf("Torrent %s Stopped on Reaching Seed Ratio", trnt.InfoHash())
		StopTorrent("", trnt.InfoHash())
	}
}
