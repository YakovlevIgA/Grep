package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func handleGrep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cfg := Config{
		Pattern:    req.Pattern,
		After:      req.After,
		Before:     req.Before,
		CountOnly:  req.CountOnly,
		IgnoreCase: req.IgnoreCase,
		Invert:     req.Invert,
		Fixed:      req.Fixed,
		ShowLineNo: req.ShowLineNo,
	}

	grep := NewGrep(cfg, req.Lines)
	matches, indices, count, err := grep.Run()

	resp := Response{}
	if err != nil {
		resp.Error = err.Error()
	} else {
		resp.Matches = matches
		resp.Indices = indices
		resp.Count = count
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func StartServer(port string) {
	http.HandleFunc("/grep", handleGrep)
	fmt.Printf("Worker listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
