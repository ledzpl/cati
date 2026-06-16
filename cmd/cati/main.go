package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"cati/internal/detect"
	"cati/internal/terminal"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	opts, paths, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if opts.version {
		fmt.Fprintf(stdout, "cati %s\n", version)
		return 0
	}

	if len(paths) == 0 && isTerminalReader(stdin) {
		usage(stderr)
		return 2
	}

	backend, err := selectBackend(opts.mode)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if backend == detect.Auto {
		backend = detect.Choose(detect.Environ(), isTerminalWriter(stdout))
	}

	display := displayOptions(opts, terminalSize(stdout))

	exitCode := 0
	rendered := 0
	if len(paths) == 0 {
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "cati: read stdin: %v\n", err)
			return 1
		}
		if err := printImage(stdout, backend, data, "stdin", opts, display); err != nil {
			fmt.Fprintf(stderr, "cati: stdin: %v\n", err)
			return 1
		}
		return 0
	}

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(stderr, "cati: %s: %v\n", path, err)
			exitCode = 1
			continue
		}
		if rendered > 0 {
			fmt.Fprintln(stdout)
		}
		if err := printImage(stdout, backend, data, filepath.Base(path), opts, display); err != nil {
			fmt.Fprintf(stderr, "cati: %s: %v\n", path, err)
			exitCode = 1
			continue
		}
		rendered++
	}
	return exitCode
}

type fdReader interface {
	Fd() uintptr
}

type fdWriter interface {
	Fd() uintptr
}

func isTerminalReader(r io.Reader) bool {
	file, ok := r.(fdReader)
	return ok && terminal.IsTerminal(file.Fd())
}

func isTerminalWriter(w io.Writer) bool {
	file, ok := w.(fdWriter)
	return ok && terminal.IsTerminal(file.Fd())
}

func terminalSize(w io.Writer) terminal.Size {
	file, ok := w.(fdWriter)
	if !ok {
		return terminal.Size{Width: terminal.DefaultWidth, Height: terminal.DefaultHeight}
	}
	return terminal.GetSize(file.Fd())
}
