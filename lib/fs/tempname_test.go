// Copyright (C) 2015 The Syncthing Authors.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package fs

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLongTempFilename(t *testing.T) {
	filename := strings.Repeat("l", 300)
	tFile := TempName(filename)
	if len(tFile) < 10 || len(tFile) > 160 {
		t.Fatal("Invalid long filename")
	}
	if !strings.HasSuffix(TempName("short"), "short.tmp") {
		t.Fatal("Invalid short filename", TempName("short"))
	}
}

func TestTempNameWithTempDir(t *testing.T) {
	name := filepath.Join("foo", "bar", "short.txt")

	got := TempNameWithTempDir(name, "", UnixTempPrefix)
	if want := filepath.Join("foo", "bar", ".syncthing.short.txt.tmp"); got != want {
		t.Errorf("empty temp dir: got %q, want %q", got, want)
	}

	got = TempNameWithTempDir(name, filepath.Join(".stfolder", "tempfiles"), UnixTempPrefix)
	if want := filepath.Join(".stfolder", "tempfiles", "foo", "bar", ".syncthing.short.txt.tmp"); got != want {
		t.Errorf("with temp dir: got %q, want %q", got, want)
	}
}

func TestTempNameWithTempDirCollisions(t *testing.T) {
	a := TempNameWithTempDir(filepath.Join("foo", "bar.txt"), filepath.Join(".stfolder", "tempfiles"), UnixTempPrefix)
	b := TempNameWithTempDir(filepath.Join("quux", "bar.txt"), filepath.Join(".stfolder", "tempfiles"), UnixTempPrefix)
	if a == b {
		t.Errorf("expected distinct temp names, got both %q", a)
	}
}

func benchmarkTempName(b *testing.B, filename string) {
	filename = filepath.Join("/Users/marieantoinette", filename)

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		TempName(filename)
	}
}

func BenchmarkTempNameShort(b *testing.B) { benchmarkTempName(b, "somefile.txt") }
func BenchmarkTempNameLong(b *testing.B)  { benchmarkTempName(b, strings.Repeat("a", 270)) }
