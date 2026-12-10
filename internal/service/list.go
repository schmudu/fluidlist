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
func PrintLists() error {
	// Still show the lists when the context is unreadable: the names are what the
	// user needs to fix it with 'fl list use <name>'. No list is marked current.
	currentList, err := GetContext()
	if err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: Unable to read the current list. %s\n", err.Error())
	}

	listNames, err := getListNames()
	if err != nil {
		return fmt.Errorf("Unable to read lists directory. %s", err.Error())
	}

	for _, listName := range listNames {
		if listName == currentList {
			fmt.Printf("* %s%s%s\n", common.Green, listName, common.Reset)
		} else {
			fmt.Printf("  %s\n", listName)
		}
	}
	return nil
}

// AddList creates a new empty list named listName.
func AddList(listName string) error {
	if err := validateListName(listName); err != nil {
		return fmt.Errorf("Unable to add list. %s", err.Error())
	}
	if listExists(listName) {
		return fmt.Errorf("List '%s' already exists.", listName)
	}

	if err := common.WriteFileBytes(buildListPath(listName), nil); err != nil {
		return fmt.Errorf("Unable to add list '%s'. %s", listName, err)
	}
	fmt.Printf("INFO: List '%s' created.\n", listName)
	return nil
}

// UseList sets listName as the list in the current context.
func UseList(listName string) error {
	if !listExists(listName) {
		return fmt.Errorf("List '%s' does not exist.  Run '%s' to see available lists.", listName, "fl list")
	}

	err := SetContext(listName)
	if err != nil {
		return fmt.Errorf("Unable to switch to list '%s'. %s", listName, err.Error())
	}
	fmt.Printf("INFO: Switched to list '%s'.\n", listName)
	return nil
}

// DeleteList removes listName along with all items it contains.  The list in the current context cannot be deleted.
func DeleteList(listName string) error {
	if !listExists(listName) {
		return fmt.Errorf("List '%s' does not exist.  Run '%s' to see available lists.", listName, "fl list")
	}

	currentList, err := GetContext()
	if err != nil {
		return fmt.Errorf("Unable to read context file. %s", err.Error())
	}
	if listName == currentList {
		return fmt.Errorf("Unable to delete list '%s' because it is currently in use.  Run '%s' to switch lists and try again.", listName, "fl list use <name>")
	}

	// delete items belonging to the list
	hashes, err := getItemHashes(listName)
	if err != nil {
		return fmt.Errorf("Unable to read list '%s'. %s", listName, err.Error())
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
		return fmt.Errorf("Unable to delete list '%s'. %s", listName, err)
	}

	// delete list file
	if err := common.RemoveFile(buildListPath(listName)); err != nil {
		return fmt.Errorf("Deleted the items in list '%s' but unable to delete the list itself. %s", listName, err)
	}
	fmt.Printf("INFO: List '%s' deleted.\n", listName)
	return nil
}

// RenameList renames oldName to newName, updating the current context if oldName is in use.
func RenameList(oldName string, newName string) error {
	if !listExists(oldName) {
		return fmt.Errorf("List '%s' does not exist.  Run '%s' to see available lists.", oldName, "fl list")
	}
	if err := validateListName(newName); err != nil {
		return fmt.Errorf("Unable to rename list. %s", err.Error())
	}
	if listExists(newName) {
		return fmt.Errorf("List '%s' already exists.", newName)
	}

	currentList, err := GetContext()
	if err != nil {
		return fmt.Errorf("Unable to read context file. %s", err.Error())
	}

	err = common.RenameFile(buildListPath(oldName), buildListPath(newName))
	if err != nil {
		return fmt.Errorf("Unable to rename list '%s'. %s", oldName, err.Error())
	}

	// keep context pointing at the renamed list
	if oldName == currentList {
		err = SetContext(newName)
		if err != nil {
			return fmt.Errorf("List renamed but unable to update context. %s", err.Error())
		}
	}
	fmt.Printf("INFO: List '%s' renamed to '%s'.\n", oldName, newName)
	return nil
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
