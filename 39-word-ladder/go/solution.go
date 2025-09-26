package main

import (
	"fmt"
)

// ladderLength finds the shortest transformation sequence from beginWord to endWord.
// Uses BFS to find the shortest path in the word transformation graph.
// Time Complexity: O(M² × N) where M = word length, N = number of words
// Space Complexity: O(M × N) for storing words and BFS queue
func ladderLength(beginWord string, endWord string, wordList []string) int {
	// Check if endWord exists in wordList
	wordSet := make(map[string]bool)
	for _, word := range wordList {
		wordSet[word] = true
	}

	if !wordSet[endWord] {
		return 0
	}

	// BFS queue: each element is [word, count]
	queue := [][]interface{}{{beginWord, 1}}
	visited := make(map[string]bool)
	visited[beginWord] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		currentWord := current[0].(string)
		count := current[1].(int)

		// Try changing each character
		for i := 0; i < len(currentWord); i++ {
			for c := 'a'; c <= 'z'; c++ {
				if rune(currentWord[i]) == c {
					continue
				}

				// Create new word by changing character at position i
				newWord := currentWord[:i] + string(c) + currentWord[i+1:]

				if newWord == endWord {
					return count + 1
				}

				if wordSet[newWord] && !visited[newWord] {
					visited[newWord] = true
					queue = append(queue, []interface{}{newWord, count + 1})
				}
			}
		}
	}

	return 0
}

// ladderLengthBidirectional uses bidirectional BFS for optimization.
// Searches from both ends to reduce the search space.
func ladderLengthBidirectional(beginWord string, endWord string, wordList []string) int {
	// Check if endWord exists in wordList
	wordSet := make(map[string]bool)
	for _, word := range wordList {
		wordSet[word] = true
	}

	if !wordSet[endWord] {
		return 0
	}

	// Two sets for bidirectional search
	front := map[string]bool{beginWord: true}
	back := map[string]bool{endWord: true}
	visited := make(map[string]bool)

	length := 1

	for len(front) > 0 && len(back) > 0 {
		// Always search from the smaller set
		if len(front) > len(back) {
			front, back = back, front
		}

		nextFront := make(map[string]bool)

		for word := range front {
			if visited[word] {
				continue
			}
			visited[word] = true

			// Generate all possible mutations
			for i := 0; i < len(word); i++ {
				for c := 'a'; c <= 'z'; c++ {
					if rune(word[i]) == c {
						continue
					}

					newWord := word[:i] + string(c) + word[i+1:]

					// Found connection between two searches
					if back[newWord] {
						return length + 1
					}

					if wordSet[newWord] && !visited[newWord] {
						nextFront[newWord] = true
					}
				}
			}
		}

		front = nextFront
		length++
	}

	return 0
}

func main() {
	// Test cases
	testCases := []struct {
		beginWord string
		endWord   string
		wordList  []string
		expected  int
	}{
		{"hit", "cog", []string{"hot", "dot", "dog", "lot", "log", "cog"}, 5},
		{"hit", "cog", []string{"hot", "dot", "dog", "lot", "log"}, 0},
		{"a", "c", []string{"a", "b", "c"}, 2},
		{"hot", "dog", []string{"hot", "dog"}, 0},
		{"hot", "dog", []string{"hot", "hog", "dog"}, 3},
	}

	for _, tc := range testCases {
		result1 := ladderLength(tc.beginWord, tc.endWord, tc.wordList)
		result2 := ladderLengthBidirectional(tc.beginWord, tc.endWord, tc.wordList)
		fmt.Printf("Begin: '%s', End: '%s', Words: %v\n", tc.beginWord, tc.endWord, tc.wordList)
		fmt.Printf("BFS Result: %d, Bidirectional Result: %d, Expected: %d\n", result1, result2, tc.expected)

		if result1 != tc.expected || result2 != tc.expected {
			fmt.Println("❌ Failed")
		} else {
			fmt.Println("✓ Passed")
		}
		fmt.Println()
	}
}
