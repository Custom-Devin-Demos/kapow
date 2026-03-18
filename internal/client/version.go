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
	"bytes"
	"encoding/json"

	"github.com/BBVA/kapow/internal/http"
	"github.com/BBVA/kapow/internal/version"
)

// GetVersion queries the kapow! server for its version information
func GetVersion(host string) (version.BuildInfo, error) {
	url := host + "/version"
	var buf bytes.Buffer
	err := http.Get(url, nil, &buf, http.ControlClientGenerator)
	if err != nil {
		return version.BuildInfo{}, err
	}

	var info version.BuildInfo
	if err := json.Unmarshal(buf.Bytes(), &info); err != nil {
		return version.BuildInfo{}, err
	}

	return info, nil
}
