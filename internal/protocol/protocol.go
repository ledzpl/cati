package protocol

import (
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

const kittyChunkSize = 4096
const kittyRawChunkSize = kittyChunkSize * 3 / 4

type Options struct {
	WidthCells          int
	HeightCells         int
	PreserveAspectRatio bool
}

func WriteKitty(w io.Writer, data []byte, opts Options) error {
	first := true
	for len(data) > 0 {
		chunk := data
		more := 0
		if len(chunk) > kittyRawChunkSize {
			chunk = data[:kittyRawChunkSize]
			more = 1
		}
		encoded := base64.StdEncoding.EncodeToString(chunk)

		var err error
		if first {
			_, err = fmt.Fprintf(w, "\x1b_G%s,m=%d;%s\x1b\\", kittyControl(opts), more, encoded)
			first = false
		} else {
			_, err = fmt.Fprintf(w, "\x1b_Gm=%d;%s\x1b\\", more, encoded)
		}
		if err != nil {
			return err
		}
		data = data[len(chunk):]
	}
	_, err := fmt.Fprint(w, "\n")
	return err
}

func WriteITerm2(w io.Writer, data []byte, name string, opts Options) error {
	encodedName := base64.StdEncoding.EncodeToString([]byte(name))
	if _, err := fmt.Fprintf(w, "\x1b]1337;File=%s:", iterm2Control(len(data), encodedName, opts)); err != nil {
		return err
	}
	encoder := base64.NewEncoder(base64.StdEncoding, w)
	if _, err := encoder.Write(data); err != nil {
		return err
	}
	if err := encoder.Close(); err != nil {
		return err
	}
	_, err := fmt.Fprint(w, "\a\n")
	return err
}

func kittyControl(opts Options) string {
	fields := []string{"a=T", "f=100"}
	if opts.WidthCells > 0 {
		fields = append(fields, fmt.Sprintf("c=%d", opts.WidthCells))
	}
	if opts.HeightCells > 0 {
		fields = append(fields, fmt.Sprintf("r=%d", opts.HeightCells))
	}
	return strings.Join(fields, ",")
}

func iterm2Control(size int, encodedName string, opts Options) string {
	fields := []string{
		"inline=1",
		fmt.Sprintf("size=%d", size),
		"name=" + encodedName,
	}
	if opts.WidthCells > 0 {
		fields = append(fields, fmt.Sprintf("width=%d", opts.WidthCells))
	}
	if opts.HeightCells > 0 {
		fields = append(fields, fmt.Sprintf("height=%d", opts.HeightCells))
	} else if opts.WidthCells > 0 {
		fields = append(fields, "height=auto")
	}
	if !opts.PreserveAspectRatio {
		fields = append(fields, "preserveAspectRatio=0")
	}
	return strings.Join(fields, ";")
}
