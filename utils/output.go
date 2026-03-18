// This code is licensed under the Apache License, Version 2.0 (the "License").
// You may not use this file except in compliance with the License.
// You may obtain a copy of the License at http://www.apache.org/licenses/LICENSE-2.0

package utils

import (
	"encoding/json"
	"fmt"
	"os"
)

// CLIResponse is the top-level JSON envelope for all CLI output.
type CLIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ToDoBlockData represents a single to-do block for structured output.
type ToDoBlockData struct {
	ID             string `json:"id"`
	Index          int    `json:"index"`
	Content        string `json:"content"`
	Checked        bool   `json:"checked"`
	LastEditedTime string `json:"last_edited_time"`
}

// BlockData represents any block for structured output.
type BlockData struct {
	ID             string `json:"id"`
	Index          int    `json:"index"`
	Type           string `json:"type"`
	Content        string `json:"content"`
	HasChildren    bool   `json:"has_children"`
	Checked        *bool  `json:"checked,omitempty"`
	CreatedTime    string `json:"created_time"`
	LastEditedTime string `json:"last_edited_time"`
}

// BlockListData is the data payload for list-style commands.
type BlockListData struct {
	Blocks     interface{}    `json:"blocks"`
	Total      int            `json:"total"`
	TypeCounts map[string]int `json:"type_counts,omitempty"`
}

// OutputSuccess writes a successful JSON response to stdout.
func OutputSuccess(data interface{}, message string) {
	resp := CLIResponse{
		Success: true,
		Data:    data,
		Message: message,
	}
	writeJSON(resp)
}

// OutputError writes an error JSON response to stderr and exits with code 1.
func OutputError(errMsg string) {
	resp := CLIResponse{
		Success: false,
		Error:   errMsg,
	}
	out, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stderr, string(out))
	os.Exit(1)
}

// PrintError writes a plain-text error to stderr (used in non-JSON mode).
func PrintError(msg string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", msg, err)
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func writeJSON(v interface{}) {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error marshalling JSON output: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
