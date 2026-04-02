package main

import (
	"encoding/json"
	"io"
	"log"
	"os"

	"github.com/fsnotify/fsnotify"
)

type SnortAlert struct {
	Action string `json:"action"`
	SigID  int    `json:"sig_id"`
	Msg    string `json:"msg"`
}

func MonitorSnortAlerts(alertPath string, onAlert func(alert SnortAlert)) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	err = watcher.Add(alertPath)
	if err != nil {
		log.Fatal(err)
	}

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Op&fsnotify.Write == fsnotify.Write {
				// Read new alert
				file, err := os.Open(alertPath)
				if err != nil {
					continue
				}
				// Simple read to end, should ideally tail the file
				body, _ := io.ReadAll(file)
				file.Close()

				var alert SnortAlert
				if err := json.Unmarshal(body, &alert); err == nil {
					onAlert(alert)
				}
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Println("error:", err)
		}
	}
}
