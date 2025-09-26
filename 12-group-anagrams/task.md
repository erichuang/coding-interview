# Group Anagrams

## Problem Statement

Given an array of strings `strs`, group the anagrams together. You can return the answer in any order.

An Anagram is a word or phrase formed by rearranging the letters of a different word or phrase, typically using all the original letters exactly once.

## Constraints

- 1 ≤ strs.length ≤ 10^4
- 0 ≤ strs[i].length ≤ 100
- strs[i] consists of lowercase English letters only.

## Examples

### Example 1

**Input:** strs = ["eat","tea","tan","ate","nat","bat"]
**Output:** [["bat"],["nat","tan"],["ate","eat","tea"]]

### Example 2

**Input:** strs = [""]
**Output:** [[""]]

### Example 3

**Input:** strs = ["a"]
**Output:** [["a"]]

## Solution Approach

Use a hash map where the key is the sorted version of each string (canonical form of anagrams) and the value is a list of strings that are anagrams of each other.

**Time Complexity:** O(n * k log k) - Where n is number of strings and k is maximum length of a string
**Space Complexity:** O(n * k) - For storing all strings in hash map