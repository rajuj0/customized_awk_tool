package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"ccawk/internal/interp"
	"ccawk/internal/parser"
)

func main() {
	args := os.Args[1:]

	// Step 2: parse -F flag (supports both "-F:" and "-F :"). Multiple
	// occurrences are allowed; last one wins, matching system awk.
	fs := " "
	for len(args) > 0 && strings.HasPrefix(args[0], "-F") {
		if args[0] == "-F" {
			if len(args) < 2 {
				die(errors.New("-F requires a value"))
			}
			fs = args[1]
			args = args[2:]
		} else {
			fs = args[0][2:]
			args = args[1:]
		}
	}

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: ccawk [-F sep] 'program' [file ...]")
		os.Exit(2)
	}
	src := args[0]
	files := args[1:]

	p, err := parser.New(src)
	if err != nil {
		die(err)
	}
	prog, err := p.Parse()
	if err != nil {
		die(err)
	}

	ip := interp.New(prog, os.Stdout)
	ip.SetFS(fs)

	if len(files) == 0 {
		if err := ip.Run(os.Stdin); err != nil {
			die(err)
		}
		return
	}
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			die(err)
		}
		runErr := ip.Run(fh)
		fh.Close()
		if runErr != nil {
			die(runErr)
		}
	}
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "ccawk: "+err.Error())
	os.Exit(2)
}