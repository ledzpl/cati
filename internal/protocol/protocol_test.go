package protocol

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestWriteITerm2(t *testing.T) {
	var out bytes.Buffer
	if err := WriteITerm2(&out, []byte("abc"), "x.png", Options{WidthCells: 12, PreserveAspectRatio: true}); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.HasPrefix(got, "\x1b]1337;File=inline=1;size=3;name=") {
		t.Fatalf("bad prefix: %q", got)
	}
	if !strings.Contains(got, ";width=12;height=auto") {
		t.Fatalf("missing dimensions: %q", got)
	}
	if !strings.Contains(got, base64.StdEncoding.EncodeToString([]byte("abc"))) {
		t.Fatalf("missing data: %q", got)
	}
}

func TestWriteKitty(t *testing.T) {
	var out bytes.Buffer
	if err := WriteKitty(&out, []byte("abc"), Options{WidthCells: 12, HeightCells: 3}); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.HasPrefix(got, "\x1b_Ga=T,f=100,c=12,r=3,m=0;") {
		t.Fatalf("bad prefix: %q", got)
	}
	if !strings.Contains(got, base64.StdEncoding.EncodeToString([]byte("abc"))) {
		t.Fatalf("missing data: %q", got)
	}
}

func TestWriteKittyChunksOnlyFirstControlHasMetadata(t *testing.T) {
	var out bytes.Buffer
	if err := WriteKitty(&out, bytes.Repeat([]byte("x"), 4096), Options{WidthCells: 20}); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "\x1b_Ga=T,f=100,c=20,m=1;") {
		t.Fatalf("missing first chunk metadata: %q", got)
	}
	if !strings.Contains(got, "\x1b_Gm=0;") {
		t.Fatalf("missing continuation chunk: %q", got)
	}
	if strings.Contains(strings.SplitN(got, "\x1b_Gm=0;", 2)[1], "a=T") {
		t.Fatalf("continuation chunk should not include full metadata: %q", got)
	}
}
