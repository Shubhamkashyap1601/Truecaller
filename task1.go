/*
Assignment Submission: Truecaller

Note:
- Implemented sequentially without concurrency for simplicity and clarity.
- Focused on correctness, clean structure, and readability.
- I plan to optimize and explore concurrency in Go in the future.
*/



package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Global map to store word frequencies across all files
var wordFreq = make(map[string]int)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <directory> [topN]")
		return
	}
	root := os.Args[1]

	topN := 10
	if len(os.Args) >= 3 {
		if n, err := strconv.Atoi(os.Args[2]); err == nil && n > 0 {
			topN = n
		} else {
			fmt.Println("Invalid topN value, using default 10")
		}
	}

	fmt.Println(root)

	// Task 1
	// File scanner
	err := printTree(root, 1)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// Task 2
	// Word frequency counter:
	printTopWords(wordFreq, topN)
}

// Task 1
func printTree(path string, level int) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	indent := strings.Repeat("   ", level)

	for _, entry := range entries {
		fullPath := filepath.Join(path, entry.Name())
		if entry.IsDir() {
			fmt.Println(indent + entry.Name())
			printTree(fullPath, level+1)
		} else if filepath.Ext(entry.Name()) == ".txt" {
			lines, localFreq, err := processFile(fullPath)
			if err != nil {
				fmt.Println(indent+"-", entry.Name(), "(error reading file)")
			} else {
				fmt.Printf("%s-%s (%d lines)\n", indent, entry.Name(), lines)
				// Merge local word frequencies into global map
				for w, c := range localFreq {
					wordFreq[w] += c
				}
			}
		}
	}
	return nil
}

// Task 1 & 2
func processFile(filename string) (int, map[string]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return 0, nil, err
	}
	defer file.Close()

	lineCount := 0
	localFreq := make(map[string]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lineCount++
		for _, w := range strings.Fields(scanner.Text()) {
			w = normalizeWord(w)
			if w != "" {
				localFreq[w]++
			}
		}
	}

	return lineCount, localFreq, scanner.Err()
}

// Task 2
func normalizeWord(word string) string {
	cleaned := make([]rune, 0, len(word))
	for _, r := range word {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cleaned = append(cleaned, unicode.ToLower(r))
		}
	}
	return string(cleaned)
}

// Task 2
func printTopWords(freq map[string]int, n int) {
	fmt.Println("\nTop Words:")
	fmt.Printf("%-5s %-15s %s\n", "Rank", "Word", "Frequency")
	fmt.Println("----------------------------------------")

	type kv struct {
		key   string
		value int
	}
	var freqSlice []kv
	for k, v := range freq {
		freqSlice = append(freqSlice, kv{k, v})
	}

	sort.Slice(freqSlice, func(i, j int) bool {
		if freqSlice[i].value == freqSlice[j].value {
			return freqSlice[i].key < freqSlice[j].key
		}
		return freqSlice[i].value > freqSlice[j].value
	})

	for i, kv := range freqSlice {
		if i >= n {
			break
		}
		fmt.Printf("%-5d %-15s %d\n", i+1, kv.key, kv.value)
	}
	fmt.Println()
}