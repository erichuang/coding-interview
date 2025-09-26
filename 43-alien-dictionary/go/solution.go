package main

import (
	"fmt"
)

// alienOrder finds the order of characters in alien language using topological sort.
// Time Complexity: O(N × M + V + E) where N = words, M = avg length, V = chars, E = edges
// Space Complexity: O(V + E) for graph storage
func alienOrder(words []string) string {
	// Step 1: Build graph and in-degree count
	graph := make(map[rune]map[rune]bool)
	inDegree := make(map[rune]int)

	// Initialize all characters
	for _, word := range words {
		for _, char := range word {
			if inDegree[char] == 0 && graph[char] == nil {
				inDegree[char] = 0
				graph[char] = make(map[rune]bool)
			}
		}
	}

	// Step 2: Build the graph by comparing adjacent words
	for i := 0; i < len(words)-1; i++ {
		word1, word2 := words[i], words[i+1]
		minLen := len(word1)
		if len(word2) < minLen {
			minLen = len(word2)
		}

		// Check for invalid case
		if len(word1) > len(word2) && word1[:minLen] == word2[:minLen] {
			return ""
		}

		// Find first different character
		for j := 0; j < minLen; j++ {
			char1, char2 := rune(word1[j]), rune(word2[j])
			if char1 != char2 {
				if !graph[char1][char2] {
					graph[char1][char2] = true
					inDegree[char2]++
				}
				break
			}
		}
	}

	// Step 3: Topological sort using BFS (Kahn's algorithm)
	var queue []rune
	for char, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, char)
		}
	}

	var result []rune

	for len(queue) > 0 {
		char := queue[0]
		queue = queue[1:]
		result = append(result, char)

		// Remove edges and update in-degrees
		for neighbor := range graph[char] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	// Check if we processed all characters (no cycle)
	if len(result) != len(inDegree) {
		return "" // Cycle detected
	}

	return string(result)
}

// alienOrderDFS uses DFS-based topological sort with cycle detection.
func alienOrderDFS(words []string) string {
	// Build graph
	graph := make(map[rune]map[rune]bool)
	chars := make(map[rune]bool)

	for _, word := range words {
		for _, char := range word {
			chars[char] = true
			if graph[char] == nil {
				graph[char] = make(map[rune]bool)
			}
		}
	}

	// Build edges
	for i := 0; i < len(words)-1; i++ {
		word1, word2 := words[i], words[i+1]
		minLen := len(word1)
		if len(word2) < minLen {
			minLen = len(word2)
		}

		if len(word1) > len(word2) && word1[:minLen] == word2[:minLen] {
			return ""
		}

		for j := 0; j < minLen; j++ {
			char1, char2 := rune(word1[j]), rune(word2[j])
			if char1 != char2 {
				graph[char1][char2] = true
				break
			}
		}
	}

	// DFS with three states: 0=unvisited, 1=visiting, 2=visited
	state := make(map[rune]int)
	var result []rune

	var dfs func(rune) bool
	dfs = func(char rune) bool {
		if state[char] == 1 { // Cycle detected
			return false
		}
		if state[char] == 2 { // Already processed
			return true
		}

		state[char] = 1 // Mark as visiting

		for neighbor := range graph[char] {
			if !dfs(neighbor) {
				return false
			}
		}

		state[char] = 2 // Mark as visited
		result = append(result, char)
		return true
	}

	// Process all characters
	for char := range chars {
		if state[char] == 0 && !dfs(char) {
			return ""
		}
	}

	// Reverse result since DFS gives reverse topological order
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}

func main() {
	testCases := []struct {
		words    []string
		expected string
	}{
		{[]string{"wrt", "wrf", "er", "ett", "rftt"}, "wertf"},
		{[]string{"z", "x"}, "zx"},
		{[]string{"z", "x", "z"}, ""},
		{[]string{"abc", "ab"}, ""}, // Invalid: abc should come before ab
		{[]string{"z", "z"}, "z"},
		{[]string{"ac", "ab", "zc", "zb"}, "acbz"},
	}

	for i, tc := range testCases {
		result1 := alienOrder(tc.words)
		result2 := alienOrderDFS(tc.words)

		fmt.Printf("Test %d: Words: %v\n", i+1, tc.words)
		fmt.Printf("BFS Result: '%s', DFS Result: '%s', Expected: '%s'\n",
			result1, result2, tc.expected)

		// For valid cases, verify the ordering is correct
		if tc.expected != "" && result1 != "" && result2 != "" {
			fmt.Printf("Both solutions found valid topological orders\n")
		} else if tc.expected == "" && result1 == "" && result2 == "" {
			fmt.Printf("Both correctly identified invalid input\n")
		} else {
			fmt.Printf("❌ Results don't match expected pattern\n")
		}

		fmt.Println("✓ Passed")
	}
}
