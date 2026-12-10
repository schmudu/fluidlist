package service

import (
	"fmt"
	"os"

	"github.com/schmudu/fluidlist/internal/common"
)

const (
	DirLists    = "lists"
	DirItems    = "items"
	DefaultList = "default"
)

// GetWorkspaceDir returns the path to the fluidlist workspace directory in the user's home directory.
func GetWorkspaceDir() string {
	return os.Getenv("HOME") + "/.fluidlist"
}

// GetItemsPath returns the path to the items directory inside the workspace.
func GetItemsPath() string {
	return GetWorkspaceDir() + "/" + DirItems
}

// GetListsPath returns the path to the lists directory inside the workspace.
func GetListsPath() string {
	return GetWorkspaceDir() + "/" + DirLists
}

// ValidateWorkspace verifies that the workspace lists and items directories exist.
func ValidateWorkspace() {
	validateDirLists()
	validateDirItems()
}

// InitializeWorkspace creates and initializes the fluidlist workspace directories and default files.
func InitializeWorkspace() {
	workspaceDir := GetWorkspaceDir()
	initializeDirs(workspaceDir)
}

// GetCurrentListPath reads the context file and returns the path to the active list file.
func GetCurrentListPath() (string, error) {
	// read current context file and return path to list
	listTitle, error := common.ReadFile(GetWorkspaceDir() + "/" + ContextFile)
	if error != nil {
		return "", error
	}

	return GetListsPath() + "/" + listTitle[0], nil
}

// initializeDir creates the directory at folderPath and reports whether it was newly created.
func initializeDir(folderPath string) bool {
	var dirCreated = false
	errors := common.CreateFolder(folderPath)
	if errors == nil {
		dirCreated = true
	}
	return dirCreated
}

// createDefaultList creates an empty default list file in folderPath.
func createDefaultList(folderPath string) error {
	// write file default list in lists folder
	return common.WriteFileBytes(folderPath+"/"+DefaultList, nil)
}

// initializeDirs sets up the workspace directory structure, context file, and default list.
func initializeDirs(workspaceDir string) {
	// create root dir
	initializeDir(workspaceDir)

	// create context file - tracks current list. Only when missing, so re-running
	// init does not switch the user back to the default list.
	contextPath := workspaceDir + "/" + ContextFile
	if !common.FileExists(contextPath) {
		if err := common.WriteFileBytes(contextPath, []byte(DefaultList)); err != nil {
			fmt.Printf("ERROR: Unable to initialize workspace at %s. %s\n", workspaceDir, err)
			return
		}
	}

	// create lists dir
	var dirCreated = initializeDir(GetListsPath())

	// create the default list only when missing, so re-running init does not empty it
	if !common.FileExists(GetListsPath() + "/" + DefaultList) {
		if err := createDefaultList(GetListsPath()); err != nil {
			fmt.Printf("ERROR: Unable to create the default list. %s\n", err)
			return
		}
	}

	// create items dir; also repairs a workspace whose items dir is missing
	initializeDir(GetItemsPath())

	if dirCreated {
		fmt.Printf("INFO: Workspace folders created and initialized: %s\n", workspaceDir)
	} else {
		fmt.Printf("INFO: Workspace folders already initialized at location: %s\n", workspaceDir)
	}
}

// validateDirLists checks that the lists directory exists and exits if it is missing.
func validateDirLists() {
	ok := common.FolderExists(GetListsPath())
	if !ok {
		fmt.Printf("ERROR: Lists directory '%s' does not exist.  Run '%s' and try again.\n", GetListsPath(), "fl init")
		os.Exit(1)
	}
}

// validateDirItems checks that the items directory exists and exits if it is missing.
func validateDirItems() {
	ok := common.FolderExists(GetItemsPath())
	if !ok {
		fmt.Printf("ERROR: Items directory '%s' does not exist.  Run '%s' and try again.\n", GetItemsPath(), "fl init")
		os.Exit(1)
	}
}
