package main

import (
	"fmt"
	"strings"
)

// simplifyPath simplifies the given absolute path for a Unix-style file system.
// Time Complexity: O(n) where n is the length of the path
// Space Complexity: O(n) for the stack storage
func simplifyPath(path string) string {
	// Stack to store valid directory names
	var stack []string

	// Split by '/' and process each component
	components := strings.Split(path, "/")

	for _, component := range components {
		if component == "" || component == "." {
			// Skip empty components and current directory
			continue
		} else if component == ".." {
			// Go up one directory if possible
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		} else {
			// Valid directory name
			stack = append(stack, component)
		}
	}

	// Build the simplified path
	return "/" + strings.Join(stack, "/")
}

func main() {
	testCases := []string{
		"/home/",
		"/../",
		"/home//foo/",
		"/a/./b/../../c/",
		"/a/../../b/../c//.//",
		"/a//b////c/d//././/..",
		"/...",
		"/.../a/../b/c/../d/./",
	}

	expected := []string{
		"/home",
		"/",
		"/home/foo",
		"/c",
		"/c",
		"/a/b/c",
		"/...",
		"/.../b/d",
	}

	fmt.Println("Testing simplifyPath function:")
	fmt.Println(strings.Repeat("=", 50))

	for i, path := range testCases {
		result := simplifyPath(path)
		status := "✓"
		if result != expected[i] {
			status = "✗"
		}

		fmt.Printf("Test %d: %s\n", i+1, status)
		fmt.Printf("  Input:    %s\n", path)
		fmt.Printf("  Output:   %s\n", result)
		fmt.Printf("  Expected: %s\n", expected[i])
		fmt.Println()
	}
}
