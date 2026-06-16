package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--version"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}
	if got := stdout.String(); got != "cati 0.1.0\n" {
		t.Fatalf("version output = %q", got)
	}
}

func TestRunStdinANSI(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})

	var input bytes.Buffer
	if err := png.Encode(&input, img); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "ansi", "--width", "1"}, &input, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}
	got := stdout.String()
	if !strings.Contains(got, ";2;255;0;0m") && !strings.Contains(got, ";2;127;0;0m") {
		t.Fatalf("missing rendered red pixel: %q", stdout.String())
	}
	if gotLines := strings.Count(got, "\n"); gotLines != 1 {
		t.Fatalf("rendered %d lines, want 1", gotLines)
	}
}

func TestRunKittyConvertsInputToPNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.RGBA{G: 255, A: 255})
		}
	}

	var input bytes.Buffer
	if err := jpeg.Encode(&input, img, nil); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "kitty"}, &input, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}
	got := stdout.String()
	if !strings.HasPrefix(got, "\x1b_Ga=T,f=100,c=80,r=40,m=") {
		t.Fatalf("missing kitty PNG transfer prefix: %q", got)
	}
	if strings.Contains(got, "/9j/") {
		t.Fatalf("jpeg data was sent directly instead of PNG data: %q", got)
	}
}

func TestRunANSIFitsTallImageWithinTerminalHeight(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, color.RGBA{B: 255, A: 255})
		}
	}

	var input bytes.Buffer
	if err := png.Encode(&input, img); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "ansi"}, &input, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}
	if gotLines := strings.Count(stdout.String(), "\n"); gotLines != 40 {
		t.Fatalf("rendered %d lines, want terminal max height 40", gotLines)
	}
}

func TestRunITerm2RejectsInvalidImage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "iterm2"}, strings.NewReader("not an image"), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run code = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "image: unknown format") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunMultipleFilesDoesNotPrintLeadingSeparatorAfterFailure(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "ok.png")
	if err := os.WriteFile(path, encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "ansi", "--width", "1", filepath.Join(t.TempDir(), "missing.png"), path}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run code = %d, want 1", code)
	}
	if strings.HasPrefix(stdout.String(), "\n") {
		t.Fatalf("stdout has leading separator: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "missing.png") {
		t.Fatalf("stderr = %q, want missing path error", stderr.String())
	}
}

func TestRunANSIRenderASCII(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 2, 1))
	for y := 0; y < 1; y++ {
		for x := 0; x < 2; x++ {
			img.SetGray(x, y, color.Gray{Y: 255})
		}
	}

	var input bytes.Buffer
	if err := png.Encode(&input, img); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "ansi", "--ansi-render", "ascii", "--width", "2", "--height", "1"}, &input, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}
	if got, want := stdout.String(), "@@\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRunInvalidMode(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "bad"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "invalid --mode") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunInvalidANSIRender(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--ansi-render", "bad"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "invalid --ansi-render") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRejectsInvalidDimensions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "negative width", args: []string{"--width=-1"}, want: "--width must be >= 0"},
		{name: "huge height", args: []string{"--height", "5000"}, want: "--height must be <= 4096"},
		{name: "huge area", args: []string{"--width", "4096", "--height", "4096"}, want: "--width and --height must cover <= 1000000 terminal cells"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(""), &stdout, &stderr)
			if code != 2 {
				t.Fatalf("run code = %d, want 2", code)
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), tt.want) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), tt.want)
			}
		})
	}
}
