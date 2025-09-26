# Valid Anagram

## Problem Statement

Given two strings `s` and `t`, return `true` if `t` is an anagram of `s`, and `false` otherwise.

An **Anagram** is a word or phrase formed by rearranging the letters of a different word or phrase, typically using all the original letters exactly once.

## Constraints

- 1 <= s.length, t.length <= 5 * 10^4
- s and t consist of lowercase English letters

## Examples

### Example 1

**Input:** s = "anagram", t = "nagaram"
**Output:** true

### Example 2

**Input:** s = "rat", t = "car"
**Output:** false

## Follow up

What if the inputs contain Unicode characters? How would you adapt your solution to such a case?

## Solution Approach

There are several ways to solve this problem:

### Approach 1: Character Frequency Count

Count the frequency of each character in both strings and compare.

**Algorithm:**

1. If lengths differ, return false
2. Count frequency of each character in both strings
3. Compare frequency maps

### Approach 2: Sorting

Sort both strings and compare if they are equal.

### Approach 3: Character Array (ASCII)

Use a fixed-size array to count character frequencies (for ASCII characters only).

**Time Complexity:**

- Frequency Count: O(n) where n is the length of the string
- Sorting: O(n log n)
- Character Array: O(n)

**Space Complexity:**

- Frequency Count: O(k) where k is the number of unique characters
- Sorting: O(1) or O(n) depending on sorting algorithm
- Character Array: O(1) - Fixed size array for 26 letters
