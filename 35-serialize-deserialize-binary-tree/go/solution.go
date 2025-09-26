package main

import (
	"fmt"
	"strconv"
	"strings"
)

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// CodecPreorder implements serialization using preorder traversal
type CodecPreorder struct{}

// Serialize encodes a tree to a single string using preorder traversal
func (codec *CodecPreorder) Serialize(root *TreeNode) string {
	var result []string

	var preorder func(*TreeNode)
	preorder = func(node *TreeNode) {
		if node == nil {
			result = append(result, "null")
			return
		}
		result = append(result, strconv.Itoa(node.Val))
		preorder(node.Left)
		preorder(node.Right)
	}

	preorder(root)
	return strings.Join(result, ",")
}

// Deserialize decodes your encoded data to tree using preorder reconstruction
func (codec *CodecPreorder) Deserialize(data string) *TreeNode {
	vals := strings.Split(data, ",")
	index := 0

	var build func() *TreeNode
	build = func() *TreeNode {
		if index >= len(vals) || vals[index] == "null" {
			index++
			return nil
		}

		val, _ := strconv.Atoi(vals[index])
		index++
		node := &TreeNode{Val: val}
		node.Left = build()
		node.Right = build()
		return node
	}

	return build()
}

// CodecLevelOrder implements serialization using level-order traversal
type CodecLevelOrder struct{}

// Serialize encodes a tree using level-order traversal (BFS)
func (codec *CodecLevelOrder) Serialize(root *TreeNode) string {
	if root == nil {
		return ""
	}

	var result []string
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node != nil {
			result = append(result, strconv.Itoa(node.Val))
			queue = append(queue, node.Left)
			queue = append(queue, node.Right)
		} else {
			result = append(result, "null")
		}
	}

	// Remove trailing nulls for efficiency
	for len(result) > 0 && result[len(result)-1] == "null" {
		result = result[:len(result)-1]
	}

	return strings.Join(result, ",")
}

// Deserialize decodes data using level-order reconstruction
func (codec *CodecLevelOrder) Deserialize(data string) *TreeNode {
	if data == "" {
		return nil
	}

	vals := strings.Split(data, ",")
	rootVal, _ := strconv.Atoi(vals[0])
	root := &TreeNode{Val: rootVal}
	queue := []*TreeNode{root}
	i := 1

	for len(queue) > 0 && i < len(vals) {
		node := queue[0]
		queue = queue[1:]

		// Process left child
		if i < len(vals) && vals[i] != "null" {
			leftVal, _ := strconv.Atoi(vals[i])
			node.Left = &TreeNode{Val: leftVal}
			queue = append(queue, node.Left)
		}
		i++

		// Process right child
		if i < len(vals) && vals[i] != "null" {
			rightVal, _ := strconv.Atoi(vals[i])
			node.Right = &TreeNode{Val: rightVal}
			queue = append(queue, node.Right)
		}
		i++
	}

	return root
}

// CodecPostorder implements serialization using postorder traversal
type CodecPostorder struct{}

// Serialize encodes a tree using postorder traversal
func (codec *CodecPostorder) Serialize(root *TreeNode) string {
	var result []string

	var postorder func(*TreeNode)
	postorder = func(node *TreeNode) {
		if node == nil {
			result = append(result, "null")
			return
		}
		postorder(node.Left)
		postorder(node.Right)
		result = append(result, strconv.Itoa(node.Val))
	}

	postorder(root)
	return strings.Join(result, ",")
}

// Deserialize decodes data using reverse postorder
func (codec *CodecPostorder) Deserialize(data string) *TreeNode {
	vals := strings.Split(data, ",")

	// Reverse the slice for reverse postorder processing
	for i := 0; i < len(vals)/2; i++ {
		vals[i], vals[len(vals)-1-i] = vals[len(vals)-1-i], vals[i]
	}

	index := 0

	var build func() *TreeNode
	build = func() *TreeNode {
		if index >= len(vals) || vals[index] == "null" {
			index++
			return nil
		}

		val, _ := strconv.Atoi(vals[index])
		index++
		node := &TreeNode{Val: val}
		// Build in reverse order: right first, then left
		node.Right = build()
		node.Left = build()
		return node
	}

	return build()
}

// CodecCompact implements space-efficient serialization
type CodecCompact struct{}

// Serialize encodes tree compactly using preorder with special markers
func (codec *CodecCompact) Serialize(root *TreeNode) string {
	var encode func(*TreeNode) string
	encode = func(node *TreeNode) string {
		if node == nil {
			return "#"
		}
		return strconv.Itoa(node.Val) + "," + encode(node.Left) + "," + encode(node.Right)
	}

	return encode(root)
}

// Deserialize decodes compact representation
func (codec *CodecCompact) Deserialize(data string) *TreeNode {
	vals := strings.Split(data, ",")
	index := 0

	var decode func() *TreeNode
	decode = func() *TreeNode {
		if index >= len(vals) || vals[index] == "#" {
			index++
			return nil
		}

		val, _ := strconv.Atoi(vals[index])
		index++
		node := &TreeNode{Val: val}
		node.Left = decode()
		node.Right = decode()
		return node
	}

	return decode()
}

// Helper function to convert tree to slice for comparison
func treeToSlice(root *TreeNode) []interface{} {
	if root == nil {
		return []interface{}{}
	}

	var result []interface{}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node != nil {
			result = append(result, node.Val)
			queue = append(queue, node.Left)
			queue = append(queue, node.Right)
		} else {
			result = append(result, nil)
		}
	}

	// Remove trailing nils
	for len(result) > 0 && result[len(result)-1] == nil {
		result = result[:len(result)-1]
	}

	return result
}

// Helper function to compare slices
func slicesEqual(a, b []interface{}) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// Test function
func testSerialization() {
	fmt.Println("Testing serialization and deserialization:")

	codecs := []struct {
		name  string
		codec interface {
			Serialize(*TreeNode) string
			Deserialize(string) *TreeNode
		}
	}{
		{"Preorder", &CodecPreorder{}},
		{"Level Order", &CodecLevelOrder{}},
		{"Postorder", &CodecPostorder{}},
		{"Compact", &CodecCompact{}},
	}

	// Test case 1: [1,2,3,null,null,4,5]
	root1 := &TreeNode{Val: 1}
	root1.Left = &TreeNode{Val: 2}
	root1.Right = &TreeNode{Val: 3}
	root1.Right.Left = &TreeNode{Val: 4}
	root1.Right.Right = &TreeNode{Val: 5}
	expected1 := []interface{}{1, 2, 3, nil, nil, 4, 5}

	// Test case 2: Empty tree
	var root2 *TreeNode = nil
	expected2 := []interface{}{}

	// Test case 3: Single node
	root3 := &TreeNode{Val: 1}
	expected3 := []interface{}{1}

	// Test case 4: Left skewed
	root4 := &TreeNode{Val: 1}
	root4.Left = &TreeNode{Val: 2}
	root4.Left.Left = &TreeNode{Val: 3}
	expected4 := []interface{}{1, 2, nil, 3}

	// Test case 5: Right skewed
	root5 := &TreeNode{Val: 1}
	root5.Right = &TreeNode{Val: 2}
	root5.Right.Right = &TreeNode{Val: 3}
	expected5 := []interface{}{1, nil, 2, nil, 3}

	// Test case 6: Complete binary tree
	root6 := &TreeNode{Val: 1}
	root6.Left = &TreeNode{Val: 2}
	root6.Right = &TreeNode{Val: 3}
	root6.Left.Left = &TreeNode{Val: 4}
	root6.Left.Right = &TreeNode{Val: 5}
	root6.Right.Left = &TreeNode{Val: 6}
	root6.Right.Right = &TreeNode{Val: 7}
	expected6 := []interface{}{1, 2, 3, 4, 5, 6, 7}

	testCases := []struct {
		root        *TreeNode
		expected    []interface{}
		description string
	}{
		{root1, expected1, "Standard case [1,2,3,null,null,4,5]"},
		{root2, expected2, "Empty tree"},
		{root3, expected3, "Single node"},
		{root4, expected4, "Left skewed"},
		{root5, expected5, "Right skewed"},
		{root6, expected6, "Complete binary tree"},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.description)
		fmt.Printf("  Expected: %v\n", tc.expected)

		for _, codec := range codecs {
			serialized := codec.codec.Serialize(tc.root)
			deserialized := codec.codec.Deserialize(serialized)
			result := treeToSlice(deserialized)

			status := "PASSED"
			if !slicesEqual(result, tc.expected) {
				status = "FAILED"
			}

			serializedDisplay := serialized
			if len(serializedDisplay) > 50 {
				serializedDisplay = serializedDisplay[:47] + "..."
			}

			fmt.Printf("  %s: %v [SERIALIZED: %s] [%s]\n",
				codec.name, result, serializedDisplay, status)
		}
	}

	// Performance test with larger tree
	fmt.Println("\nPerformance test with larger binary tree:")

	// Create a larger balanced tree
	var buildLargeTree func(int) *TreeNode
	buildLargeTree = func(depth int) *TreeNode {
		if depth <= 0 {
			return nil
		}

		root := &TreeNode{Val: depth}
		root.Left = buildLargeTree(depth - 1)
		root.Right = buildLargeTree(depth - 1)
		return root
	}

	largeRoot := buildLargeTree(5) // Tree with depth 5

	for _, codec := range codecs[:3] { // Test first 3 approaches for performance
		serialized := codec.codec.Serialize(largeRoot)
		deserialized := codec.codec.Deserialize(serialized)
		resultSize := len(treeToSlice(deserialized))
		fmt.Printf("  %s: Serialized %d nodes, data length: %d chars\n",
			codec.name, resultSize, len(serialized))
	}

	// Test with negative values
	fmt.Println("\nTesting with negative values:")
	rootNeg := &TreeNode{Val: -1}
	rootNeg.Left = &TreeNode{Val: -2}
	rootNeg.Right = &TreeNode{Val: 0}
	expectedNeg := []interface{}{-1, -2, 0}

	fmt.Printf("  Expected: %v\n", expectedNeg)

	for _, codec := range codecs {
		serialized := codec.codec.Serialize(rootNeg)
		deserialized := codec.codec.Deserialize(serialized)
		result := treeToSlice(deserialized)

		status := "PASSED"
		if !slicesEqual(result, expectedNeg) {
			status = "FAILED"
		}

		fmt.Printf("  %s: %v [%s]\n", codec.name, result, status)
	}

	fmt.Println("\nAll serialization tests completed!")
}

func main() {
	testSerialization()
}
