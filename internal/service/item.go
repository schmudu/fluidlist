package service

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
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

var hashPattern = regexp.MustCompile("^[0-9a-f]+$")

// EditItem validates the target hash and new field values, then updates the matching item.
func EditItem(hash string, newDate string, newStatus string, newSummary string) error {
	fullHash, err := getFullHash(hash)
	if err != nil {
		return err
	}

	// The hash lookup searches every list, so only allow items in the current list;
	// otherwise a date edit would insert the item into this list as well.
	listPath, err := GetCurrentListPath()
	if err != nil {
		return fmt.Errorf("Unable to find current list. %s", err.Error())
	}
	inList, err := listContainsHash(listPath, fullHash)
	if err != nil {
		return fmt.Errorf("Unable to read current list. %s", err.Error())
	}
	if !inList {
		return fmt.Errorf("Item %s is not in the current list.", hash)
	}

	errList, parsedDate, parsedStatus, parsedSummary := validateItemAttributes(newDate, newStatus, newSummary)

	if len(errList) != 0 {
		message := fmt.Sprintf("Unable to edit item hash %s. Due to the following errors:", hash)
		for _, err := range errList {
			message += fmt.Sprintf("\n- %s", err)
		}
		return errors.New(message)
	}
	err = editItem(fullHash, parsedDate, parsedStatus, parsedSummary)
	if err != nil {
		return fmt.Errorf("Unable to edit item %s. %s", hash, err.Error())
	}

	if newDate != "" {
		hashesToDelete := map[string]bool{
			fullHash: true,
		}

		// step 1 - remove hash from current list
		if err := common.DeleteHashesInFile(listPath, hashesToDelete); err != nil {
			return fmt.Errorf("Item %s was updated but could not be moved to its new date in the list. %s", hash, err.Error())
		}

		// step 2 - insert hash into file
		if err := insertIntoFile(listPath, fullHash, parsedDate); err != nil {
			return fmt.Errorf("Item %s was removed from the list but could not be re-inserted. Its full hash is %s. %s", hash, fullHash, err.Error())
		}
	}
	return nil
}

// listContainsHash reports whether the list file at listPath contains hash.
func listContainsHash(listPath string, hash string) (bool, error) {
	lines, err := common.ReadFile(listPath)
	if err != nil {
		return false, err
	}
	return slices.Contains(lines, hash), nil
}

func validateItemAttributes(newDate string, newStatus string, newSummary string) ([]error, time.Time, Status, string) {
	var errList []error
	var parsedDate time.Time
	var parsedStatus Status = -1
	var parsedSummary string
	var errDate, errStatus, errSummary error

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
		if errDate != nil {
			errList = append(errList, errDate)
		}
		if errStatus != nil {
			errList = append(errList, errStatus)
		}
		if errSummary != nil {
			errList = append(errList, errSummary)
		}
	}

	return errList, parsedDate, parsedStatus, parsedSummary
}

// editItem applies parsed updates to the item identified by hash.
func editItem(hash string, newDate time.Time, newStatus Status, newSummary string) error {
	var newContent string
	currentItem, err := getItemObject(hash)
	folder, file := getItemPath(hash)
	folderPath := GetItemsPath() + "/" + folder
	if err != nil {
		return err
	}

	// update date if necessary
	if !newDate.IsZero() {
		newContent += newDate.Format(time.DateOnly)
	} else {
		newContent += currentItem.date.Format(time.DateOnly)
	}
	newContent += ItemsDelimiter

	// update status if necessary
	if newStatus.IsValid() {
		newContent += newStatus.Status()
	} else {
		newContent += currentItem.status.Status()
	}
	newContent += ItemsDelimiter

	// update summary if necessary
	if newSummary != "" {
		newContent += newSummary
	} else {
		newContent += currentItem.summary
	}
	return common.WriteFileBytes(folderPath+"/"+file, []byte(newContent))
}

// getFullHashFromPartial resolves a partial item hash prefix to its full checksum.
func getFullHashFromPartial(shortHash string) (string, error) {
	itemSubFolder, _ := getItemPath(shortHash)
	folderPath, filePrefix := buildItemPathShortHash(shortHash)
	fullHash, err := common.HasFileWithPrefix(folderPath, itemSubFolder, filePrefix)
	return fullHash, err
}

// getFullHash validates hash and resolves a full or partial hash to an existing full item hash.
func getFullHash(hash string) (string, error) {
	if err := validateHash(hash); err != nil {
		return "", err
	}
	if len(hash) == HashFullLength {
		// verify file exists
		if !common.FileExists(buildItemPath(hash)) {
			return "", fmt.Errorf("Invalid hash %s.  No matching item could be found.", hash)
		}
		return hash, nil
	}
	fullHash, err := getFullHashFromPartial(hash)
	if errors.Is(err, os.ErrNotExist) {
		// no item folder for this prefix
		return "", fmt.Errorf("Invalid hash %s.  No matching item could be found.", hash)
	} else if err != nil {
		return "", fmt.Errorf("Invalid hash %s.  %s.", hash, err)
	}
	return fullHash, nil
}

// validateHash checks that hash is a full or partial item hash: lowercase hex and
// between HashMinLength and HashFullLength characters. Hashes are turned into file
// paths, so this also keeps input such as "../x" away from the filesystem.
func validateHash(hash string) error {
	if len(hash) < HashMinLength || len(hash) > HashFullLength {
		return fmt.Errorf("Invalid hash %s.  Hash must be between %d and %d characters.", hash, HashMinLength, HashFullLength)
	}
	if !hashPattern.MatchString(hash) {
		return fmt.Errorf("Invalid hash %s.  Hash may only contain the characters 0-9 and a-f.", hash)
	}
	return nil
}

// getValidItems resolves each hash in hashes and returns the set of full hashes that exist and are in listHashes.
// Skipped hashes are reported on stderr and counted in the second return value.
func getValidItems(hashes []string, listHashes map[string]bool) (map[string]bool, int) {
	validItems := make(map[string]bool)
	skipped := 0
	var err error
	var fullHash string

	// validate file exists
	for _, hash := range hashes {
		fullHash, err = getFullHash(hash)

		if err != nil {
			fmt.Fprintf(os.Stderr, "%s  Skipping item.\n", err)
			skipped++
			continue
		}

		// The hash lookup searches every list, so only allow items in this list;
		// otherwise rm would delete an item another list still points to.
		if !listHashes[fullHash] {
			fmt.Fprintf(os.Stderr, "Item with checksum %s is not in the current list.  Skipping item.\n", hash)
			skipped++
			continue
		}

		validItems[fullHash] = true
	}

	return validItems, skipped
}

// RemoveItems removes all valid items matching hashes from listPath and deletes their files.
// It returns an error if any hash was skipped, after removing the others.
func RemoveItems(listPath string, hashes []string) error {
	listLines, err := common.ReadFile(listPath)
	if err != nil {
		return fmt.Errorf("Unable to read current list. %s", err)
	}
	listHashes := make(map[string]bool, len(listLines))
	for _, line := range listLines {
		listHashes[line] = true
	}

	validItems, skipped := getValidItems(hashes, listHashes)
	if err := deleteItemsFromList(listPath, validItems); err != nil {
		return err
	}
	if skipped > 0 {
		return fmt.Errorf("%d of %d items could not be removed", skipped, len(hashes))
	}
	return nil
}

// deleteItemsFromList deletes the specified hashes from listPath and removes their item files and empty directories.
func deleteItemsFromList(listPath string, hashes map[string]bool) error {
	// Delete item files first and only drop the hashes that were deleted from the
	// list, so an item whose file could not be deleted stays listed.
	// An already-missing item file counts as deleted.
	var errs []error
	deleted := make(map[string]bool, len(hashes))
	for hash := range hashes {
		if err := common.RemoveFile(buildItemPath(hash)); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("unable to delete item %s: %w", hash, err))
			continue
		}
		deleted[hash] = true

		// delete dir if empty
		deleteIfEmpty(filepath.Dir(buildItemPath(hash)))
	}

	if err := common.DeleteHashesInFile(listPath, deleted); err != nil {
		errs = append(errs, fmt.Errorf("unable to remove items from list: %w", err))
	}
	return errors.Join(errs...)
}

// deleteIfEmpty removes dirPath if it exists and is empty.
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

// AddItem creates a new item with the given summary, date, and kanban status and adds it to the current list.
// An empty kanbanStatus falls back to the default status.
func AddItem(summary string, date string, kanbanStatus string) error {
	checksum, err := newItemHash()
	if err != nil {
		return fmt.Errorf("Unable to generate item hash due to error: %s", err)
	}
	folder, file := getItemPath(checksum)

	// parse time
	itemDate, err := common.ParseTime(date)
	if err != nil {
		return fmt.Errorf("Unable to insert item due to error: %s", err)
	}

	if _, err := ParseSummary(summary); err != nil {
		return fmt.Errorf("Unable to insert item due to error: %s", err)
	}

	status, err := parseStatusOrDefault(kanbanStatus)
	if err != nil {
		return fmt.Errorf("Unable to insert item due to error: %s", err)
	}

	// get path to list
	listPath, err := GetCurrentListPath()
	if err != nil {
		return fmt.Errorf("Unable to find current list. %s", err.Error())
	}

	folderPath := GetItemsPath() + "/" + folder
	if err := common.CreateFolder(folderPath); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("Unable to create item folder. %s", err)
	}

	// write file
	content := append([]byte(itemDate.Format(time.DateOnly)+ItemsDelimiter+status.Status()+ItemsDelimiter), []byte(summary)...)
	if err := common.WriteFileBytes(folderPath+"/"+file, content); err != nil {
		return fmt.Errorf("Unable to save item. %s", err)
	}

	if err := insertIntoFile(listPath, checksum, itemDate); err != nil {
		return fmt.Errorf("Item was saved but could not be added to the current list. Its full hash is %s. %s", checksum, err)
	}
	return nil
}

// newItemHash returns a unique hash for a new item. It hashes random bytes
// rather than the current time, which collided for items added in the same second.
func newItemHash() (string, error) {
	seed := make([]byte, 32)
	if _, err := rand.Read(seed); err != nil {
		return "", err
	}
	return common.GetChecksum(seed), nil
}

// insertIntoFile inserts checksum into the list file at path in chronological order by itemDate.
func insertIntoFile(path string, checksum string, itemDate time.Time) error {
	checksumList, err := common.ReadFile(path)
	if err != nil {
		return err
	}

	insertIndex := findItemIndex(itemDate, checksumList, getItemDateFromHash)
	return insertLine(path, insertIndex, checksum)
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

// findItemIndex returns the index at which an item dated itemDate should be inserted
// into checksumList to keep it in chronological order. The new item goes after every
// item on the same day, so same-day items stay in the order they were added.
// dateOf looks up the date of the item with the given hash.
func findItemIndex(itemDate time.Time, checksumList []string, dateOf func(string) time.Time) int {
	// Stored dates have no time of day and parse as midnight UTC, so compare by day only.
	itemDay := truncateToDay(itemDate)
	return sort.Search(len(checksumList), func(i int) bool {
		return dateOf(checksumList[i]).After(itemDay)
	})
}

// truncateToDay returns date's calendar day in the same form stored item dates are parsed into.
func truncateToDay(date time.Time) time.Time {
	day, _ := time.Parse(time.DateOnly, date.Format(time.DateOnly))
	return day
}

// getItemDateFromHash loads the item identified by hash and returns its date.
func getItemDateFromHash(hash string) time.Time {
	item, _ := getItemObject(hash)
	return item.date
}

// ListItems prints the items in the current context list using the specified formatting flags.
func ListItems(flagAll bool, flagDate bool, flagKanbanStatus bool, flagFullHash bool, flagOutput string, flagSimple bool) error {
	listName, err := GetContext()
	if err != nil {
		return fmt.Errorf("Unable to find current list. %s", err)
	}
	return printItems(listName, flagAll, flagDate, flagKanbanStatus, flagFullHash, flagOutput, flagSimple)
}

// getItemHashes reads and returns all item hashes stored in listName.
func getItemHashes(listName string) ([]string, error) {
	return common.ReadFile(GetListsPath() + "/" + listName)
}

// printItems loads item hashes for listName and prints them using the requested formatting options.
func printItems(listName string, flagAll bool, flagDate bool, flagKanbanStatus bool, flagFullHash bool, flagOutput string, flagSimple bool) error {
	hashes, err := getItemHashes(listName)
	if err != nil {
		return fmt.Errorf("Unable to read list '%s'. %s", listName, err)
	}
	return printItemObjects(hashes, flagAll, flagDate, flagKanbanStatus, flagFullHash, flagOutput, flagSimple)
}

// printItemObjects dispatches item output formatting to JSON, YAML, or terminal output.
func printItemObjects(hashes []string, flagAll bool, flagDate bool, flagKanbanStatus bool, flagFullHash bool, flagOutput string, flagSimple bool) error {
	if flagOutput == Json {
		return printFormatJson(hashes, flagAll, flagDate, flagKanbanStatus, flagSimple)
	} else if flagOutput == Yaml {
		return printFormatYaml(hashes, flagAll, flagDate, flagKanbanStatus, flagFullHash, flagSimple)
	}
	printFormatTerminal(hashes, flagAll, flagDate, flagKanbanStatus, flagFullHash, flagSimple)
	return nil
}

// printFormatJson prints the items corresponding to hashes in JSON format.
func printFormatJson(hashes []string, flagAll bool, flagDate bool, flagKanbanStatus bool, flagSimple bool) error {
	items := loadListItems(hashes)

	output, err := formatItemsJson(items, flagAll, flagDate, flagKanbanStatus, flagSimple)
	if err != nil {
		return fmt.Errorf("Unable to format items as JSON. %s", err)
	}
	fmt.Println(output)
	return nil
}

// jsonItem is the JSON shape of an item; fields left empty by the flags are omitted.
type jsonItem struct {
	Summary string `json:"summary"`
	Sha     string `json:"sha,omitempty"`
	Date    string `json:"date,omitempty"`
	Status  string `json:"status,omitempty"`
}

// formatItemsJson returns items as a JSON document, using encoding/json so summaries are escaped.
func formatItemsJson(items []Item, flagAll bool, flagDate bool, flagKanbanStatus bool, flagSimple bool) (string, error) {
	jsonItems := make([]jsonItem, 0, len(items))
	for _, item := range items {
		entry := jsonItem{Summary: item.summary}
		if !flagSimple {
			entry.Sha = item.hash
			if flagAll || flagDate {
				entry.Date = item.date.Format(time.DateOnly)
			}
			if flagAll || flagKanbanStatus {
				entry.Status = item.status.ToString()
			}
		}
		jsonItems = append(jsonItems, entry)
	}

	output, err := json.MarshalIndent(map[string][]jsonItem{"items": jsonItems}, "", "    ")
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// printFormatYaml prints the items corresponding to hashes in YAML format.
func printFormatYaml(hashes []string, flagAll bool, flagDate bool, flagKanbanStatus bool, flagFullHash bool, flagSimple bool) error {
	items := loadListItems(hashes)

	output, err := formatItemsYaml(items, flagAll, flagDate, flagKanbanStatus, flagFullHash, flagSimple)
	if err != nil {
		return fmt.Errorf("Unable to format items as YAML. %s", err)
	}
	fmt.Print(output)
	return nil
}

// formatItemsYaml returns items as a YAML document. Every value is written as a
// double-quoted string so summaries containing YAML syntax (": ", "#", leading "-")
// and all-digit short hashes are read back as plain strings.
func formatItemsYaml(items []Item, flagAll bool, flagDate bool, flagKanbanStatus bool, flagFullHash bool, flagSimple bool) (string, error) {
	if len(items) == 0 {
		return "items: []\n", nil
	}

	var output strings.Builder
	output.WriteString("items:\n")
	for _, item := range items {
		summary, err := yamlQuote(item.summary)
		if err != nil {
			return "", err
		}
		if flagSimple {
			fmt.Fprintf(&output, "- %s\n", summary)
			continue
		}
		fmt.Fprintf(&output, "- summary: %s\n", summary)

		hash := item.hash
		if !(flagAll || flagFullHash) && len(hash) > ListNumHashCharacters {
			hash = hash[:ListNumHashCharacters]
		}
		fmt.Fprintf(&output, "  sha: \"%s\"\n", hash)

		if flagAll || flagDate {
			fmt.Fprintf(&output, "  date: \"%s\"\n", formatItemDate(item.date))
		}
		if flagAll || flagKanbanStatus {
			fmt.Fprintf(&output, "  status: \"%s\"\n", item.status.ToString())
		}
	}
	return output.String(), nil
}

// yamlQuote returns value as a double-quoted YAML string. YAML's double-quoted
// style accepts JSON string escapes, so encoding/json does the escaping.
func yamlQuote(value string) (string, error) {
	var buffer strings.Builder
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buffer.String(), "\n"), nil
}

// buildInitialSpace returns the leading separator string for an item summary based on flagSimple.
func buildInitialSpace(flagSimple bool) string {
	if flagSimple {
		return ""
	}
	return " "
}

// printFormatTerminal prints the items corresponding to hashes in human-readable terminal format.
func printFormatTerminal(hashes []string, flagAll bool, flagDate bool, flagKanbanStatus bool, flagFullHash bool, flagSimple bool) {
	var initialSpace = buildInitialSpace(flagSimple)

	for _, item := range loadListItems(hashes) {
		printItemHash(item.hash, flagAll || flagFullHash, flagSimple)
		printItemDate(item.date, (flagAll || flagDate) && !flagSimple)
		printItemCompletionStatus(item.status.ToString(), (flagAll || flagKanbanStatus) && !flagSimple)
		fmt.Printf("%s%s", initialSpace, item.summary)
		fmt.Println()
	}
}

// loadListItems returns the items for hashes, newest first. An item that cannot be
// read is skipped with a warning on stderr, so JSON and YAML on stdout stay valid.
func loadListItems(hashes []string) []Item {
	var items []Item
	for _, hash := range slices.Backward(hashes) {
		if hash == "" {
			continue
		}
		item, err := getItemObject(hash)
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: Skipping item %s because it could not be read. %s\n", hash, err)
			continue
		}
		items = append(items, item)
	}
	return items
}

// printItemCompletionStatus prints the formatted completion status when printFlag is true.
func printItemCompletionStatus(status string, printFlag bool) {
	if printFlag {
		fmt.Printf(" [%-11s]", status)
	}
}

// printItemDate prints the formatted item date when printFlag is true.
func printItemDate(date time.Time, printFlag bool) {
	if printFlag {
		fmt.Print(formatItemDate(date))
	}
}

// formatItemDate returns date in the list display form, e.g. "Wed Dec  9 2026".
func formatItemDate(date time.Time) string {
	return fmt.Sprintf("%3s %3s %2s %4s",
		date.Format("Mon"),
		date.Format("Jan"),
		date.Format("2"),
		date.Format("2006"))
}

// printItemHash prints the full or abbreviated colored item hash unless flagSimple is true.
func printItemHash(hash string, flagFullHash bool, flagSimple bool) {
	if flagSimple {
		return
	} else if flagFullHash {
		fmt.Printf("%s%s %s", common.Green, hash, common.Reset)
	} else {
		fmt.Printf("%s%.*s %s", common.Green, ListNumHashCharacters, hash, common.Reset)
	}
}

// getItemObject reads the item file for hash and parses it into an Item.
func getItemObject(hash string) (Item, error) {
	itemPathFolder, itemPathFile := getItemPath(hash)
	path := GetItemsPath() + "/" + itemPathFolder + "/" + itemPathFile
	content, err := common.ReadFile(path)
	if err != nil {
		return Item{}, err
	}
	if len(content) == 0 {
		return Item{}, errors.New("item file is empty")
	}
	return buildItem(hash, content[0])
}

// buildItem parses a comma-delimited item record into an Item struct.
func buildItem(hash string, content string) (Item, error) {
	// Limit to 3 fields so commas inside the summary stay part of it.
	data := strings.SplitN(content, ItemsDelimiter, 3)
	if len(data) < 3 {
		return Item{}, fmt.Errorf("item file is malformed: expected date, status and summary")
	}
	date, err := time.Parse(time.DateOnly, data[0])
	if err != nil {
		return Item{}, fmt.Errorf("item file has an invalid date %q", data[0])
	}
	status, err := strconv2.Atoi(data[1])
	if err != nil || !Status(status).IsValid() {
		return Item{}, fmt.Errorf("item file has an invalid status %q", data[1])
	}
	return Item{hash: hash, status: Status(status), date: date, summary: data[2]}, nil
}

// parseStatusOrDefault parses status, returning the default status when status is empty.
func parseStatusOrDefault(status string) (Status, error) {
	if status == "" {
		return getDefaultStatus(), nil
	}
	return ParseStatus(status)
}

// getDefaultStatus returns the default Status assigned to new items.
func getDefaultStatus() Status {
	return StatusDone
}

// buildItemPathShortHash returns the item subfolder path and filename prefix for a short checksum.
func buildItemPathShortHash(checksum string) (string, string) {
	return GetItemsPath() + "/" + checksum[0:HashMinLength], checksum[HashMinLength:]
}

// buildItemPath returns the full filesystem path to the item file for checksum.
func buildItemPath(checksum string) string {
	// returns folder, filename
	if len(checksum) < HashMinLength {
		return ""
	}
	return GetItemsPath() + "/" + checksum[0:HashMinLength] + "/" + checksum[HashMinLength:]
}

// getItemPath splits checksum into its item subfolder name and filename.
func getItemPath(checksum string) (string, string) {
	// returns folder, filename
	if len(checksum) < HashMinLength {
		return "", ""
	}
	return checksum[0:HashMinLength], checksum[HashMinLength:]
}
