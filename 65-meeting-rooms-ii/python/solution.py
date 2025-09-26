from typing import List
import heapq


def min_meeting_rooms(intervals: List[List[int]]) -> int:
    """
    Find minimum number of meeting rooms required using min heap approach.

    Args:
        intervals: List of meeting intervals [start, end]

    Returns:
        Minimum number of conference rooms required

    Time Complexity: O(n log n)
    Space Complexity: O(n)
    """
    if not intervals:
        return 0

    # Sort meetings by start time
    intervals.sort(key=lambda x: x[0])

    # Min heap to track end times of ongoing meetings
    heap = []

    for start, end in intervals:
        # Remove all meetings that have ended
        while heap and heap[0] <= start:
            heapq.heappop(heap)

        # Add current meeting's end time
        heapq.heappush(heap, end)

    # Maximum concurrent meetings is the answer
    return len(heap)


def min_meeting_rooms_events(intervals: List[List[int]]) -> int:
    """
    Find minimum number of meeting rooms using event processing approach.

    Time Complexity: O(n log n)
    Space Complexity: O(n)
    """
    if not intervals:
        return 0

    events = []

    # Create start and end events
    for start, end in intervals:
        events.append((start, 1))    # Meeting starts (+1 room)
        events.append((end, -1))     # Meeting ends (-1 room)

    # Sort events (end events come before start events for same time)
    events.sort(key=lambda x: (x[0], x[1]))

    current_rooms = 0
    max_rooms = 0

    for time, event_type in events:
        current_rooms += event_type
        max_rooms = max(max_rooms, current_rooms)

    return max_rooms


def min_meeting_rooms_two_pointers(intervals: List[List[int]]) -> int:
    """
    Find minimum number of meeting rooms using two pointers approach.

    Time Complexity: O(n log n)
    Space Complexity: O(n)
    """
    if not intervals:
        return 0

    starts = sorted([interval[0] for interval in intervals])
    ends = sorted([interval[1] for interval in intervals])

    start_ptr = end_ptr = 0
    rooms_needed = max_rooms = 0

    while start_ptr < len(starts):
        # If a meeting starts before or when another ends
        if starts[start_ptr] < ends[end_ptr]:
            rooms_needed += 1
            start_ptr += 1
        else:
            rooms_needed -= 1
            end_ptr += 1

        max_rooms = max(max_rooms, rooms_needed)

    return max_rooms


def main():
    """Test the min_meeting_rooms function with example cases."""
    test_cases = [
        ([[0, 30], [5, 10], [15, 20]], 2),
        ([[7, 10], [2, 4]], 1),
        ([[1, 5]], 1),
        ([], 0),
        ([[1, 2], [2, 3], [3, 4]], 1),
        ([[1, 4], [2, 3]], 2),
        ([[0, 30], [5, 10], [15, 20], [5, 8], [9, 12]], 3),
    ]

    for i, (intervals, expected) in enumerate(test_cases):
        result1 = min_meeting_rooms(intervals.copy())
        result2 = min_meeting_rooms_events(intervals.copy())
        result3 = min_meeting_rooms_two_pointers(intervals.copy())

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"
        status3 = "✓" if result3 == expected else "✗"

        print(f"Test {i + 1}: {status1} heap({intervals}) = {result1}")
        print(f"         {status2} events({intervals}) = {result2}")
        print(f"         {status3} two_pointers({intervals}) = {result3}, expected {expected}")


if __name__ == "__main__":
    main()