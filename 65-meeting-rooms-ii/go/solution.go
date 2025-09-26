package main

import (
	"container/heap"
	"fmt"
	"sort"
)

// minMeetingRooms finds minimum number of meeting rooms required using min heap approach.
// Time Complexity: O(n log n)
// Space Complexity: O(n)
func minMeetingRooms(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	// Sort meetings by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	// Min heap to track end times of ongoing meetings
	h := &IntHeap{}
	heap.Init(h)

	for _, interval := range intervals {
		start, end := interval[0], interval[1]

		// Remove all meetings that have ended
		for h.Len() > 0 && (*h)[0] <= start {
			heap.Pop(h)
		}

		// Add current meeting's end time
		heap.Push(h, end)
	}

	// Maximum concurrent meetings is the answer
	return h.Len()
}

// Event represents a meeting start or end event
type Event struct {
	time      int
	eventType int // 1 for start, -1 for end
}

// minMeetingRoomsEvents finds minimum number of meeting rooms using event processing approach.
func minMeetingRoomsEvents(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	var events []Event

	// Create start and end events
	for _, interval := range intervals {
		start, end := interval[0], interval[1]
		events = append(events, Event{start, 1}) // Meeting starts (+1 room)
		events = append(events, Event{end, -1})  // Meeting ends (-1 room)
	}

	// Sort events (end events come before start events for same time)
	sort.Slice(events, func(i, j int) bool {
		if events[i].time == events[j].time {
			return events[i].eventType < events[j].eventType
		}
		return events[i].time < events[j].time
	})

	currentRooms := 0
	maxRooms := 0

	for _, event := range events {
		currentRooms += event.eventType
		if currentRooms > maxRooms {
			maxRooms = currentRooms
		}
	}

	return maxRooms
}

// minMeetingRoomsTwoPointers finds minimum number of meeting rooms using two pointers approach.
func minMeetingRoomsTwoPointers(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	starts := make([]int, len(intervals))
	ends := make([]int, len(intervals))

	for i, interval := range intervals {
		starts[i] = interval[0]
		ends[i] = interval[1]
	}

	sort.Ints(starts)
	sort.Ints(ends)

	startPtr, endPtr := 0, 0
	roomsNeeded, maxRooms := 0, 0

	for startPtr < len(starts) {
		// If a meeting starts before or when another ends
		if starts[startPtr] < ends[endPtr] {
			roomsNeeded++
			startPtr++
		} else {
			roomsNeeded--
			endPtr++
		}

		if roomsNeeded > maxRooms {
			maxRooms = roomsNeeded
		}
	}

	return maxRooms
}

// IntHeap implements a min heap for integers
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func main() {
	// Test cases
	testCases := []struct {
		intervals [][]int
		expected  int
	}{
		{[][]int{{0, 30}, {5, 10}, {15, 20}}, 2},
		{[][]int{{7, 10}, {2, 4}}, 1},
		{[][]int{{1, 5}}, 1},
		{[][]int{}, 0},
		{[][]int{{1, 2}, {2, 3}, {3, 4}}, 1},
		{[][]int{{1, 4}, {2, 3}}, 2},
		{[][]int{{0, 30}, {5, 10}, {15, 20}, {5, 8}, {9, 12}}, 3},
	}

	for i, tc := range testCases {
		result1 := minMeetingRooms(copyIntervals(tc.intervals))
		result2 := minMeetingRoomsEvents(copyIntervals(tc.intervals))
		result3 := minMeetingRoomsTwoPointers(copyIntervals(tc.intervals))

		status1 := "✓"
		if result1 != tc.expected {
			status1 = "✗"
		}

		status2 := "✓"
		if result2 != tc.expected {
			status2 = "✗"
		}

		status3 := "✓"
		if result3 != tc.expected {
			status3 = "✗"
		}

		fmt.Printf("Test %d: %s heap(%v) = %d\n", i+1, status1, tc.intervals, result1)
		fmt.Printf("         %s events(%v) = %d\n", status2, tc.intervals, result2)
		fmt.Printf("         %s two_pointers(%v) = %d, expected %d\n", status3, tc.intervals, result3, tc.expected)
	}
}

// Helper function to create a copy of intervals
func copyIntervals(intervals [][]int) [][]int {
	result := make([][]int, len(intervals))
	for i, interval := range intervals {
		result[i] = make([]int, len(interval))
		copy(result[i], interval)
	}
	return result
}
