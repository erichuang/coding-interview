# Meeting Rooms II

## Problem Statement

Given an array of meeting time intervals `intervals` where `intervals[i] = [starti, endi]`, return the minimum number of conference rooms required.

## Constraints

- 1 <= intervals.length <= 10^4
- 0 <= starti < endi <= 10^6

## Examples

### Example 1

**Input:** intervals = [[0,30],[5,10],[15,20]]
**Output:** 2
**Explanation:** We need one room for meeting [0,30] and another for meetings [5,10] and [15,20].

### Example 2

**Input:** intervals = [[7,10],[2,4]]
**Output:** 1

## Solution Approach

This is a classic scheduling problem that can be solved using different approaches:

### Approach 1: Min Heap (Priority Queue)

**Algorithm:**

1. Sort meetings by start time
2. Use a min heap to track end times of ongoing meetings
3. For each meeting:
   - Remove all meetings that have ended before current meeting starts
   - Add current meeting's end time to heap
   - Track the maximum heap size (concurrent meetings)

### Approach 2: Event Processing

**Algorithm:**

1. Create events for meeting starts (+1) and ends (-1)
2. Sort events by time (ends before starts for same time)
3. Process events and track running count of active meetings
4. Return maximum concurrent meetings

### Approach 3: Two Pointers

**Algorithm:**

1. Sort start times and end times separately
2. Use two pointers to process starts and ends
3. When start < end, increment room count; otherwise decrement
4. Track maximum rooms needed

**Time Complexity:** O(n log n) - Due to sorting
**Space Complexity:** O(n) - For heap/arrays storage
