package service

import (
	"github.com/schmudu/fluidlist/internal/common"
)

const (
	ContextFile = "context"
)

// GetContext reads and returns the active list name from the workspace context file.
func GetContext() (string, error) {
	workspaceDir := GetWorkspaceDir()
	content, error := common.ReadFile(workspaceDir + "/" + ContextFile)
	if error != nil {
		return "", error
	}
	return content[0], nil
}

// SetContext writes listName to the workspace context file, making it the active list.
func SetContext(listName string) error {
	workspaceDir := GetWorkspaceDir()
	return common.WriteFileBytes(workspaceDir+"/"+ContextFile, []byte(listName))
}
