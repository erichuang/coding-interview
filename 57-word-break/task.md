# Word Break

## Problem Statement

Given a string `s` and a dictionary of strings `wordDict`, return `true` if `s` can be segmented into a space-separated sequence of one or more dictionary words.

Note that the same word in the dictionary may be reused multiple times in the segmentation.

## Constraints

- 1 ≤ s.length ≤ 300
- 1 ≤ wordDict.length ≤ 1000
- 1 ≤ wordDict[i].length ≤ 20
- s and wordDict[i] consist of only lowercase English letters.
- All strings of wordDict are unique.

## Examples

### Example 1

**Input:** s = "leetcode", wordDict = ["leet","code"]
**Output:** true
**Explanation:** Return true because "leetcode" can be segmented as "leet code".

### Example 2

**Input:** s = "applepenapple", wordDict = ["apple","pen"]
**Output:** true
**Explanation:** Return true because "applepenapple" can be segmented as "apple pen apple".

### Example 3

**Input:** s = "catsandog", wordDict = ["cats","dog","sand","and","cat"]
**Output:** false

## Solution Approach

Dynamic Programming approach where `dp[i]` represents whether substring `s[0:i]` can be segmented.

**Algorithm:**

- `dp[0] = true` (empty string can always be segmented)
- For each position `i`, check all possible previous positions `j`
- If `dp[j] = true` and `s[j:i]` is in dictionary, then `dp[i] = true`

**Time Complexity:** O(n² + m × k) where n is string length, m is dictionary size, k is average word length
**Space Complexity:** O(n + m × k)
