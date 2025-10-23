package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

type Request struct {
	Pattern    string
	Lines      []string
	After      int
	Before     int
	CountOnly  bool
	IgnoreCase bool
	Invert     bool
	Fixed      bool
	ShowLineNo bool
}

type Response struct {
	Matches []string
	Indices []int
	Count   int
	Error   string
}

type Match struct {
	Index int
	Line  string
}

func RunDistributedGrep(cfg Config, nodes []string, lines []string) ([]string, error) {
	chunkSize := (len(lines) + len(nodes) - 1) / len(nodes)
	var wg sync.WaitGroup
	var mu sync.Mutex

	var matches []Match
	totalCount := 0
	success := 0
	quorum := len(nodes)/2 + 1

	for i, node := range nodes {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(lines) {
			end = len(lines)
		}
		if start >= len(lines) {
			break
		}

		left := start - cfg.Before
		if left < 0 {
			left = 0
		}
		right := end + cfg.After
		if right > len(lines) {
			right = len(lines)
		}

		chunk := lines[left:right]
		offset := left

		wg.Add(1)
		go func(node string, chunk []string, offset int) {
			defer wg.Done()

			req := Request{
				Pattern:    cfg.Pattern,
				Lines:      chunk,
				After:      cfg.After,
				Before:     cfg.Before,
				CountOnly:  cfg.CountOnly,
				IgnoreCase: cfg.IgnoreCase,
				Invert:     cfg.Invert,
				Fixed:      cfg.Fixed,
				ShowLineNo: cfg.ShowLineNo,
			}

			data, _ := json.Marshal(req)
			resp, err := http.Post("http://"+node+"/grep", "application/json", bytes.NewReader(data))
			if err != nil {
				return
			}
			defer resp.Body.Close()

			var r Response
			body, _ := io.ReadAll(resp.Body)
			json.Unmarshal(body, &r)

			mu.Lock()
			defer mu.Unlock()

			if r.Error == "" {
				if cfg.CountOnly {
					totalCount += r.Count
				} else {
					for i, line := range r.Matches {
						globalIndex := offset + r.Indices[i]
						matches = append(matches, Match{
							Index: globalIndex,
							Line:  line,
						})
					}
				}
				success++
			}
		}(node, chunk, offset)
	}

	wg.Wait()

	if success < quorum {
		return nil, fmt.Errorf("quorum not reached (%d/%d)", success, quorum)
	}

	if cfg.CountOnly {
		return []string{fmt.Sprint(totalCount)}, nil
	}

	linesMap := make(map[int]string)
	for _, m := range matches {
		linesMap[m.Index] = m.Line
	}

	var indices []int
	for idx := range linesMap {
		indices = append(indices, idx)
	}
	sort.Ints(indices)

	result := []string{}
	prev := -2
	for _, idx := range indices {
		if idx > prev+1 && len(result) > 0 {
			result = append(result, "--")
		}

		line := linesMap[idx]
		if cfg.ShowLineNo {
			line = fmt.Sprintf("%d:%s", idx+1, line)
		}

		result = append(result, line)
		prev = idx
	}

	return result, nil
}

func StartCoordinator(cfg Config, file string, nodesStr string) {
	lines, err := ReadInput(file)
	if err != nil {
		panic(err)
	}

	nodes := strings.Split(nodesStr, ",")
	result, err := RunDistributedGrep(cfg, nodes, lines)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for _, line := range result {
		fmt.Println(line)
	}
}
