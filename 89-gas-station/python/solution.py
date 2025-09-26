from typing import List


def can_complete_circuit(gas: List[int], cost: List[int]) -> int:
    """
    Find starting gas station index to complete the circuit.

    Args:
        gas: Amount of gas at each station
        cost: Cost to travel to next station

    Returns:
        Starting station index, or -1 if impossible

    Time Complexity: O(n) - Single pass through arrays
    Space Complexity: O(1) - Only using constant extra space
    """
    total_gas = sum(gas)
    total_cost = sum(cost)

    # If total gas is less than total cost, impossible to complete circuit
    if total_gas < total_cost:
        return -1

    current_gas = 0
    start = 0

    for i in range(len(gas)):
        # Net gas at current station
        current_gas += gas[i] - cost[i]

        # If we can't reach next station
        if current_gas < 0:
            # Start from next station
            start = i + 1
            current_gas = 0

    return start


def can_complete_circuit_brute_force(gas: List[int], cost: List[int]) -> int:
    """
    Brute force approach: try starting from each station.

    Time Complexity: O(n²) - Try each starting position
    Space Complexity: O(1)
    """
    n = len(gas)

    for start in range(n):
        tank = 0
        can_complete = True

        # Try to complete circuit starting from this station
        for i in range(n):
            station = (start + i) % n
            tank += gas[station] - cost[station]

            # If we run out of gas
            if tank < 0:
                can_complete = False
                break

        if can_complete:
            return start

    return -1


def main():
    """Test the can_complete_circuit functions with example cases."""
    test_cases = [
        ([1, 2, 3, 4, 5], [3, 4, 5, 1, 2]),
        ([2, 3, 4], [3, 4, 3]),
        ([5, 1, 2, 3, 4], [4, 4, 1, 5, 1]),
        ([2], [2]),
        ([5, 8, 2, 8], [6, 5, 6, 6]),
    ]

    expected = [3, -1, 4, 0, 3]

    for i, (gas, cost) in enumerate(test_cases):
        result1 = can_complete_circuit(gas[:], cost[:])
        result2 = can_complete_circuit_brute_force(gas[:], cost[:])

        status1 = "✓" if result1 == expected[i] else "✗"
        status2 = "✓" if result2 == expected[i] else "✗"

        print(f"Test {i+1}:")
        print(f"  Gas:        {gas}")
        print(f"  Cost:       {cost}")
        print(f"  Greedy:     {result1} {status1}")
        print(f"  Brute force: {result2} {status2}")
        print(f"  Expected:   {expected[i]}")
        print()


if __name__ == "__main__":
    main()