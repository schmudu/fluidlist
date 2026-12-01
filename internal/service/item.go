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

type Item struct {
	hash    string
	status  Status
	date    time.Time
	summary string
}

const (
	HashFullLength        = 64
	ItemsDelimiter        = ","
	HashMinLength         = 4
	ListNumHashCharacters = 10
	Json                  = "json"
	Yaml                  = "yaml"
)

func EditItem(hash string, newDate string, newStatus string, newSummary string) {
	var errDate, errStatus, errSummary error
	var parsedDate time.Time
	var parsedStatus Status
	var parsedSummary string

	if len(hash) < HashMinLength {
		fmt.Println("Unable to find item using hash. Verify hash and try again.  Example usage: `fl edit <hash> -d 2026-01-007`.")
		return
	}

	fullHash, err := getFullHashFromPartial(hash)

	if err != nil {
		fmt.Printf("ERROR: Unable to find file with hash %s. %s\n", hash, err.Error())
		return
	}

	if newDate != "" {
		parsedDate, errDate = common.ParseTime(newDate)
	}

	if newStatus != "" {
		parsedStatus, errStatus = ParseStatus(newStatus)
	}

	if newSummary != "" {
		parsedSummary, errSummary = ParseSummary(newSummary)
	}

	if errDate != nil || errStatus != nil || errSummary != nil {
		fmt.Printf("ERROR: Unable to edit item.  Due to the following error(s):\n")
		if errDate != nil {
			fmt.Printf("%s\n", errDate)
		}
		if errStatus != nil {
			fmt.Printf("%s\n", errStatus)
		}
		if errSummary != nil {
			fmt.Printf("%s\n", errSummary)
		}
		return
	}
	editItem(fullHash, parsedDate, parsedStatus, parsedSummary)
}

func editItem(hash string, newDate time.Time, newStatus Status, newSummary string) {
	fmt.Printf("fullHash: %s\n", hash)
}

func getFullHashFromPartial(shortHash string) (string, error) {
	itemSubFolder, _ := getItemPath(shortHash)
	folderPath, filePrefix := buildItemPathShortHash(shortHash)
	fullHash, err := common.HasFileWithPrefix(folderPath, itemSubFolder, filePrefix)
	return fullHash, err
}

// retrieves hash from parameter. The parameter might be a full hash or might be a short one
func getFullHash(hash string) (string, error) {
	var ok bool
	var err error
	var fullHash string
	if len(hash) <= HashMinLength || len(hash) > HashFullLength {
		return "", fmt.Errorf("Invalid hash %s.  Hash must be at least greater than %d and less than %d\n", hash, HashMinLength, HashFullLength)
	} else if len(hash) == HashFullLength {
		// verify file exists
		path := buildItemPath(hash)
		ok = common.FileExists(path)
		if !ok {
			return "", fmt.Errorf("Invalid hash %s.  No matching file could be found.\n", hash)
		}
		return hash, nil
	} else {
		fullHash, err = getFullHashFromPartial(hash)
		if err != nil {
			return "", fmt.Errorf("Invalid hash %s.  No matching file could be found.\n", hash)
		}
		return fullHash, nil
	}
}

// verifies from list of hashes that the files exist
func getValidItems(hashes []string) map[string]bool {
	validItems := make(map[string]bool)
	var err error
	var fullHash string

	// validate file exists
	for _, hash := range hashes {
		fullHash, err = getFullHash(hash)

		if err != nil {
			fmt.Printf("Item with checksum %s does not exist.  Skipping item.\n", hash)
			continue
		}

		validItems[fullHash] = true
	}

	return validItems
}

func RemoveItems(listPath string, hashes []string) {
	validItems := getValidItems(hashes)
	deleteItemsFromList(listPath, validItems)
}

func deleteItemsFromList(listPath string, hashes map[string]bool) {
	err := common.DeleteHashesInFile(listPath, hashes)
	if err != nil {
		fmt.Printf("Error deleting hashes: %s\n", err.Error())
		return
	}

	// delete files
	for hash := range hashes {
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

func AddItem(summary string, date string) {
	checksum := common.GetChecksum([]byte(common.CurrentTimeEpoch()))
	folder, file := getItemPath(checksum)

	// parse time
	itemDate, err := common.ParseTime(date)
	if err != nil {
		fmt.Printf("ERROR: Unable to insert item due to error: %s\n", err)
		return
	}

	// completion
	status := getDefaultStatus()

	folderPath := GetItemsPath() + "/" + folder
	common.CreateFolder(folderPath)

	// write file
	common.WriteFileBytes(folderPath+"/"+file, append([]byte(itemDate.Format(time.DateOnly)+ItemsDelimiter+status.Status()+ItemsDelimiter), []byte(summary)...))

	// get path to list
	listPath := GetListsPath() + "/" + "default"
	if common.TimeIsInThePast(itemDate) {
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
				fmt.Printf("\"summary\":\"%s\"", item.summary)
			} else {
				fmt.Printf("\"summary\":\"%s\"", item.summary)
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
				fmt.Printf("- %s", item.summary)
				fmt.Println()
			} else {
				// print summary
				fmt.Printf("- summary: ")
				fmt.Printf(" %s", item.summary)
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
			fmt.Printf("%s%s", initialSpace, item.summary)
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
	return Item{hash: hash, status: Status(status), date: date, summary: data[2]}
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
