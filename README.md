# cati

`cati` is a small `cat`-style CLI for displaying images in the terminal.

It uses native terminal image protocols when available, and falls back to ANSI
rendering when native image output is not available or not requested.

## Features

- Kitty graphics protocol output for Ghostty, kitty, and WezTerm-compatible terminals
- iTerm2 inline image output
- ANSI fallback with three renderers:
  - `quarter`: Unicode quadrant blocks with foreground/background truecolor
  - `mosaic`: background-colored tile rendering
  - `ascii`: plain grayscale character rendering
- File and stdin input
- PNG, JPEG, GIF, and WebP decoding
- Width, height, and fit controls for native and ANSI output
- Current terminal window size is used as the default maximum render area

Native terminal modes decode the input image and re-encode it as PNG before
sending it to the terminal. This keeps PNG, JPEG, GIF, and WebP behavior
consistent across Kitty/Ghostty and iTerm2 output paths.

## Build

```sh
go build -o cati ./cmd/cati
```

The module currently targets the Go version declared in `go.mod`.

## Usage

```sh
./cati image.png
./cati photo.jpg screenshot.webp
cat image.png | ./cati
```

By default, `cati` uses `--mode auto`:

```sh
./cati --mode auto image.png
```

Auto mode chooses:

- `ansi` when stdout is not a terminal
- `iterm2` when running in iTerm2
- `kitty` when running in Ghostty, kitty, or WezTerm-compatible environments
- `ansi` when no supported native image protocol is detected

You can force a specific output path:

```sh
./cati --mode kitty image.png
./cati --mode iterm2 image.png
./cati --mode ansi image.png
```

Ghostty uses the Kitty graphics protocol. If auto detection does not select the
native path in Ghostty, force it explicitly:

```sh
./cati --mode kitty image.png
```

## Options

```text
--mode auto|kitty|iterm2|ansi
  Output mode.
  Default: auto.

--width N
  Output width in terminal cells.
  Default: current terminal width as the maximum.
  0 means automatic. Values above 4096 are rejected.
  Applies to kitty, iterm2, and ansi modes.

--height N
  Output height in terminal cells.
  Default: current terminal height as the maximum.
  0 means automatic. Values above 4096 are rejected.
  Applies to kitty, iterm2, and ansi modes.

--fit contain|cover|stretch
  How to fit the image into the output area.
  Default: contain.

  contain:
    Preserve the image ratio and fit inside the output area.

  cover:
    Fill the output area. ANSI mode crops the image to cover the area.
    Native modes pass the target cell area to the terminal protocol.

  stretch:
    Fill the output area without preserving the image ratio.
    In iTerm2 mode this sends preserveAspectRatio=0.

--ansi-render quarter|mosaic|ascii
  ANSI fallback renderer.
  Default: quarter.

  quarter:
    Uses Unicode quadrant blocks with foreground/background truecolor.

  mosaic:
    Uses background-colored one- or two-space tiles. This is simpler and lower
    resolution than quarter rendering.

  ascii:
    Uses plain grayscale characters.

--no-color
  Use the plain grayscale ASCII renderer, regardless of --ansi-render.

--version
  Print the version.
```

When both `--width` and `--height` are set, their area may cover at most
1,000,000 terminal cells. This avoids accidental massive ANSI buffers and
unbounded terminal output.

## Sizing Behavior

By default, `cati` treats the current terminal size as a maximum render box.
Images larger than that box are reduced while preserving their ratio.

Images are not upscaled by default. Providing `--width` or `--height` opts into
scaling toward the requested maximum.

If stdout is not backed by a terminal file descriptor, `cati` falls back to an
80x40 terminal size for sizing calculations.

## Examples

Fit an image inside the current terminal window:

```sh
./cati image.png
```

Fit an image inside an 80-column maximum:

```sh
./cati --width 80 image.png
```

Fit an image to an explicit terminal cell area:

```sh
./cati --width 80 --height 24 image.png
```

Fill a specific area in ANSI mode:

```sh
./cati --mode ansi --width 80 --height 24 --fit cover image.png
```

Force ANSI fallback:

```sh
./cati --mode ansi image.png
```

Force the simpler color mosaic renderer:

```sh
./cati --mode ansi --ansi-render mosaic image.png
```

Render without color:

```sh
./cati --mode ansi --no-color image.png
```

Force the plain ASCII renderer:

```sh
./cati --mode ansi --ansi-render ascii image.png
```

Read from stdin:

```sh
curl -sL https://example.com/image.png | ./cati
```

## Troubleshooting

### Ghostty Does Not Show Native Images

Ghostty should use the Kitty graphics protocol path. Try forcing it:

```sh
./cati --mode kitty image.png
```

If the image still does not appear, force ANSI output to verify that the image
decoding path works:

```sh
./cati --mode ansi image.png
```

If ANSI works but `--mode kitty` does not, the issue is likely in terminal image
protocol handling rather than image decoding.

### Output Is Too Large

Use `--width`, `--height`, or both:

```sh
./cati --width 100 image.png
./cati --width 100 --height 40 image.png
```

### ANSI Output Is Too Low Resolution

Use the default `quarter` renderer first:

```sh
./cati --mode ansi --ansi-render quarter image.png
```

For simpler but lower-resolution color output, use `mosaic`. For environments
without color support, use `--no-color` or `--ansi-render ascii`.

## Behavior Notes

- Multiple file arguments are rendered in order.
- When several files are provided, `cati` continues after per-file failures and
  exits with status `1` if any file failed.
- Invalid or unsupported images are reported on stderr.
- Animated GIF playback is not implemented. GIF input is decoded as a still
  image by Go's image decoder.
- Remote URLs are not fetched by `cati`; pipe downloaded bytes into stdin.
- Input files are currently read into memory before decoding.
- Native image output currently sends PNG-encoded image bytes to the terminal.

## Project Layout

```text
cmd/cati/
  main.go       CLI entry point and input loop
  options.go    flag parsing, validation, and display sizing
  output.go     image decoding and backend dispatch

internal/detect/
  terminal backend detection

internal/protocol/
  Kitty and iTerm2 escape sequence writers

internal/render/
  image decoding, fit calculations, ANSI renderers

internal/terminal/
  terminal size and TTY helpers
```

## Development

Run tests:

```sh
go test ./...
```

Run static checks:

```sh
go vet ./...
```

Run race-enabled tests:

```sh
go test -race ./...
```

Build:

```sh
go build -o cati ./cmd/cati
```
