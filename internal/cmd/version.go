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

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/BBVA/kapow/internal/version"
)

// VersionCmd is the command line interface for kapow version
var VersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show the kapow version information",
	Long:  "Display the version, build date, git commit, Go version, and OS/Arch of the kapow binary",
	Run: func(cmd *cobra.Command, args []string) {
		info := version.GetInfo()
		fmt.Printf("Client:\n")
		fmt.Printf(" Version:    %s\n", info.Version)
		fmt.Printf(" Go version: %s\n", info.GoVersion)
		fmt.Printf(" Git commit: %s\n", info.GitCommit)
		fmt.Printf(" Built:      %s\n", info.BuildDate)
		fmt.Printf(" OS/Arch:    %s\n", info.OsArch)
	},
}
