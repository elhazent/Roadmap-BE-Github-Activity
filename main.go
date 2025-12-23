package main

import (
	"elhazent/github-activity/cmd"
	"fmt"
)

func main() {
	rootCmd := cmd.RootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
