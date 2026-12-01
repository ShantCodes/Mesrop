package dictionary

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Dictionary holds a collection of valid Armenian words.
type Dictionary struct {
	words map[string]struct{}
}

// New creates a new Dictionary instance.
func New() *Dictionary {
	return &Dictionary{
		words: make(map[string]struct{}),
	}
}

// Load populates the dictionary from a plain text file where each line is a word.
// It handles duplicate entries, empty lines, and performs Unicode normalization.
func (d *Dictionary) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open dictionary file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	duplicates := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		normalized := Normalize(line)
		if _, exists := d.words[normalized]; exists {
			duplicates++
			continue
		}

		d.words[normalized] = struct{}{}
		count++
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading dictionary file: %w", err)
	}

	fmt.Printf("Loaded %d words from %s (found %d duplicates)\n", count, path, duplicates)
	return nil
}

// Contains returns true if the word exists in the dictionary.
func (d *Dictionary) Contains(word string) bool {
	normalized := Normalize(word)
	_, exists := d.words[normalized]
	return exists
}

// Stats returns basic information about the dictionary.
func (d *Dictionary) Stats() DictionaryStats {
	return DictionaryStats{
		TotalWords: len(d.words),
	}
}

// DictionaryStats holds information about the dictionary's contents.
type DictionaryStats struct {
	TotalWords int
}
