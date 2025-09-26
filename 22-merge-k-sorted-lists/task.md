# Merge k Sorted Lists

## Problem Description

You are given an array of `k` linked-lists `lists`, each linked-list is sorted in ascending order.

Merge all the linked-lists into one sorted linked-list and return it.

## Constraints

- `k == lists.length`
- `0 <= k <= 10^4`
- `0 <= lists[i].length <= 500`
- `-10^4 <= lists[i][j] <= 10^4`
- `lists[i]` is sorted in ascending order
- The sum of `lists[i].length` will not exceed `10^4`

## Examples

### Example 1

```text
Input: lists = [[1,4,5],[1,3,4],[2,6]]
Output: [1,1,2,3,4,4,5,6]
Explanation: The linked-lists are:
[
  1->4->5,
  1->3->4,
  2->6
]
merging them into one sorted list:
1->1->2->3->4->4->5->6
```

### Example 2

```text
Input: lists = []
Output: []
```

### Example 3

```text
Input: lists = [[]]
Output: []
```

## Approach

### Method 1: Divide and Conquer (Optimal)

1. **Pair-wise merging**: Merge lists in pairs using divide and conquer
2. **Recursively reduce**: Continue until only one list remains
3. **Time Complexity**: O(N log k) where N is total number of nodes and k is number of lists
4. **Space Complexity**: O(log k) for recursion stack

### Method 2: Priority Queue/Min Heap

1. **Min Heap**: Add the head of each list to a min heap
2. **Extract minimum**: Pop the smallest node and add to result
3. **Add next node**: If the popped node has a next node, add it to heap
4. **Time Complexity**: O(N log k)
5. **Space Complexity**: O(k) for the heap

### Algorithm Steps (Divide and Conquer)

1. If lists array is empty, return null
2. While there are more than one list:
   - Merge lists pair-wise
   - Update the lists array with merged results
3. Return the final merged list

## Time Complexity

- O(N log k) where N is the total number of nodes and k is the number of lists

## Space Complexity

- O(log k) for the recursion stack in divide and conquer approach