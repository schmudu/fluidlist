package common

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

// GetChecksumFilepath is a placeholder for resolving a file path from a checksum.
func GetChecksumFilepath(checksum string) {

}

// WriteFileBytes writes content to the file at path, replacing any existing content.
func WriteFileBytes(path string, content []byte) error {
	if err := os.WriteFile(path, content, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return nil
}

// FileExists reports whether path exists and is a regular file rather than a directory.
func FileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		// Covers errors other than "not exist" too, such as permission denied,
		// where info is nil.
		return false
	}
	return !info.IsDir()
}

// RemoveFileWithPrefix deletes all regular files in dir whose names start with prefix.
func RemoveFileWithPrefix(dir string, prefix string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		// !entry.IsDir() ensures we only match files, not subdirectories
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
			err = os.Remove(dir + "/" + entry.Name())
			if err != nil {
				fmt.Printf("Error removing file: %s\n", err)
			}
		}
	}
}

// HasFileWithPrefix verifies that exactly one regular file in dir starts with prefix and returns subFolder concatenated with its filename.
func HasFileWithPrefix(dir string, subFolder string, prefix string) (string, error) {
	var matches []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		// !entry.IsDir() ensures we only match files, not subdirectories
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
			matches = append(matches, subFolder+entry.Name())
		}
	}

	// only return true if there is one match
	// return false if there is one or more
	if len(matches) == 1 {
		return matches[0], nil
	} else if len(matches) > 1 {
		return "", errors.New(fmt.Sprintf("Multiple matches found for prefix %s", prefix))
	} else {
		return "", errors.New(fmt.Sprintf("No match found for prefix %s", prefix))
	}
}

// AppendToFile appends content followed by a newline to path, creating the file if it does not exist.
func AppendToFile(path string, content string) error {
	// Open the file in append mode, creating it if it doesn't exist
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	// Append text to the file
	if _, err := f.WriteString(content + "\n"); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// ReadFile reads the file at path and returns its contents split into lines.
func ReadFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// CreateFolder creates a new directory at path with default permissions.
func CreateFolder(path string) error {
	err := os.Mkdir(path, os.ModePerm)
	if err != nil {
		return err
	}
	return nil
}

// FolderExists reports whether path exists and is a directory.
func FolderExists(path string) bool {
	info, err := os.Stat(path)
	if err == nil {
		// The path exists, now check if it's actually a directory
		if info.IsDir() {
			return true
		}
	}
	return false
}

// RemoveFile deletes the file at path and returns any error encountered.
func RemoveFile(path string) error {
	err := os.Remove(path)
	if err != nil {
		fmt.Println("Error deleting file:", err)
		return err
	}
	return nil
}

// DeleteHashesInFile removes any lines from filePath that match a key in hashes.
func DeleteHashesInFile(filePath string, hashes map[string]bool) error {
	// if line in file matches then delete it
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	var updatedLines []string

	for _, line := range lines {
		if !hashes[line] {
			updatedLines = append(updatedLines, line)
		}
	}

	output := strings.Join(updatedLines, "\n")
	return os.WriteFile(filePath, []byte(output), 0644)
}

// RenameFile moves the file at oldPath to newPath and returns any error encountered.
func RenameFile(oldPath string, newPath string) error {
	return os.Rename(oldPath, newPath)
}
