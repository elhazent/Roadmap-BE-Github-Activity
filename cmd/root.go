package cmd

import (
	"fmt"

	"elhazent/github-activity/handler"

	"github.com/spf13/cobra"
)

func RootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "github-activity",
		Short: "Github Activity CLI is friendly command line application",
		Long:  "Github Activity CLI is friendly command line application to fetch and display Github activities",
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				fmt.Println("Please provide a GitHub username. Use --help for more information.")
				return
			}
			username := args[0]
			fmt.Printf("%s's recent activity(s)\n", username)
			// Here you can call the function to fetch and display activities
			handler.FetchGitHubActivity(username)
		},
	}

	return rootCmd
}
