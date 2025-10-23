package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
)

type Config struct {
	After      int
	Before     int
	CountOnly  bool
	IgnoreCase bool
	Invert     bool
	Fixed      bool
	ShowLineNo bool
	Pattern    string
}

type Grep struct {
	Cfg    Config
	Lines  []string
	Output map[int]bool
}

func NewGrep(cfg Config, lines []string) *Grep {
	return &Grep{
		Cfg:    cfg,
		Lines:  lines,
		Output: make(map[int]bool),
	}
}

func (g *Grep) compile() (*regexp.Regexp, error) {
	p := g.Cfg.Pattern
	if g.Cfg.Fixed {
		p = regexp.QuoteMeta(p)
	}
	if g.Cfg.IgnoreCase {
		p = `(?i)` + p
	}
	return regexp.Compile(p)
}

func (g *Grep) match(line string, re *regexp.Regexp) bool {
	found := re.MatchString(line)
	if g.Cfg.Invert {
		return !found
	}
	return found
}

func (g *Grep) collectMatches(re *regexp.Regexp) int {
	count := 0
	for i, line := range g.Lines {
		if g.match(line, re) {
			count++
			// Добавляем контекст (строки до и после)
			start := max(0, i-g.Cfg.Before)
			end := min(len(g.Lines)-1, i+g.Cfg.After)
			for j := start; j <= end; j++ {
				g.Output[j] = true
			}
		}
	}
	return count
}

func (g *Grep) Run() ([]string, []int, int, error) {
	re, err := g.compile()
	if err != nil {
		return nil, nil, 0, err
	}

	count := g.collectMatches(re)

	if g.Cfg.CountOnly {
		return []string{fmt.Sprint(count)}, nil, count, nil
	}

	var result []string
	var indices []int
	for i := 0; i < len(g.Lines); i++ {
		if g.Output[i] {
			result = append(result, g.Lines[i])
			indices = append(indices, i)
		}
	}

	return result, indices, count, nil
}

func ReadInput(path string) ([]string, error) {
	var reader io.Reader
	if path == "" {
		reader = os.Stdin
	} else {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		reader = file
	}

	scanner := bufio.NewScanner(reader)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
