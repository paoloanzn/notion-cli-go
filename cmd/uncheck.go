// This code is licensed under the Apache License, Version 2.0 (the "License").
// You may not use this file except in compliance with the License.
// You may obtain a copy of the License at http://www.apache.org/licenses/LICENSE-2.0

package cmd

import (
	"fmt"
	"notioncli/utils"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

var uncheckCmd = &cobra.Command{
	Use:   "uncheck <item order>",
	Short: "Mark a task as incomplete",
	Long:  `Mark a ToDo task as incomplete, e.g., uncheck 1 (marks the first ToDo in the list incomplete)`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		order, err := strconv.Atoi(args[0])
		if err != nil {
			msg := fmt.Sprintf("Could not convert %q to an integer: %v", args[0], err)
			if JSONOutput {
				utils.OutputError(msg)
			}
			utils.PrintError(msg, nil)
			os.Exit(1)
		}
		notionAPIKey, pageID := utils.SetAPIConfig()
		result := utils.MarkToDoBlockUnChecked(notionAPIKey, pageID, order)
		if result != nil {
			msg := fmt.Sprintf("Error marking task %d as incomplete: %v", order, result)
			if JSONOutput {
				utils.OutputError(msg)
			}
			utils.PrintError(msg, nil)
			os.Exit(1)
		}

		if JSONOutput {
			utils.OutputSuccess(map[string]int{"order": order}, fmt.Sprintf("Task %d marked incomplete.", order))
			return
		}
		fmt.Printf("Task %d marked incomplete.\n", order)
	},
}

func init() {
	rootCmd.AddCommand(uncheckCmd)
	uncheckCmd.Flags().Int("order", 0, "numeric order of the task to mark as complete")
}
