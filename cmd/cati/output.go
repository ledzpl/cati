package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"path/filepath"
	"strings"

	"cati/internal/detect"
	"cati/internal/protocol"
	"cati/internal/render"
)

func printImage(w io.Writer, backend detect.Backend, data []byte, name string, opts options, display displayConfig) error {
	img, _, err := render.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	size, err := resolveDisplaySize(opts, display, img.Bounds())
	if err != nil {
		return err
	}

	switch backend {
	case detect.Kitty:
		pngData, err := encodePNG(img)
		if err != nil {
			return err
		}
		return protocol.WriteKitty(w, pngData, protocolOptions(opts, size))
	case detect.ITerm2:
		pngData, err := encodePNG(img)
		if err != nil {
			return err
		}
		return protocol.WriteITerm2(w, pngData, pngName(name), protocolOptions(opts, size))
	case detect.ANSI:
		fit, err := render.ParseFit(opts.fit)
		if err != nil {
			return err
		}
		return render.ANSI(w, img, render.Options{
			Width:      size.width,
			Height:     size.height,
			Fit:        fit,
			NoColor:    opts.noColor,
			ANSIRender: render.ANSIRender(opts.ansiRender),
		})
	default:
		return fmt.Errorf("unsupported backend %q", backend)
	}
}

type displaySize struct {
	width  int
	height int
}

func resolveDisplaySize(opts options, display displayConfig, bounds image.Rectangle) (displaySize, error) {
	fit, err := render.ParseFit(opts.fit)
	if err != nil {
		return displaySize{}, err
	}
	if fit == render.FitStretch || fit == render.FitCover {
		return displaySize{width: display.maxWidth, height: display.maxHeight}, nil
	}

	width, height := render.FitCells(bounds, display.maxWidth, display.maxHeight, display.allowUpscale)
	return displaySize{width: width, height: height}, nil
}

func encodePNG(img image.Image) ([]byte, error) {
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, img); err != nil {
		return nil, err
	}
	return pngData.Bytes(), nil
}

func pngName(name string) string {
	ext := filepath.Ext(name)
	if ext == "" {
		return name + ".png"
	}
	return strings.TrimSuffix(name, ext) + ".png"
}
