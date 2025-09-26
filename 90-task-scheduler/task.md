# Task Scheduler

## Problem Statement

Given a characters array `tasks`, representing the tasks a CPU needs to do, where each letter represents a different task. Tasks could be done in any order. Each task is done in one unit of time. For each unit of time, the CPU could complete either one task or just be idle.

However, there is a non-negative integer `n` that represents the cooldown period between two same tasks (the same letter in the array), that is that there must be at least `n` units of time between any two same tasks.

Return the least number of units of time that the CPU will take to finish all the given tasks.

## Constraints

- 1 ≤ tasks.length ≤ 10^4
- tasks[i] is upper-case English letter.
- 0 ≤ n ≤ 100

## Examples

### Example 1

**Input:** tasks = ["A","A","A","B","B","B"], n = 2
**Output:** 8
**Explanation:**

```text
A -> B -> idle -> A -> B -> idle -> A -> B
There is at least 2 units of time between any two same tasks.
```

### Example 2

**Input:** tasks = ["A","A","A","B","B","B"], n = 0
**Output:** 6
**Explanation:** On this case any permutation of size 6 would work since n = 0.
["A","A","A","B","B","B"]
["A","B","A","B","A","B"]
["B","B","B","A","A","A"]
...
And so on.

### Example 3

**Input:** tasks = ["A","A","A","A","A","A","B","C","D","E","F","G"], n = 2
**Output:** 16
**Explanation:**

```text
One possible solution is
A -> B -> C -> A -> D -> E -> A -> F -> G -> A -> idle -> idle -> A -> idle -> idle -> A
```

## Solution Approach

Use greedy approach with frequency counting:

1. Count frequency of each task
2. The task with highest frequency determines the minimum time
3. Calculate slots needed between most frequent task executions
4. Fill slots with other tasks
5. If we have more tasks than slots, no idle time needed

**Time Complexity:** O(n) - Linear scan through tasks
**Space Complexity:** O(1) - Fixed size counter array (26 letters)
