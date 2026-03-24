package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type tab struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

func startServer(b *bridge) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/list_tabs", func(w http.ResponseWriter, r *http.Request) {
		resp, err := b.sendCommand("list_tabs", nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tabs := parseTabs(resp)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tabs)
	})

	mux.HandleFunc("/activate_tab/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/activate_tab/")
		tabID, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid tab id", http.StatusBadRequest)
			return
		}

		_, err = b.sendCommand("activate_tab", map[string]any{"tab_id": tabID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintln(w, "OK")
	})

	mux.HandleFunc("/open_url", func(w http.ResponseWriter, r *http.Request) {
		url := r.URL.Query().Get("url")
		if url == "" {
			http.Error(w, "missing url", http.StatusBadRequest)
			return
		}

		_, err := b.sendCommand("open_urls", map[string]any{"urls": []string{url}})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintln(w, "OK")
	})

	for port := 4625; port <= 4635; port++ {
		addr := fmt.Sprintf("127.0.0.1:%d", port)
		if err := http.ListenAndServe(addr, mux); err == nil {
			return nil
		}
	}

	return fmt.Errorf("no available port in range 4625-4635")
}

// parseTabs parses the tab list response from the browser extension.
// Format: "prefix.window_id.tab_id\ttitle\turl" per line.
func parseTabs(resp any) []tab {
	var tabs []tab

	lines, ok := resp.([]any)
	if !ok {
		return tabs
	}

	for _, line := range lines {
		parts := strings.SplitN(fmt.Sprint(line), "\t", 3)
		if len(parts) != 3 {
			continue
		}

		tabs = append(tabs, tab{
			ID:    parts[0],
			Title: parts[1],
			URL:   parts[2],
		})
	}

	return tabs
}
