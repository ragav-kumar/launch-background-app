package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	scheme        = "launch-poc"
	protocolKey   = `Software\Classes\` + scheme // under HKEY_CURRENT_USER, so no admin rights needed
	listenAddr    = "127.0.0.1:17321"
	messageCount  = 3
	messageGap    = time.Second
	clientTimeout = 20 * time.Second
	logFileName   = "background_app_log.txt"
	title         = "background_app"
)

// ---------------------------------------------------------------------------
// Protocol launch: send messages to the React app
// ---------------------------------------------------------------------------

var numberRe = regexp.MustCompile(`\d+`)

func handleLaunch(rawURL string) error {
	// Browsers pass e.g. "launch-poc://1234" or "launch-poc://1234/".
	number := numberRe.FindString(strings.TrimPrefix(strings.ToLower(rawURL), scheme+":"))
	if number == "" {
		return fmt.Errorf("no number found in %q", rawURL)
	}
	appendLog(fmt.Sprintf("Launched with %q (number %s)", rawURL, number))

	var (
		once      sync.Once
		connected = make(chan struct{}) // closed when the first client connects
		finished  = make(chan struct{}) // closed when the messages have been sent
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		first := false
		once.Do(func() { first = true; close(connected) })
		if !first {
			// Only one client gets the messages; tell any others to stop.
			fmt.Fprint(w, "event: done\ndata: busy\n\n")
			flusher.Flush()
			return
		}
		defer close(finished)

		fmt.Fprint(w, "retry: 500\n\n")
		flusher.Flush()

		for i := 1; i <= messageCount; i++ {
			select {
			case <-time.After(messageGap):
			case <-r.Context().Done():
				appendLog("Client disconnected early")
				return
			}
			msg := fmt.Sprintf("Message %d of %d from background_app: number = %s", i, messageCount, number)
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
			appendLog("Sent: " + msg)
		}
		fmt.Fprint(w, "event: done\ndata: bye\n\n")
		flusher.Flush()
	})

	srv := &http.Server{Addr: listenAddr, Handler: mux}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()

	select {
	case <-connected:
		<-finished
	case err := <-serveErr:
		return fmt.Errorf("could not listen on %s: %w", listenAddr, err)
	case <-time.After(clientTimeout):
		appendLog(fmt.Sprintf("No client connected within %s; logging messages without sending them", clientTimeout))
		for i := 1; i <= messageCount; i++ {
			appendLog(fmt.Sprintf("Unsent: Message %d of %d from background_app: number = %s", i, messageCount, number))
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	appendLog("Exiting")
	return nil
}

// appendLog appends a timestamped line to background_app_log.txt next to the exe.
func appendLog(line string) {
	dir := "."
	if exe, err := exePath(); err == nil {
		dir = filepath.Dir(exe)
	}
	f, err := os.OpenFile(filepath.Join(dir, logFileName), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\r\n", time.Now().Format("2006-01-02 15:04:05.000"), line)
}

func exePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Abs(exe)
}
