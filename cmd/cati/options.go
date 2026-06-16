package main

import (
	"flag"
	"fmt"
	"io"

	"cati/internal/detect"
	"cati/internal/protocol"
	"cati/internal/render"
	"cati/internal/terminal"
)

type options struct {
	mode       string
	width      int
	height     int
	fit        string
	ansiRender string
	noColor    bool
	version    bool
}

type displayConfig struct {
	maxWidth     int
	maxHeight    int
	allowUpscale bool
}

const (
	maxOutputDimension = 4096
	maxOutputCells     = 1_000_000
)

func parseArgs(args []string) (options, []string, error) {
	var opts options
	fs := flag.NewFlagSet("cati", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&opts.mode, "mode", string(detect.Auto), "output mode: auto, kitty, iterm2, ansi")
	fs.IntVar(&opts.width, "width", 0, "output width in terminal cells")
	fs.IntVar(&opts.height, "height", 0, "output height in terminal cells")
	fs.StringVar(&opts.fit, "fit", string(render.FitContain), "fit mode: contain, cover, stretch")
	fs.StringVar(&opts.ansiRender, "ansi-render", string(render.ANSIRenderQuarter), "ANSI fallback renderer: quarter, mosaic, ascii")
	fs.BoolVar(&opts.noColor, "no-color", false, "render ANSI fallback without color")
	fs.BoolVar(&opts.version, "version", false, "print version")
	if err := fs.Parse(args); err != nil {
		return opts, nil, err
	}
	if _, err := render.ParseFit(opts.fit); err != nil {
		return opts, nil, err
	}
	if _, err := render.ParseANSIRender(opts.ansiRender); err != nil {
		return opts, nil, err
	}
	if err := validateDimension("width", opts.width); err != nil {
		return opts, nil, err
	}
	if err := validateDimension("height", opts.height); err != nil {
		return opts, nil, err
	}
	if opts.width > 0 && opts.height > 0 && opts.width > maxOutputCells/opts.height {
		return opts, nil, fmt.Errorf("--width and --height must cover <= %d terminal cells", maxOutputCells)
	}
	return opts, fs.Args(), nil
}

func validateDimension(name string, value int) error {
	if value < 0 {
		return fmt.Errorf("--%s must be >= 0", name)
	}
	if value > maxOutputDimension {
		return fmt.Errorf("--%s must be <= %d", name, maxOutputDimension)
	}
	return nil
}

func selectBackend(mode string) (detect.Backend, error) {
	switch detect.Backend(mode) {
	case detect.Auto, detect.Kitty, detect.ITerm2, detect.ANSI:
		return detect.Backend(mode), nil
	default:
		return "", fmt.Errorf("invalid --mode %q", mode)
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: cati [--mode auto|kitty|iterm2|ansi] [--ansi-render quarter|mosaic|ascii] [--width N] [--height N] IMAGE...")
}

func displayOptions(opts options, termSize terminal.Size) displayConfig {
	maxWidth := capOutputDimension(termSize.Width)
	if opts.width > 0 {
		maxWidth = opts.width
	}
	maxHeight := capOutputDimension(termSize.Height)
	if opts.height > 0 {
		maxHeight = opts.height
	}
	maxWidth, maxHeight = capOutputArea(maxWidth, maxHeight)
	return displayConfig{
		maxWidth:     maxWidth,
		maxHeight:    maxHeight,
		allowUpscale: opts.width > 0 || opts.height > 0,
	}
}

func capOutputDimension(value int) int {
	if value < 1 {
		return 1
	}
	if value > maxOutputDimension {
		return maxOutputDimension
	}
	return value
}

func capOutputArea(width int, height int) (int, int) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	if width > maxOutputCells/height {
		height = maxOutputCells / width
		if height < 1 {
			height = 1
		}
	}
	return width, height
}

func protocolOptions(opts options, size displaySize) protocol.Options {
	return protocol.Options{
		WidthCells:          size.width,
		HeightCells:         size.height,
		PreserveAspectRatio: opts.fit != string(render.FitStretch),
	}
}
