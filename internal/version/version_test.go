/*
 * Copyright 2019 Banco Bilbao Vizcaya Argentaria, S.A.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package version

import (
	"runtime"
	"testing"
)

func TestGetInfoReturnsDefaultValues(t *testing.T) {
	info := GetInfo()

	if info.Version != "unknown" {
		t.Errorf("Expected Version %q, got %q", "unknown", info.Version)
	}
	if info.GitCommit != "unknown" {
		t.Errorf("Expected GitCommit %q, got %q", "unknown", info.GitCommit)
	}
	if info.BuildDate != "unknown" {
		t.Errorf("Expected BuildDate %q, got %q", "unknown", info.BuildDate)
	}
}

func TestGetInfoReturnsRuntimeGoVersion(t *testing.T) {
	info := GetInfo()

	if info.GoVersion != runtime.Version() {
		t.Errorf("Expected GoVersion %q, got %q", runtime.Version(), info.GoVersion)
	}
}

func TestGetInfoReturnsRuntimeOS(t *testing.T) {
	info := GetInfo()

	if info.OS != runtime.GOOS {
		t.Errorf("Expected OS %q, got %q", runtime.GOOS, info.OS)
	}
}

func TestGetInfoReturnsRuntimeArch(t *testing.T) {
	info := GetInfo()

	if info.Arch != runtime.GOARCH {
		t.Errorf("Expected Arch %q, got %q", runtime.GOARCH, info.Arch)
	}
}

func TestGetInfoReflectsModifiedVersion(t *testing.T) {
	original := Version
	defer func() { Version = original }()

	Version = "v1.0.0"
	info := GetInfo()

	if info.Version != "v1.0.0" {
		t.Errorf("Expected Version %q, got %q", "v1.0.0", info.Version)
	}
}

func TestGetInfoReflectsModifiedGitCommit(t *testing.T) {
	original := GitCommit
	defer func() { GitCommit = original }()

	GitCommit = "abc123"
	info := GetInfo()

	if info.GitCommit != "abc123" {
		t.Errorf("Expected GitCommit %q, got %q", "abc123", info.GitCommit)
	}
}

func TestGetInfoReflectsModifiedBuildDate(t *testing.T) {
	original := BuildDate
	defer func() { BuildDate = original }()

	BuildDate = "2024-01-01T00:00:00Z"
	info := GetInfo()

	if info.BuildDate != "2024-01-01T00:00:00Z" {
		t.Errorf("Expected BuildDate %q, got %q", "2024-01-01T00:00:00Z", info.BuildDate)
	}
}
