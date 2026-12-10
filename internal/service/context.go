package service

import (
	"errors"
	"fmt"
	"os"

	"github.com/schmudu/fluidlist/internal/common"
)

const (
	ContextFile = "context"
)

// GetContext reads and returns the active list name from the workspace context file.
func GetContext() (string, error) {
	workspaceDir := GetWorkspaceDir()
	content, error := common.ReadFile(workspaceDir + "/" + ContextFile)
	if errors.Is(error, os.ErrNotExist) {
		return "", fmt.Errorf("the current list is not set because the context file is missing.  Run 'fl init' to create it")
	} else if error != nil {
		return "", error
	}
	if len(content) == 0 || content[0] == "" {
		return "", fmt.Errorf("the current list is not set because the context file is empty.  Run 'fl list use <name>' to choose a list")
	}
	// the name becomes a file path, so reject anything that is not a valid list name
	if err := validateListName(content[0]); err != nil {
		return "", fmt.Errorf("the context file does not name a valid list.  Run 'fl list use <name>' to choose a list.  %s", err)
	}
	return content[0], nil
}

// SetContext writes listName to the workspace context file, making it the active list.
func SetContext(listName string) error {
	workspaceDir := GetWorkspaceDir()
	return common.WriteFileBytes(workspaceDir+"/"+ContextFile, []byte(listName))
}
