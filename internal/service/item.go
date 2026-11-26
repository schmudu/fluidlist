package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	strconv2 "strconv"
	"strings"
	"syscall"
	"time"

	"github.com/schmudu/fluidlist/internal/common"
)

type Status int

type Item struct {
	hash        string
	status      Status
	date        time.Time
	description string
}

const (
	StatusTodo Status = iota
	StatusInProgress
	StatusDone
)

const (
	HashFullLength        = 64
	ItemsDelimiter        = ","
	HashMinLength         = 4
	ListNumHashCharacters = 10
	Json                  = "json"
	Yaml                  = "yaml"
)

func (s Status) Status() string {
	switch s {
	case StatusTodo:
		return "0"
	case StatusInProgress:
		return "1"
	case StatusDone:
		return "2"
	default:
		return "3"
	}
}

func (s Status) ToString() string {
	switch s {
	case StatusTodo:
		return "todo"
	case StatusInProgress:
		return "in progress"
	case StatusDone:
		return "done"
	default:
		return "unknown"
	}
}

// verifies from list of hashes that the files exist
func getValidItems(hashes []string) map[string]bool {
	validItems := make(map[string]bool)
	var ok bool
	var error error
	var filePath string

	// validate file exists
	for _, hash := range hashes {
		filePath = ""
		// test if hash is full length

		if len(hash) <= HashMinLength || len(hash) > HashFullLength {
			fmt.Printf("WARNING: Skipping invalid hash %s.  Hash must be at least greater than %d and less than %d\n", hash, HashMinLength, HashFullLength)
			continue
		} else if len(hash) == HashFullLength {
			// verify file exists
			path := buildItemPath(hash)
			ok = common.FileExists(path)
		} else {
			// verify that only one file with prefix exists
			itemSubFolder, _ := getItemPath(hash)
			folderPath, filePrefix := buildItemPathShortHash(hash)
			ok, filePath, error = common.HasFileWithPrefix(folderPath, itemSubFolder, filePrefix)
			if error != nil {
				fmt.Printf("WARNING: Skipping invalid hash %s.  Error:%s\n", hash, error.Error())
				continue
			}
		}

		if ok {
			if filePath != "" {
				validItems[filePath] = true
			} else {
				// add hash to map
				validItems[hash] = true
			}
		} else {
			fmt.Printf("Item with checksum %s does not exist.  Skipping item deletion.\n", hash)
		}
	}
	return validItems
}

func RemoveItems(listPath string, hashes []string) {
	validItems := getValidItems(hashes)

	// remove items from list
	deleteItemsFromList(listPath, validItems)

}

func deleteItemsFromList(listPath string, hashes map[string]bool) {
	error := common.DeleteHashesInFile(listPath, hashes)
	if error != nil {
		fmt.Printf("Error deleting hashes: %s\n", error.Error())
		return
	}

	// delete files
	for hash, _ := range hashes {
		common.RemoveFile(buildItemPath(hash))

		// delete dir if empty
		deleteIfEmpty(filepath.Dir(buildItemPath(hash)))
	}

}

func deleteIfEmpty(dirPath string) error {
	err := os.Remove(dirPath)
	if err != nil {
		// Ignore the error if the directory is simply not empty or doesn't exist
		if errors.Is(err, syscall.ENOTEMPTY) || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return nil
}

func AddItem(title string, date string) {
	checksum := common.GetChecksum([]byte(common.CurrentTimeEpoch()))
	folder, file := getItemPath(checksum)

	// parse time
	itemDate, insertionRequired, error := common.ParseTime(date)
	if error != nil {
		fmt.Printf("ERROR: Unable to insert item due to error: %s\n", error)
		return
	}

	// completion
	status := getDefaultStatus()

	folderPath := GetItemsPath() + "/" + folder
	common.CreateFolder(folderPath)

	// write file
	common.WriteFileBytes(folderPath+"/"+file, append([]byte(itemDate.Format(time.DateOnly)+ItemsDelimiter+status.Status()+ItemsDelimiter), []byte(title)...))

	// get path to list
	listPath := GetListsPath() + "/" + "default"
	if insertionRequired {
		insertIntoFile(listPath, checksum, itemDate)
	} else {
		common.AppendToFile(listPath, checksum)
	}
}

func insertIntoFile(path string, checksum string, itemDate time.Time) error {
	fmt.Printf("Need to insert %s into file\n", itemDate)
	checksumList, error := common.ReadFile(path)
	if error != nil {
		return error
	}

	insertIndex, error := finditemIndex(itemDate, checksumList, 0, len(checksumList)-1)
	insertLine(path, insertIndex, checksum)

	return nil
}

// insertLine inserts text at a 0-based line index.
func insertLine(filePath string, lineIndex int, newLine string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")

	if lineIndex < 0 || lineIndex > len(lines) {
		return fmt.Errorf("line index %d out of range (0-%d)", lineIndex, len(lines))
	}

	// Insert the new line at the target index
	lines = slices.Insert(lines, lineIndex, newLine)

	output := strings.Join(lines, "\n")
	return os.WriteFile(filePath, []byte(output), 0644)
}

func finditemIndex(itemDate time.Time, checksumList []string, startIndex int, endIndex int) (int, error) {
	// uses binary insertion algorithm to find index to insert item
	// the insertion index is based on the item creation date
	// if checksumList is empty, then return first spot
	if len(checksumList) == 0 {
		return 0, nil
	}

	nextPotentialIndexMatch := (startIndex + endIndex) / 2

	nextPotentialDate := getItemDateFromHash(checksumList[nextPotentialIndexMatch])
	fmt.Printf("====potential index: %d date:%s\n", nextPotentialIndexMatch, nextPotentialDate)
	if nextPotentialIndexMatch == startIndex {
		if itemDate.After(nextPotentialDate) {
			return startIndex + 1, nil
		}

		return startIndex, nil
	} else if itemDate.After(nextPotentialDate) {
		// if potential index matches start index, then return
		return finditemIndex(itemDate, checksumList, nextPotentialIndexMatch, endIndex)
	}

	return finditemIndex(itemDate, checksumList, startIndex, nextPotentialIndexMatch)
}

func getItemDateFromHash(hash string) time.Time {
	item, _ := getItemObject(hash)
	return item.date
}

func ListItems(flagAll bool, flagDate bool, flagOutput string, flagSimple bool) {
	listName, error := GetContext()
	if error != nil {
		fmt.Printf("Error getting context file: %s\n", error.Error())
		return
	}
	printItems(listName, flagAll, flagDate, flagOutput, flagSimple)
}

func getItemHashes(listName string) ([]string, error) {
	return common.ReadFile(GetListsPath() + "/" + listName)
}

func printItems(listName string, flagAll bool, flagDate bool, flagOutput string, flagSimple bool) {
	hashes, error := getItemHashes(listName)
	if error != nil {
		return
	}
	printItemObjects(hashes, flagAll, flagDate, flagOutput, flagSimple)
}

func printItemObjects(hashes []string, flagAll bool, flagDate bool, flagOutput string, flagSimple bool) {
	if flagOutput == Json {
		printFormatJson(hashes, flagAll, flagDate, flagSimple)
	} else if flagOutput == Yaml {
		printFormatYaml(hashes, flagAll, flagDate, flagSimple)
	} else {
		printFormatTerminal(hashes, flagAll, flagDate, flagSimple)
	}
}

func printFormatJson(hashes []string, flagAll bool, flagDate bool, flagSimple bool) {
	fmt.Printf("{\"items\": [\n")
	for i, hash := range slices.Backward(hashes) {
		if hash != "" {
			item, _ := getItemObject(hash)

			fmt.Printf("    {")
			if flagSimple {
				fmt.Printf("\"description\":\"%s\"", item.description)
			} else {
				fmt.Printf("\"description\":\"%s\"", item.description)
				fmt.Printf(",\"sha\":\"%s\"", item.hash)

				// print date
				if flagAll || flagDate {
					fmt.Printf(",\"date\":\"%s\"", item.date)
				}
			}
			fmt.Printf("}")
			if i > 0 {
				fmt.Printf(",")
			}
			fmt.Println()
		}
	}
	fmt.Printf("]}\n")
}

func printFormatYaml(hashes []string, flagAll bool, flagDate bool, flagSimple bool) {
	fmt.Printf("items:\n")
	for _, hash := range slices.Backward(hashes) {
		if hash != "" {
			item, _ := getItemObject(hash)

			if flagSimple {
				fmt.Printf("- %s", item.description)
				fmt.Println()
			} else {
				// print title
				fmt.Printf("- title: ")
				fmt.Printf(" %s", item.description)
				fmt.Println()

				// print SHA
				fmt.Printf("  sha: ")
				printItemHash(hash, flagAll, flagSimple)
				fmt.Println()

				// print date
				if flagAll || flagDate {
					fmt.Printf("  date: ")
					printItemDate(item.date, flagAll || flagDate && !flagSimple)
					fmt.Println()
				}
			}
		}
	}
}

func buildInitialSpace(flagSimple bool) string {
	if flagSimple {
		return ""
	}
	return " "
}

func printFormatTerminal(hashes []string, flagAll bool, flagDate bool, flagSimple bool) {
	var initialSpace = buildInitialSpace(flagSimple)

	for _, hash := range slices.Backward(hashes) {
		if hash != "" {
			item, _ := getItemObject(hash)
			printItemHash(hash, flagAll, flagSimple)
			printItemDate(item.date, (flagAll || flagDate) && !flagSimple)
			printItemCompletionStatus(item.status.ToString(), flagAll && !flagSimple)
			fmt.Printf("%s%s", initialSpace, item.description)
			fmt.Println()
		}
	}
}

func printItemCompletionStatus(status string, printFlag bool) {
	if printFlag {
		fmt.Printf(" [%-11s]", status)
	}
}

func printItemDate(date time.Time, printFlag bool) {
	if printFlag {
		fmt.Printf("%3s %3s %2s %4s",
			date.Format("Mon"),
			date.Format("Nov"),
			date.Format("2"),
			date.Format("2006"))
	}
}

func printItemHash(hash string, flagAll bool, flagSimple bool) {
	if flagSimple {
		return
	} else if flagAll {
		fmt.Printf("%s%s %s", common.Green, hash, common.Reset)
	} else {
		fmt.Printf("%s%.*s %s", common.Green, ListNumHashCharacters, hash, common.Reset)
	}
}

func getItemObject(hash string) (Item, error) {
	itemPathFolder, itemPathFile := getItemPath(hash)
	path := GetItemsPath() + "/" + itemPathFolder + "/" + itemPathFile
	content, error := common.ReadFile(path)
	if error != nil {
		return Item{}, error
	}
	item := buildItem(hash, content[0])
	return item, nil
}

func buildItem(hash string, content string) Item {
	data := strings.Split(content, ",")
	date, _ := time.Parse(time.DateOnly, data[0])
	status, _ := strconv2.Atoi(data[1])
	return Item{hash: hash, status: Status(status), date: date, description: data[2]}
}

func getDefaultStatus() Status {
	return StatusDone
}

func buildItemPathShortHash(checksum string) (string, string) {
	return GetItemsPath() + "/" + checksum[0:HashMinLength], checksum[HashMinLength:]
}

func buildItemPath(checksum string) string {
	// returns folder, filename
	if len(checksum) < HashMinLength {
		return ""
	}
	return GetItemsPath() + "/" + checksum[0:HashMinLength] + "/" + checksum[HashMinLength:]
}

func getItemPath(checksum string) (string, string) {
	// returns folder, filename
	if len(checksum) < HashMinLength {
		return "", ""
	}
	return checksum[0:HashMinLength], checksum[HashMinLength:]
}
