# Edit Distance

## Problem Statement

Given two strings `word1` and `word2`, return the minimum number of operations required to convert `word1` to `word2`.

You have the following three operations permitted on a word:

- Insert a character
- Delete a character
- Replace a character

## Constraints

- 0 ≤ word1.length, word2.length ≤ 500
- word1 and word2 consist of lowercase English letters.

## Examples

### Example 1

**Input:** word1 = "horse", word2 = "ros"
**Output:** 3
**Explanation:**
horse -> rorse (replace 'h' with 'r')
rorse -> rose (remove 'r')
rose -> ros (remove 'e')

### Example 2

**Input:** word1 = "intention", word2 = "execution"
**Output:** 5
**Explanation:**
intention -> inention (remove 't')
inention -> enention (replace 'i' with 'e')
enention -> exention (replace 'n' with 'x')
exention -> exection (replace 'n' with 'c')
exection -> execution (insert 'u')

### Example 3

**Input:** word1 = "", word2 = "abc"
**Output:** 3

## Solution Approach

This is a classic dynamic programming problem. We create a 2D DP table where `dp[i][j]` represents the minimum edit distance between the first `i` characters of `word1` and the first `j` characters of `word2`.

**Base Cases:**

- `dp[0][j] = j` (need `j` insertions to convert empty string to first `j` characters of `word2`)
- `dp[i][0] = i` (need `i` deletions to convert first `i` characters of `word1` to empty string)

**Recurrence Relation:**

- If `word1[i-1] == word2[j-1]`: `dp[i][j] = dp[i-1][j-1]` (no operation needed)
- Otherwise: `dp[i][j] = 1 + min(dp[i-1][j], dp[i][j-1], dp[i-1][j-1])`
  - `dp[i-1][j] + 1`: delete from word1
  - `dp[i][j-1] + 1`: insert to word1
  - `dp[i-1][j-1] + 1`: replace in word1

**Time Complexity:** O(m × n) where m and n are the lengths of the two strings
**Space Complexity:** O(m × n) for the DP table, can be optimized to O(min(m, n))
