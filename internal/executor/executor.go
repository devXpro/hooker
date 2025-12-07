package executor

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Executor handles command execution
type Executor struct{}

// New creates a new executor instance
func New() *Executor {
	return &Executor{}
}

// Execute runs a command with parameter substitution
func (e *Executor) Execute(command string, params map[string]string) (string, error) {
	// Replace placeholders with actual values
	finalCommand := e.replacePlaceholders(command, params)

	// Execute command using bash
	cmd := exec.Command("bash", "-c", finalCommand)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	// Combine stdout and stderr for output
	output := stdout.String()
	if stderr.Len() > 0 {
		output += "\n" + stderr.String()
	}

	if err != nil {
		return output, fmt.Errorf("command execution failed: %w", err)
	}

	return output, nil
}

// replacePlaceholders replaces {{param}} placeholders with actual values
func (e *Executor) replacePlaceholders(command string, params map[string]string) string {
	result := command

	for key, value := range params {
		placeholder := fmt.Sprintf("{{%s}}", key)
		result = strings.ReplaceAll(result, placeholder, value)
	}

	return result
}

// ValidateCommand checks if command contains all required placeholders
func (e *Executor) ValidateCommand(command string, params map[string]string) error {
	// Find all placeholders in command
	requiredParams := e.extractPlaceholders(command)

	// Check if all required params are provided
	for _, param := range requiredParams {
		if _, exists := params[param]; !exists {
			return fmt.Errorf("missing required parameter: %s", param)
		}
	}

	return nil
}

// extractPlaceholders extracts all {{param}} placeholders from command
func (e *Executor) extractPlaceholders(command string) []string {
	var placeholders []string
	
	start := 0
	for {
		startIdx := strings.Index(command[start:], "{{")
		if startIdx == -1 {
			break
		}
		startIdx += start

		endIdx := strings.Index(command[startIdx:], "}}")
		if endIdx == -1 {
			break
		}
		endIdx += startIdx

		param := command[startIdx+2 : endIdx]
		placeholders = append(placeholders, param)
		start = endIdx + 2
	}

	return placeholders
}

