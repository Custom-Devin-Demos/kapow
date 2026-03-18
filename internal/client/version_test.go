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

package client

import (
	"net/http"
	"testing"

	gock "gopkg.in/h2non/gock.v1"

	"github.com/BBVA/kapow/internal/version"
)

func TestGetVersionOK(t *testing.T) {
	defer gock.Off()
	gock.New("http://localhost:8080").
		Get("/version").
		Reply(http.StatusOK).
		JSON(map[string]string{
			"version":    "1.0.0",
			"commit":     "abc123",
			"date":       "2024-01-01T00:00:00Z",
			"built_by":   "test",
			"go_version": "go1.20",
			"os":         "linux",
			"arch":       "amd64",
		})

	info, err := GetVersion("http://localhost:8080")
	if err != nil {
		t.Errorf("Unexpected error %q", err)
	}

	expected := version.BuildInfo{
		Version:   "1.0.0",
		Commit:    "abc123",
		Date:      "2024-01-01T00:00:00Z",
		BuiltBy:   "test",
		GoVersion: "go1.20",
		OS:        "linux",
		Arch:      "amd64",
	}

	if info != expected {
		t.Errorf("Response mismatch. Expected %#v, got: %#v", expected, info)
	}

	if !gock.IsDone() {
		t.Errorf("No endpoint called")
	}
}

func TestGetVersionReturnsErrorOnServerError(t *testing.T) {
	defer gock.Off()
	gock.New("http://localhost:8080").
		Get("/version").
		Reply(http.StatusInternalServerError).
		JSON(map[string]string{"reason": "Internal Server Error"})

	_, err := GetVersion("http://localhost:8080")
	if err == nil {
		t.Error("Expected error, got nil")
	}

	if !gock.IsDone() {
		t.Errorf("No endpoint called")
	}
}
