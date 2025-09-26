# Evaluate Reverse Polish Notation

## Problem Statement

Evaluate the value of an arithmetic expression in Reverse Polish Notation.

Valid operators are `+`, `-`, `*`, and `/`. Each operand may be an integer or another expression.

**Note** that division between two integers should truncate toward zero.

It is guaranteed that the given RPN expression is always valid. That means the expression would always evaluate to a result, and there will not be any division by zero operation.

## Examples

### Example 1

```text
Input: tokens = ["2","1","+","3","*"]
Output: 9
Explanation: ((2 + 1) * 3) = 9
```

### Example 2

```text
Input: tokens = ["4","13","5","/","+"]
Output: 6
Explanation: (4 + (13 / 5)) = 6
```

### Example 3

```text
Input: tokens = ["10","6","9","3","+","-11","*","/","*","17","+","5","+"]
Output: 22
Explanation: ((10 * (6 / ((9 + 3) * -11))) + 17) + 5 = 22
```

## Constraints

- `1 <= tokens.length <= 10^4`
- `tokens[i]` is either an operator: `"+"`, `"-"`, `"*"`, or `"/"`, or an integer in the range `[-200, 200]`.

## Solution Approach

### Stack-Based Solution

Use a stack to process the tokens:

1. If token is a number, push it onto the stack
2. If token is an operator, pop two operands, apply operation, push result back

**Time Complexity:** O(n)
**Space Complexity:** O(n)

## Key Insights

1. RPN (postfix notation) eliminates need for parentheses and operator precedence
2. Stack naturally handles the evaluation order
3. Division should truncate toward zero (use `int(a/b)` in Python)
4. Always pop in reverse order: second operand first, then first operand

## Tags

- Array
- Math
- Stack
