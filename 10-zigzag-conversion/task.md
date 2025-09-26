# ZigZag Conversion

## Problem Statement

The string `"PAYPALISHIRING"` is written in a zigzag pattern on a given number of rows like this:

```
P   A   H   R
A P L S I I G
Y   I   R
```

And then read line by line: `"PAHNAPLSIIGYIR"`

Write the code that will take a string and make this conversion given a number of rows.

## Constraints

- 1 ≤ s.length ≤ 1000
- s consists of English letters (lower-case and upper-case), ',' and '.'
- 1 ≤ numRows ≤ 1000

## Examples

### Example 1

**Input:** s = "PAYPALISHIRING", numRows = 3
**Output:** "PAHNAPLSIIGYIR"

### Example 2

**Input:** s = "PAYPALISHIRING", numRows = 4
**Output:** "PINALSIGYAHRPI"
**Explanation:**
```
P     I    N
A   L S  I G
Y A   H R
P     I
```

### Example 3

**Input:** s = "A", numRows = 1
**Output:** "A"

## Solution Approach

Use arrays to represent each row. Iterate through the string and place characters in appropriate rows based on zigzag pattern. The direction changes when reaching top or bottom row.

**Time Complexity:** O(n) - Single pass through string
**Space Complexity:** O(n) - Storage for all characters in rows