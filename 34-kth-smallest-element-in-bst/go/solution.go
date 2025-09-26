package main

import (
	"fmt"
)

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// kthSmallestRecursive finds kth smallest using recursive inorder traversal
// Time Complexity: O(H + k) where H is height
// Space Complexity: O(H) for recursion stack
func kthSmallestRecursive(root *TreeNode, k int) int {
	count := 0
	result := 0

	var inorder func(*TreeNode)
	inorder = func(node *TreeNode) {
		if node == nil || count >= k {
			return
		}

		// Visit left subtree
		inorder(node.Left)

		// Process current node
		count++
		if count == k {
			result = node.Val
			return
		}

		// Visit right subtree
		inorder(node.Right)
	}

	inorder(root)
	return result
}

// kthSmallestIterative finds kth smallest using iterative inorder traversal
// Time Complexity: O(H + k)
// Space Complexity: O(H) for explicit stack
func kthSmallestIterative(root *TreeNode, k int) int {
	stack := []*TreeNode{}
	count := 0
	current := root

	for len(stack) > 0 || current != nil {
		// Go to leftmost node
		for current != nil {
			stack = append(stack, current)
			current = current.Left
		}

		// Process current node
		current = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		count++

		if count == k {
			return current.Val
		}

		// Move to right subtree
		current = current.Right
	}

	return -1 // Should never reach here with valid input
}

// kthSmallestMorris finds kth smallest using Morris traversal (no extra space)
// Time Complexity: O(n)
// Space Complexity: O(1)
func kthSmallestMorris(root *TreeNode, k int) int {
	count := 0
	current := root

	for current != nil {
		if current.Left == nil {
			// Process current node
			count++
			if count == k {
				return current.Val
			}
			current = current.Right
		} else {
			// Find inorder predecessor
			predecessor := current.Left
			for predecessor.Right != nil && predecessor.Right != current {
				predecessor = predecessor.Right
			}

			if predecessor.Right == nil {
				// Make current the right child of its inorder predecessor
				predecessor.Right = current
				current = current.Left
			} else {
				// Revert the changes made
				predecessor.Right = nil
				count++
				if count == k {
					return current.Val
				}
				current = current.Right
			}
		}
	}

	return -1 // Should never reach here with valid input
}

// kthSmallestOptimized finds kth smallest with early termination
// Time Complexity: O(H + k)
// Space Complexity: O(H)
func kthSmallestOptimized(root *TreeNode, k int) int {
	// Use channel to create generator-like behavior
	ch := make(chan int, 100) // Buffer to prevent blocking

	// Goroutine to generate inorder sequence
	go func() {
		defer close(ch)
		var inorder func(*TreeNode)
		inorder = func(node *TreeNode) {
			if node != nil {
				inorder(node.Left)
				ch <- node.Val
				inorder(node.Right)
			}
		}
		inorder(root)
	}()

	// Get kth element
	for i := 1; i <= k; i++ {
		val := <-ch
		if i == k {
			return val
		}
	}

	return -1 // Should never reach here with valid input
}

// AugmentedTreeNode enhanced TreeNode that stores count of nodes in subtree
type AugmentedTreeNode struct {
	Val   int
	Left  *AugmentedTreeNode
	Right *AugmentedTreeNode
	Count int // Count of nodes in subtree rooted at this node
}

// AugmentedBST represents BST with subtree counts for O(H) kth queries
type AugmentedBST struct {
	Root *AugmentedTreeNode
}

// NewAugmentedBST converts regular BST to augmented BST
func NewAugmentedBST(root *TreeNode) *AugmentedBST {
	return &AugmentedBST{Root: convertToAugmented(root)}
}

// convertToAugmented converts regular tree to augmented tree with counts
func convertToAugmented(node *TreeNode) *AugmentedTreeNode {
	if node == nil {
		return nil
	}

	augNode := &AugmentedTreeNode{Val: node.Val, Count: 1}
	augNode.Left = convertToAugmented(node.Left)
	augNode.Right = convertToAugmented(node.Right)

	// Calculate count for this subtree
	leftCount := 0
	rightCount := 0
	if augNode.Left != nil {
		leftCount = augNode.Left.Count
	}
	if augNode.Right != nil {
		rightCount = augNode.Right.Count
	}
	augNode.Count = 1 + leftCount + rightCount

	return augNode
}

// KthSmallest finds kth smallest element using subtree counts
// Time Complexity: O(H) after O(n) preprocessing
// Space Complexity: O(1)
func (bst *AugmentedBST) KthSmallest(k int) int {
	node := bst.Root

	for node != nil {
		leftCount := 0
		if node.Left != nil {
			leftCount = node.Left.Count
		}

		if k <= leftCount {
			// kth smallest is in left subtree
			node = node.Left
		} else if k == leftCount+1 {
			// Current node is the kth smallest
			return node.Val
		} else {
			// kth smallest is in right subtree
			k -= (leftCount + 1)
			node = node.Right
		}
	}

	return -1 // Should never reach here with valid input
}

// Test function
func testKthSmallest() {
	fmt.Println("Testing kth smallest element functions:")

	// Test case 1: [3,1,4,null,2], k=1
	root1 := &TreeNode{Val: 3}
	root1.Left = &TreeNode{Val: 1}
	root1.Right = &TreeNode{Val: 4}
	root1.Left.Right = &TreeNode{Val: 2}
	k1 := 1

	fmt.Println("\nTest case 1: [3,1,4,null,2], k=1")
	fmt.Printf("  Recursive: %d (Expected: 1)\n", kthSmallestRecursive(root1, k1))
	fmt.Printf("  Iterative: %d (Expected: 1)\n", kthSmallestIterative(root1, k1))
	fmt.Printf("  Morris: %d (Expected: 1)\n", kthSmallestMorris(root1, k1))
	fmt.Printf("  Optimized: %d (Expected: 1)\n", kthSmallestOptimized(root1, k1))

	// Test augmented BST
	augBST1 := NewAugmentedBST(root1)
	fmt.Printf("  Augmented BST: %d (Expected: 1)\n", augBST1.KthSmallest(k1))

	// Test case 2: [5,3,6,2,4,null,null,1], k=3
	root2 := &TreeNode{Val: 5}
	root2.Left = &TreeNode{Val: 3}
	root2.Right = &TreeNode{Val: 6}
	root2.Left.Left = &TreeNode{Val: 2}
	root2.Left.Right = &TreeNode{Val: 4}
	root2.Left.Left.Left = &TreeNode{Val: 1}
	k2 := 3

	fmt.Println("\nTest case 2: [5,3,6,2,4,null,null,1], k=3")
	fmt.Printf("  Recursive: %d (Expected: 3)\n", kthSmallestRecursive(root2, k2))
	fmt.Printf("  Iterative: %d (Expected: 3)\n", kthSmallestIterative(root2, k2))
	fmt.Printf("  Morris: %d (Expected: 3)\n", kthSmallestMorris(root2, k2))
	fmt.Printf("  Optimized: %d (Expected: 3)\n", kthSmallestOptimized(root2, k2))

	// Test augmented BST
	augBST2 := NewAugmentedBST(root2)
	fmt.Printf("  Augmented BST: %d (Expected: 3)\n", augBST2.KthSmallest(k2))

	// Test case 3: Single node [1], k=1
	root3 := &TreeNode{Val: 1}
	k3 := 1

	fmt.Println("\nTest case 3: [1], k=1")
	fmt.Printf("  Recursive: %d (Expected: 1)\n", kthSmallestRecursive(root3, k3))
	fmt.Printf("  Iterative: %d (Expected: 1)\n", kthSmallestIterative(root3, k3))
	fmt.Printf("  Morris: %d (Expected: 1)\n", kthSmallestMorris(root3, k3))

	// Test case 4: Right skewed tree [1,null,2,null,3,null,4], k=4
	root4 := &TreeNode{Val: 1}
	root4.Right = &TreeNode{Val: 2}
	root4.Right.Right = &TreeNode{Val: 3}
	root4.Right.Right.Right = &TreeNode{Val: 4}
	k4 := 4

	fmt.Println("\nTest case 4: Right skewed [1,null,2,null,3,null,4], k=4")
	fmt.Printf("  Recursive: %d (Expected: 4)\n", kthSmallestRecursive(root4, k4))
	fmt.Printf("  Iterative: %d (Expected: 4)\n", kthSmallestIterative(root4, k4))
	fmt.Printf("  Morris: %d (Expected: 4)\n", kthSmallestMorris(root4, k4))

	// Test case 5: Left skewed tree [4,3,null,2,null,1], k=2
	root5 := &TreeNode{Val: 4}
	root5.Left = &TreeNode{Val: 3}
	root5.Left.Left = &TreeNode{Val: 2}
	root5.Left.Left.Left = &TreeNode{Val: 1}
	k5 := 2

	fmt.Println("\nTest case 5: Left skewed [4,3,null,2,null,1], k=2")
	fmt.Printf("  Recursive: %d (Expected: 2)\n", kthSmallestRecursive(root5, k5))
	fmt.Printf("  Iterative: %d (Expected: 2)\n", kthSmallestIterative(root5, k5))
	fmt.Printf("  Morris: %d (Expected: 2)\n", kthSmallestMorris(root5, k5))

	// Test case 6: Complete BST [4,2,6,1,3,5,7], k=5
	root6 := &TreeNode{Val: 4}
	root6.Left = &TreeNode{Val: 2}
	root6.Right = &TreeNode{Val: 6}
	root6.Left.Left = &TreeNode{Val: 1}
	root6.Left.Right = &TreeNode{Val: 3}
	root6.Right.Left = &TreeNode{Val: 5}
	root6.Right.Right = &TreeNode{Val: 7}
	k6 := 5

	fmt.Println("\nTest case 6: Complete BST [4,2,6,1,3,5,7], k=5")
	fmt.Printf("  Recursive: %d (Expected: 5)\n", kthSmallestRecursive(root6, k6))
	fmt.Printf("  Iterative: %d (Expected: 5)\n", kthSmallestIterative(root6, k6))
	fmt.Printf("  Morris: %d (Expected: 5)\n", kthSmallestMorris(root6, k6))

	// Test edge case: k = total nodes (largest element)
	k7 := 7
	fmt.Println("\nTest case 7: Complete BST [4,2,6,1,3,5,7], k=7 (largest)")
	fmt.Printf("  Recursive: %d (Expected: 7)\n", kthSmallestRecursive(root6, k7))
	fmt.Printf("  Iterative: %d (Expected: 7)\n", kthSmallestIterative(root6, k7))
	fmt.Printf("  Morris: %d (Expected: 7)\n", kthSmallestMorris(root6, k7))

	// Performance test with larger BST
	fmt.Println("\nPerformance test with larger BST (values 1-15):")

	// Create balanced BST with values 1-15
	var buildBalancedBST func([]int) *TreeNode
	buildBalancedBST = func(values []int) *TreeNode {
		if len(values) == 0 {
			return nil
		}

		mid := len(values) / 2
		root := &TreeNode{Val: values[mid]}
		root.Left = buildBalancedBST(values[:mid])
		root.Right = buildBalancedBST(values[mid+1:])
		return root
	}

	values := make([]int, 15)
	for i := range 15 {
		values[i] = i + 1
	}
	largeRoot := buildBalancedBST(values)
	k8 := 8

	fmt.Printf("  Finding 8th smallest in BST with 15 nodes:\n")
	fmt.Printf("  Recursive: %d (Expected: 8)\n", kthSmallestRecursive(largeRoot, k8))
	fmt.Printf("  Iterative: %d (Expected: 8)\n", kthSmallestIterative(largeRoot, k8))
	fmt.Printf("  Morris: %d (Expected: 8)\n", kthSmallestMorris(largeRoot, k8))

	// Test augmented BST with larger tree
	augBSTLarge := NewAugmentedBST(largeRoot)
	fmt.Printf("  Augmented BST: %d (Expected: 8)\n", augBSTLarge.KthSmallest(k8))

	fmt.Println("\nAll kth smallest tests completed!")
}

func main() {
	testKthSmallest()
}
