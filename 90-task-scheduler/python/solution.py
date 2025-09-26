from typing import List
from collections import Counter


def least_interval(tasks: List[str], n: int) -> int:
    """
    Find the least number of units of time to finish all tasks.

    Args:
        tasks: Array of tasks (uppercase letters)
        n: Cooldown period between same tasks

    Returns:
        Minimum time units to complete all tasks

    Time Complexity: O(m) where m is length of tasks
    Space Complexity: O(1) - Fixed size counter (26 letters)
    """
    if n == 0:
        return len(tasks)

    # Count frequency of each task
    task_counts = Counter(tasks)
    max_freq = max(task_counts.values())

    # Count how many tasks have the maximum frequency
    max_count = sum(1 for count in task_counts.values() if count == max_freq)

    # Calculate minimum time needed
    # The formula: (max_freq - 1) * (n + 1) + max_count
    # Explanation:
    # - (max_freq - 1): number of intervals between max frequency task
    # - (n + 1): size of each interval (n cooldown + 1 for the task itself)
    # - max_count: number of tasks with max frequency to be placed at the end

    min_time = (max_freq - 1) * (n + 1) + max_count

    # If we have more tasks than the calculated time, return total tasks
    # This happens when we have enough variety of tasks to fill all slots
    return max(len(tasks), min_time)


def least_interval_simulation(tasks: List[str], n: int) -> int:
    """
    Alternative approach using simulation (less efficient but more intuitive).

    Time Complexity: O(time) - where time is the result
    Space Complexity: O(1) - Fixed size arrays
    """
    if n == 0:
        return len(tasks)

    task_counts = Counter(tasks)
    time = 0

    while task_counts:
        # Track what we can execute in next n+1 slots
        executed = []

        # Try to execute tasks for n+1 time units
        for _ in range(n + 1):
            if not task_counts:
                break

            # Find the task with highest count
            next_task = max(task_counts.keys(), key=lambda x: task_counts[x])
            executed.append(next_task)

            # Decrease count and remove if zero
            task_counts[next_task] -= 1
            if task_counts[next_task] == 0:
                del task_counts[next_task]

        # Add time for executed tasks
        time += len(executed)

        # If there are still tasks and we executed less than n+1, add idle time
        if task_counts and len(executed) == n + 1:
            # We filled the entire cycle, no idle needed
            pass
        elif task_counts:
            # We need to add idle time to complete the cycle
            time += (n + 1 - len(executed))

    return time


def main():
    """Test the least_interval functions with example cases."""
    test_cases = [
        (["A","A","A","B","B","B"], 2),
        (["A","A","A","B","B","B"], 0),
        (["A","A","A","A","A","A","B","C","D","E","F","G"], 2),
        (["A","A","A","B","B","B"], 3),
        (["A"], 2),
        (["A","B"], 2),
    ]

    expected = [8, 6, 16, 10, 1, 2]

    for i, (tasks, n) in enumerate(test_cases):
        result1 = least_interval(tasks[:], n)
        result2 = least_interval_simulation(tasks[:], n)

        status1 = "✓" if result1 == expected[i] else "✗"
        status2 = "✓" if result2 == expected[i] else "✗"

        print(f"Test {i+1}:")
        print(f"  Tasks:      {tasks}")
        print(f"  n:          {n}")
        print(f"  Formula:    {result1} {status1}")
        print(f"  Simulation: {result2} {status2}")
        print(f"  Expected:   {expected[i]}")
        print()


if __name__ == "__main__":
    main()