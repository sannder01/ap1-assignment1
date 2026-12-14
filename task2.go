// task2 samarin maxim
package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

func Tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func BuildIndex(titles map[int]string) map[string][]int {
	index := make(map[string][]int)
	for id, title := range titles {
		seen := make(map[string]bool)
		for _, word := range Tokenize(title) {
			if seen[word] {
				continue
			}
			seen[word] = true
			index[word] = append(index[word], id)
		}
	}
	for word := range index {
		sort.Ints(index[word])
	}
	return index
}

func Search(index map[string][]int, query string) []int {
	words := make(map[string]bool)
	for _, w := range Tokenize(query) {
		words[w] = true
	}
	result := []int{}
	if len(words) == 0 {
		return result
	}
	count := make(map[int]int)
	for w := range words {
		for _, id := range index[w] {
			count[id]++
		}
	}
	for id, c := range count {
		if c == len(words) {
			result = append(result, id)
		}
	}
	sort.Ints(result)
	return result
}

func TopWords(index map[string][]int, n int) []string {
	words := make([]string, 0, len(index))
	for w := range index {
		words = append(words, w)
	}
	sort.Slice(words, func(i, j int) bool {
		a, b := words[i], words[j]
		if len(index[a]) != len(index[b]) {
			return len(index[a]) > len(index[b])
		}
		return a < b
	})
	if n > len(words) {
		n = len(words)
	}
	if n < 0 {
		n = 0
	}
	result := make([]string, 0, n)
	for _, w := range words[:n] {
		result = append(result, fmt.Sprintf("%s(%d)", w, len(index[w])))
	}
	return result
}

func main() {
	titles := map[int]string{
		1: "Learning Go: Basics and Beyond",
		2: "Concurrency in Go",
		3: "Web Development with Go and Gin",
		4: "Databases for Go Developers",
		5: "Testing Web Applications",
		6: "Go Concurrency Patterns",
	}
	index := BuildIndex(titles)

	fmt.Println("distinct words:", len(index))
	fmt.Printf("index[%q]: %v\n", "go", index["go"])
	for _, q := range []string{"go concurrency", "WEB", "gin, go!", "rust", " "} {
		fmt.Printf("search %q: %v\n", q, Search(index, q))
	}
	fmt.Println("top 4:", TopWords(index, 4))
}
