# Copy List with Random Pointer

## Problem Description

A linked list of length `n` is given such that each node contains an additional random pointer, which could point to any node in the list, or `null`.

Construct a deep copy of the list. The deep copy should consist of exactly `n` new nodes, where each new node has its value set to the value of its corresponding original node. Both the `next` and `random` pointers of the new nodes should point to new nodes in the copied list such that the pointers in the original list and copied list represent the same list state. None of the pointers in the new list should point to nodes in the original list.

For example, if there are two nodes `X` and `Y` in the original list, where `X.random --> Y`, then for the corresponding two nodes `x` and `y` in the copied list, `x.random --> y`.

Return the head of the copied linked list.

## Constraints

- `0 <= n <= 1000`
- `-10^4 <= Node.val <= 10^4`
- `Node.random` is `null` or is pointing to some node in the linked list

## Examples

### Example 1

```text
Input: head = [[7,null],[13,0],[11,4],[10,2],[1,0]]
Output: [[7,null],[13,0],[11,4],[10,2],[1,0]]
```

### Example 2

```text
Input: head = [[1,1],[2,1]]
Output: [[1,1],[2,1]]
```

### Example 3

```text
Input: head = [[3,null],[3,0],[3,null]]
Output: [[3,null],[3,0],[3,null]]
```

## Approach

### Method 1: HashMap (Two-Pass)

1. **First Pass**: Create all new nodes and store mapping from old to new nodes
2. **Second Pass**: Set next and random pointers using the mapping
3. **Time Complexity**: O(n)
4. **Space Complexity**: O(n) for the HashMap

### Method 2: Interweaving Nodes (One-Pass, Optimal Space)

1. **Interweave**: Insert new nodes between original nodes
2. **Set Random**: Use the interweaved structure to set random pointers
3. **Extract**: Separate the copied list from the original
4. **Time Complexity**: O(n)
5. **Space Complexity**: O(1) extra space (not counting output)

### Algorithm Steps (HashMap Approach)

1. Handle edge case: empty list
2. First pass: Create new nodes and build old->new mapping
3. Second pass: Set next and random pointers for new nodes
4. Return the head of the new list

## Time Complexity

- O(n) where n is the number of nodes in the list

## Space Complexity

- HashMap approach: O(n) for the mapping
- Interweaving approach: O(1) extra space