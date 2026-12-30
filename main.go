// SPDX-License-Identifier: MIT

package main

import "github.com/Ethical-Hacker-India/403bypass/cmd"

var (
	Version   = "dev"
	BuildDate = "unknown"
	Author    = "Ethical Hacker India — https://github.com/Ethical-Hacker-India"
)

func main() {
	cmd.SetVersionInfo(Version, BuildDate)
	cmd.Execute()
}