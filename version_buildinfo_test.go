// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

//go:build !tinygo

package _120x

import (
	"runtime/debug"
	"testing"
)

func TestVersionFromBuildInfo(t *testing.T) {
	if got := Version; got == "" {
		t.Fatal("Version must not be empty")
	}

	cases := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{"main module", &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v1.2.3"}}, "v1.2.3"},
		{"main module in development", &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "(devel)"}}, ""},
		{"dependency", &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app", Version: "v0.0.1"},
			Deps: []*debug.Module{{Path: "example.com/other", Version: "v9.9.9"}, {Path: modulePath, Version: "v4.5.6"}},
		}, "v4.5.6"},
		{"not found", &debug.BuildInfo{Main: debug.Module{Path: "example.com/app"}}, ""},
	}
	for _, tc := range cases {
		if got := versionFromBuildInfo(tc.info); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
