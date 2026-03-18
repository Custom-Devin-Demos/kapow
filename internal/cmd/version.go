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
	"os"

	"github.com/spf13/cobra"

	"github.com/BBVA/kapow/internal/client"
	"github.com/BBVA/kapow/internal/version"
)

func controlCertsAvailable() bool {
	for _, key := range []string{
		"KAPOW_CONTROL_SERVER_CERT",
		"KAPOW_CONTROL_CLIENT_CERT",
		"KAPOW_CONTROL_CLIENT_KEY",
	} {
		if _, exists := os.LookupEnv(key); !exists {
			return false
		}
	}
	return true
}

// VersionCmd is the command line interface for kapow version
var VersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show the version information",
	Long:  "Show the version information for the Kapow! client and server",
	Run: func(cmd *cobra.Command, args []string) {
		info := version.GetBuildInfo()

		fmt.Fprintln(os.Stdout, "Client:")
		fmt.Fprintf(os.Stdout, " Version:    %s\n", info.Version)
		fmt.Fprintf(os.Stdout, " Git commit: %s\n", info.Commit)
		fmt.Fprintf(os.Stdout, " Built:      %s\n", info.Date)
		fmt.Fprintf(os.Stdout, " Go version: %s\n", info.GoVersion)
		fmt.Fprintf(os.Stdout, " OS/Arch:    %s/%s\n", info.OS, info.Arch)

		controlURL, _ := cmd.Flags().GetString("control-url")
		if !controlCertsAvailable() {
			fmt.Fprintln(os.Stdout, "\nServer:")
			fmt.Fprintln(os.Stdout, " Not available")
			return
		}
		serverInfo, err := client.GetVersion(controlURL)
		if err != nil {
			fmt.Fprintln(os.Stdout, "\nServer:")
			fmt.Fprintln(os.Stdout, " Not available")
			return
		}

		fmt.Fprintln(os.Stdout, "\nServer:")
		fmt.Fprintf(os.Stdout, " Version:    %s\n", serverInfo.Version)
		fmt.Fprintf(os.Stdout, " Git commit: %s\n", serverInfo.Commit)
		fmt.Fprintf(os.Stdout, " Built:      %s\n", serverInfo.Date)
		fmt.Fprintf(os.Stdout, " Go version: %s\n", serverInfo.GoVersion)
		fmt.Fprintf(os.Stdout, " OS/Arch:    %s/%s\n", serverInfo.OS, serverInfo.Arch)
	},
}

func init() {
	VersionCmd.Flags().String("control-url", getEnv("KAPOW_CONTROL_URL", "https://localhost:8081"), "Kapow! control interface URL")
}
