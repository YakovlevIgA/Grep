package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	mode := flag.String("mode", "worker", "Mode: worker or coordinator")
	nodes := flag.String("nodes", "", "Comma-separated list of worker addresses")
	port := flag.String("port", "8080", "Port for worker mode")
	pattern := flag.String("pattern", "", "Search pattern")
	file := flag.String("file", "", "File to grep (for coordinator)")

	A := flag.Int("A", 0, "Print N lines after match")
	B := flag.Int("B", 0, "Print N lines before match")
	C := flag.Int("C", 0, "Print N lines context")
	c := flag.Bool("c", false, "Count only")
	i := flag.Bool("i", false, "Ignore case")
	v := flag.Bool("v", false, "Invert match")
	F := flag.Bool("F", false, "Fixed string")
	n := flag.Bool("n", false, "Show line numbers")

	flag.Parse()

	if *C > 0 {
		*A = *C
		*B = *C
	}

	cfg := Config{
		Pattern:    *pattern,
		After:      *A,
		Before:     *B,
		CountOnly:  *c,
		IgnoreCase: *i,
		Invert:     *v,
		Fixed:      *F,
		ShowLineNo: *n,
	}

	switch *mode {
	case "worker":
		StartServer(*port)
	case "coordinator":
		if cfg.Pattern == "" || *nodes == "" || *file == "" {
			fmt.Println("Usage: mygrep -mode coordinator -pattern PATTERN -nodes host1:8080,host2:8080 -file file.txt")
			fmt.Println("Example: mygrep -mode coordinator -pattern \"error\" -nodes localhost:8081,localhost:8082 -file app.log -n")
			os.Exit(1)
		}
		StartCoordinator(cfg, *file, *nodes)
	default:
		fmt.Println("Invalid mode. Use 'worker' or 'coordinator'")
		os.Exit(1)
	}
}
