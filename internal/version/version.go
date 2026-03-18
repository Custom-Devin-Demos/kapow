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

import "runtime"

// These variables are set at build time via -ldflags.
var (
	Version   = "unknown"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

// Info holds the version information for a kapow binary.
type Info struct {
	Version   string `json:"version"`
	GoVersion string `json:"goVersion"`
	GitCommit string `json:"gitCommit"`
	BuildDate string `json:"buildDate"`
	OsArch    string `json:"osArch"`
}

// GetInfo returns the version information for the current binary.
func GetInfo() Info {
	return Info{
		Version:   Version,
		GoVersion: runtime.Version(),
		GitCommit: GitCommit,
		BuildDate: BuildDate,
		OsArch:    runtime.GOOS + "/" + runtime.GOARCH,
	}
}
