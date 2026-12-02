// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

//go:build !tinygo

package _120x

import "runtime/debug"

const modulePath = "github.com/moov-io/1120x"

// When a build does not set Version with ldflags, such as go install or an
// import from another module, read the module version from the Go build info.
func init() {
	if Version != "dev" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := versionFromBuildInfo(info); v != "" {
			Version = v
		}
	}
}

func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info.Main.Path == modulePath {
		return usable(info.Main.Version)
	}
	for _, dep := range info.Deps {
		if dep.Path == modulePath {
			return usable(dep.Version)
		}
	}
	return ""
}

func usable(v string) string {
	if v == "(devel)" {
		return ""
	}
	return v
}
