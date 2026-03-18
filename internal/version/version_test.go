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
		t.Errorf("Expected default Version to be %q, got %q", "unknown", info.Version)
	}
	if info.GitCommit != "unknown" {
		t.Errorf("Expected default GitCommit to be %q, got %q", "unknown", info.GitCommit)
	}
	if info.BuildDate != "unknown" {
		t.Errorf("Expected default BuildDate to be %q, got %q", "unknown", info.BuildDate)
	}
}

func TestGetInfoReturnsGoVersion(t *testing.T) {
	info := GetInfo()

	if info.GoVersion != runtime.Version() {
		t.Errorf("Expected GoVersion to be %q, got %q", runtime.Version(), info.GoVersion)
	}
}

func TestGetInfoReturnsOsArch(t *testing.T) {
	info := GetInfo()

	expected := runtime.GOOS + "/" + runtime.GOARCH
	if info.OsArch != expected {
		t.Errorf("Expected OsArch to be %q, got %q", expected, info.OsArch)
	}
}

func TestGetInfoReflectsOverriddenValues(t *testing.T) {
	origVersion := Version
	origCommit := GitCommit
	origDate := BuildDate
	defer func() {
		Version = origVersion
		GitCommit = origCommit
		BuildDate = origDate
	}()

	Version = "v1.0.0"
	GitCommit = "abc1234"
	BuildDate = "2024-01-01T00:00:00Z"

	info := GetInfo()

	if info.Version != "v1.0.0" {
		t.Errorf("Expected Version to be %q, got %q", "v1.0.0", info.Version)
	}
	if info.GitCommit != "abc1234" {
		t.Errorf("Expected GitCommit to be %q, got %q", "abc1234", info.GitCommit)
	}
	if info.BuildDate != "2024-01-01T00:00:00Z" {
		t.Errorf("Expected BuildDate to be %q, got %q", "2024-01-01T00:00:00Z", info.BuildDate)
	}
}
