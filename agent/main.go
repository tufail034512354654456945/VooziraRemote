package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

const relayURL = "https://voozira.com/remote/relay.php"

type State struct {
	mu           sync.Mutex
	hostCode     string
	hostToken    string
	viewerCode   string
	viewerToken  string
	hostStatus   string
	viewerStatus string
	stopCh       chan struct{}
	lastErr      string
}

var st State
var client = &http.Client{Timeout: 15 * time.Second}

func relay(action string, payload map[string]any) (map[string]any, int, error) {
	b, _ := json.Marshal(payload)
	resp, err := client.Post(relayURL+"?action="+action, "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var m map[string]any
	json.Unmarshal(data, &m)
	return m, resp.StatusCode, nil
}

// retryForever: auto-reconnect with backoff capped at 5s, stops only on manual stop.
func backoffSleep(stop <-chan struct{}, attempt *int) bool {
	d := time.Duration(500<<min(*attempt, 4)) * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	*attempt++
	select {
	case <-stop:
		return false
	case <-time.After(d):
		return true
	}
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func hostLoop(stop <-chan struct{}) {
	attempt := 0
	for {
		select {
		case <-stop:
			return
		default:
		}
		st.mu.Lock()
		code, token, status := st.hostCode, st.hostToken, st.hostStatus
		st.mu.Unlock()
		if status != "connected" {
			m, _, err := relay("host_poll", map[string]any{"code": code, "token": token})
			if err != nil {
				if !backoffSleep(stop, &attempt) {
					return
				}
				continue
			}
			attempt = 0
			if m["ok"] != true {
				st.mu.Lock()
				st.lastErr, _ = m["error"].(string)
				st.mu.Unlock()
			}
			if s, ok := m["status"].(string); ok {
				st.mu.Lock()
				st.hostStatus = s
				st.mu.Unlock()
			}
			select {
			case <-stop:
				return
			case <-time.After(800 * time.Millisecond):
			}
			continue
		}
		// connected: capture + upload, apply inputs returned
		frame, w, h, err := captureJPEG(70)
		if err != nil {
			st.mu.Lock()
			st.lastErr = err.Error()
			st.mu.Unlock()
			if !backoffSleep(stop, &attempt) {
				return
			}
			continue
		}
		_ = w
		_ = h
		req, _ := http.NewRequest("POST", relayURL+"?action=frame_upload&code="+code, bytes.NewReader(frame))
		req.Header.Set("X-Token", token)
		req.Header.Set("Content-Type", "image/jpeg")
		resp, err := client.Do(req)
		if err != nil {
			if !backoffSleep(stop, &attempt) {
				return
			}
			continue
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		attempt = 0
		var m map[string]any
		json.Unmarshal(data, &m)
		if resp.StatusCode != 200 || m["ok"] != true {
			errTxt, _ := m["error"].(string)
			st.mu.Lock()
			st.lastErr = "frame upload: " + errTxt
			if resp.StatusCode == 403 {
				st.hostStatus = "pending_accept" // re-poll; host may need to Accept again
			}
			st.mu.Unlock()
			if !backoffSleep(stop, &attempt) {
				return
			}
			continue
		}
		st.mu.Lock()
		st.lastErr = ""
		st.mu.Unlock()
		if inputs, ok := m["inputs"].([]any); ok {
			for _, in := range inputs {
				if ev, ok := in.(map[string]any); ok {
					applyInput(ev)
				}
			}
		}
		select {
		case <-stop:
			return
		case <-time.After(120 * time.Millisecond):
		}
	}
}

// autoHost registers this computer automatically on launch (AnyDesk-style:
// the ID is already there, nothing to create) and retries forever until
// it succeeds or the program is closed.
func autoHost() {
	attempt := 0
	for {
		m, _, err := relay("host_register", map[string]any{})
		if err == nil && m["ok"] == true {
			st.mu.Lock()
			if st.stopCh != nil {
				close(st.stopCh)
			}
			st.hostCode, _ = m["code"].(string)
			st.hostToken, _ = m["host_token"].(string)
			st.hostStatus = "waiting_viewer"
			st.stopCh = make(chan struct{})
			stop := st.stopCh
			st.mu.Unlock()
			go hostLoop(stop)
			return
		}
		st.mu.Lock()
		st.hostStatus = "registering"
		st.mu.Unlock()
		d := time.Duration(500<<min(attempt, 4)) * time.Millisecond
		if d > 5*time.Second {
			d = 5 * time.Second
		}
		attempt++
		time.Sleep(d)
	}
}

func writeJSON(w http.ResponseWriter, m map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}
func readJSON(r *http.Request) map[string]any {
	var m map[string]any
	json.NewDecoder(r.Body).Decode(&m)
	return m
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, uiHTML)
	})
	mux.HandleFunc("/api/host_start", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		code := st.hostCode
		st.mu.Unlock()
		writeJSON(w, map[string]any{"ok": code != "", "code": code})
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		defer st.mu.Unlock()
		writeJSON(w, map[string]any{"ok": true, "code": st.hostCode, "status": st.hostStatus,
			"viewer_status": st.viewerStatus, "running": st.hostCode != "", "error": st.lastErr})
	})
	mux.HandleFunc("/api/accept", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		code, token := st.hostCode, st.hostToken
		st.mu.Unlock()
		m, _, err := relay("host_accept", map[string]any{"code": code, "token": token})
		if err == nil && m["ok"] == true {
			st.mu.Lock()
			st.hostStatus = "connected"
			st.mu.Unlock()
		}
		writeJSON(w, m)
	})
	mux.HandleFunc("/api/reject", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		code, token := st.hostCode, st.hostToken
		st.mu.Unlock()
		m, _, _ := relay("host_reject", map[string]any{"code": code, "token": token})
		st.mu.Lock()
		st.hostStatus = "waiting_viewer"
		st.mu.Unlock()
		writeJSON(w, m)
	})
	mux.HandleFunc("/api/viewer_join", func(w http.ResponseWriter, r *http.Request) {
		b := readJSON(r)
		code, _ := b["code"].(string)
		st.mu.Lock()
		own := st.hostCode
		st.mu.Unlock()
		if code != "" && code == own {
			writeJSON(w, map[string]any{"ok": false, "error": "Ye is computer ki apni ID hai"})
			return
		}
		m, _, err := relay("viewer_join", map[string]any{"code": code})
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if m["ok"] == true {
			st.mu.Lock()
			st.viewerCode = code
			st.viewerToken, _ = m["viewer_token"].(string)
			st.viewerStatus = "pending_accept"
			st.mu.Unlock()
		}
		writeJSON(w, m)
	})
	mux.HandleFunc("/api/viewer_status", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		code, token := st.viewerCode, st.viewerToken
		st.mu.Unlock()
		m, _, err := relay("status", map[string]any{"code": code, "token": token})
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": "reconnecting"})
			return
		}
		if s, ok := m["status"].(string); ok {
			st.mu.Lock()
			st.viewerStatus = s
			st.mu.Unlock()
		}
		writeJSON(w, m)
	})
	mux.HandleFunc("/api/frame", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		code, token := st.viewerCode, st.viewerToken
		st.mu.Unlock()
		b, _ := json.Marshal(map[string]any{"code": code, "token": token})
		resp, err := client.Post(relayURL+"?action=frame_get", "application/json", bytes.NewReader(b))
		if err != nil {
			http.Error(w, "reconnecting", 503)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			http.Error(w, "no frame yet", resp.StatusCode)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store")
		io.Copy(w, resp.Body)
	})
	mux.HandleFunc("/api/input", func(w http.ResponseWriter, r *http.Request) {
		b := readJSON(r)
		st.mu.Lock()
		code, token := st.viewerCode, st.viewerToken
		st.mu.Unlock()
		m, _, _ := relay("input_send", map[string]any{"code": code, "token": token, "event": b})
		writeJSON(w, m)
	})
	mux.HandleFunc("/api/disconnect", func(w http.ResponseWriter, r *http.Request) {
		b := readJSON(r)
		target, _ := b["target"].(string)
		if target == "host" {
			st.mu.Lock()
			code, token := st.hostCode, st.hostToken
			if st.stopCh != nil {
				close(st.stopCh)
				st.stopCh = nil
			}
			st.hostCode, st.hostToken, st.hostStatus = "", "", "registering"
			st.mu.Unlock()
			m, _, _ := relay("disconnect", map[string]any{"code": code, "token": token})
			go autoHost() // fresh automatic ID
			writeJSON(w, m)
			return
		}
		st.mu.Lock()
		code, token := st.viewerCode, st.viewerToken
		st.viewerCode, st.viewerToken, st.viewerStatus = "", "", "disconnected"
		st.mu.Unlock()
		m, _, _ := relay("disconnect", map[string]any{"code": code, "token": token})
		writeJSON(w, m)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go autoHost()
	url := fmt.Sprintf("http://%s/", ln.Addr().String())
	fmt.Println("Voozira Remote chal raha hai:", url)
	fmt.Println("Band karne ke liye ye window band kar dein.")
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	http.Serve(ln, mux)
}
