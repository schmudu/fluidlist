package service

import (
	"fmt"
	"os"
	"regexp"

	"github.com/schmudu/fluidlist/internal/common"
)

const (
	ListNamePattern = "^[A-Za-z0-9_-]+$"
)

var listNameRegex = regexp.MustCompile(ListNamePattern)

// PrintLists prints every available list, marking the list in the current context with an asterisk.
func PrintLists() {
	// Still show the lists when the context is unreadable: the names are what the
	// user needs to fix it with 'fl list use <name>'. No list is marked current.
	currentList, err := GetContext()
	if err != nil {
		fmt.Printf("WARNING: Unable to read the current list. %s\n", err.Error())
	}

	listNames, err := getListNames()
	if err != nil {
		fmt.Printf("ERROR: Unable to read lists directory. %s\n", err.Error())
		return
	}

	for _, listName := range listNames {
		if listName == currentList {
			fmt.Printf("* %s%s%s\n", common.Green, listName, common.Reset)
		} else {
			fmt.Printf("  %s\n", listName)
		}
	}
}

// AddList creates a new empty list named listName.
func AddList(listName string) {
	if err := validateListName(listName); err != nil {
		fmt.Printf("ERROR: Unable to add list. %s\n", err.Error())
		return
	}
	if listExists(listName) {
		fmt.Printf("ERROR: List '%s' already exists.\n", listName)
		return
	}

	if err := common.WriteFileBytes(buildListPath(listName), nil); err != nil {
		fmt.Printf("ERROR: Unable to add list '%s'. %s\n", listName, err)
		return
	}
	fmt.Printf("INFO: List '%s' created.\n", listName)
}

// UseList sets listName as the list in the current context.
func UseList(listName string) {
	if !listExists(listName) {
		fmt.Printf("ERROR: List '%s' does not exist.  Run '%s' to see available lists.\n", listName, "fl list")
		return
	}

	err := SetContext(listName)
	if err != nil {
		fmt.Printf("ERROR: Unable to switch to list '%s'. %s\n", listName, err.Error())
		return
	}
	fmt.Printf("INFO: Switched to list '%s'.\n", listName)
}

// DeleteList removes listName along with all items it contains.  The list in the current context cannot be deleted.
func DeleteList(listName string) {
	if !listExists(listName) {
		fmt.Printf("ERROR: List '%s' does not exist.  Run '%s' to see available lists.\n", listName, "fl list")
		return
	}

	currentList, err := GetContext()
	if err != nil {
		fmt.Printf("ERROR: Unable to read context file. %s\n", err.Error())
		return
	}
	if listName == currentList {
		fmt.Printf("ERROR: Unable to delete list '%s' because it is currently in use.  Run '%s' to switch lists and try again.\n", listName, "fl list use <name>")
		return
	}

	// delete items belonging to the list
	hashes, err := getItemHashes(listName)
	if err != nil {
		fmt.Printf("ERROR: Unable to read list '%s'. %s\n", listName, err.Error())
		return
	}
	itemsToDelete := make(map[string]bool)
	for _, hash := range hashes {
		if hash != "" {
			itemsToDelete[hash] = true
		}
	}
	// Keep the list file if its items could not all be deleted, so the items left
	// in it are still reachable and the delete can be retried.
	if err := deleteItemsFromList(buildListPath(listName), itemsToDelete); err != nil {
		fmt.Printf("ERROR: Unable to delete list '%s'. %s\n", listName, err)
		return
	}

	// delete list file
	if err := common.RemoveFile(buildListPath(listName)); err != nil {
		fmt.Printf("ERROR: Deleted the items in list '%s' but unable to delete the list itself. %s\n", listName, err)
		return
	}
	fmt.Printf("INFO: List '%s' deleted.\n", listName)
}

// RenameList renames oldName to newName, updating the current context if oldName is in use.
func RenameList(oldName string, newName string) {
	if !listExists(oldName) {
		fmt.Printf("ERROR: List '%s' does not exist.  Run '%s' to see available lists.\n", oldName, "fl list")
		return
	}
	if err := validateListName(newName); err != nil {
		fmt.Printf("ERROR: Unable to rename list. %s\n", err.Error())
		return
	}
	if listExists(newName) {
		fmt.Printf("ERROR: List '%s' already exists.\n", newName)
		return
	}

	currentList, err := GetContext()
	if err != nil {
		fmt.Printf("ERROR: Unable to read context file. %s\n", err.Error())
		return
	}

	err = common.RenameFile(buildListPath(oldName), buildListPath(newName))
	if err != nil {
		fmt.Printf("ERROR: Unable to rename list '%s'. %s\n", oldName, err.Error())
		return
	}

	// keep context pointing at the renamed list
	if oldName == currentList {
		err = SetContext(newName)
		if err != nil {
			fmt.Printf("ERROR: List renamed but unable to update context. %s\n", err.Error())
			return
		}
	}
	fmt.Printf("INFO: List '%s' renamed to '%s'.\n", oldName, newName)
}

// getListNames returns the names of all list files in the lists directory in alphabetical order.
func getListNames() ([]string, error) {
	var listNames []string
	entries, err := os.ReadDir(GetListsPath())
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		// !entry.IsDir() ensures we only match files, not subdirectories
		if !entry.IsDir() {
			listNames = append(listNames, entry.Name())
		}
	}
	return listNames, nil
}

// validateListName verifies that listName is non-empty and only contains letters, numbers, dashes, or underscores.
func validateListName(listName string) error {
	if !listNameRegex.MatchString(listName) {
		return fmt.Errorf("Invalid list name '%s'.  List names may only contain letters, numbers, '-', or '_'.", listName)
	}
	return nil
}

// listExists reports whether a list named listName exists in the lists directory.
func listExists(listName string) bool {
	if validateListName(listName) != nil {
		return false
	}
	return common.FileExists(buildListPath(listName))
}

// buildListPath returns the full filesystem path to the list file for listName.
func buildListPath(listName string) string {
	return GetListsPath() + "/" + listName
}
