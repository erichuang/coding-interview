# Valid Parentheses

## Problem Description

Given a string `s` containing just the characters `'('`, `')'`, `'{'`, `'}'`, `'['` and `']'`, determine if the input string is valid.

An input string is valid if:

1. Open brackets must be closed by the same type of brackets.
2. Open brackets must be closed in the correct order.
3. Every close bracket has a corresponding open bracket of the same type.

## Constraints

- `1 <= s.length <= 10^4`
- `s` consists of parentheses only `'()[]{}'`

## Examples

### Example 1

```text
Input: s = "()"
Output: true
```

### Example 2

```text
Input: s = "()[]{}"
Output: true
```

### Example 3

```text
Input: s = "(]"
Output: false
```

### Example 4

```text
Input: s = "([)]"
Output: false
```

### Example 5

```text
Input: s = "{[]}"
Output: true
```

## Approach

### Method: Stack-based Solution

1. **Stack for tracking**: Use a stack to track opening brackets
2. **Match closing brackets**: For each closing bracket, check if it matches the most recent opening bracket
3. **Final validation**: Stack should be empty at the end
4. **Time Complexity**: O(n)
5. **Space Complexity**: O(n)

### Algorithm Steps

1. Initialize an empty stack
2. Iterate through each character in the string:
   - If it's an opening bracket `(`, `{`, `[`, push to stack
   - If it's a closing bracket `)`, `}`, `]`:
     - If stack is empty, return false (no matching opening bracket)
     - Pop from stack and check if it matches the closing bracket
     - If not matching, return false
3. After processing all characters, return true if stack is empty

### Alternative Approach: Character Replacement

1. **Iterative replacement**: Keep replacing valid pairs "()", "[]", "{}" with empty string
2. **Continue until no changes**: Repeat until string doesn't change
3. **Final check**: String should be empty
4. **Time Complexity**: O(n²) in worst case
5. **Space Complexity**: O(n) for string operations

## Time Complexity

- Stack approach: O(n) where n is the length of the string
- Replacement approach: O(n²) in worst case

## Space Complexity

- Stack approach: O(n) for the stack
- Replacement approach: O(n) for string operations
