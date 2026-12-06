# Day 1 spec

## Part 1

### Goal

Find the three IDs that occur most often in a list and return their product.

### Input format

Plain text, one integer ID per line. IDs repeat. A trailing newline may be present.

### Rules

1. Parse each line as one integer ID.
2. Count how many times each ID occurs.
3. Select the three IDs with the highest counts.
4. Multiply the three IDs together.
5. The answer is that product as a decimal string.

### Acceptance criteria

Input:

```text
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
```

Expected answer: `186276` (the top three IDs are 76, 57 and 43).

### Edge cases

- Fewer than three distinct IDs: the puzzle does not define the result; return an error.
- A tie for third place is not defined by the puzzle; the example has none.

## Part 2

### Part 2 goal

Find the three IDs that occur least often in the same list and return their product.

### Part 2 input format

Same as part 1.

### Part 2 rules

1. Parse each line as one integer ID.
2. Count how many times each ID occurs.
3. Select the three IDs with the lowest counts.
4. Multiply the three IDs together.
5. The answer is that product as a decimal string.

### Part 2 acceptance criteria

Input: the same list as part 1.

```text
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
```

Expected answer: `193050` (the three least common IDs are 45, 78 and 55).

### Part 2 edge cases

- Fewer than three distinct IDs: return an error, as in part 1.
- A tie for third-least place is not defined by the puzzle; the example has none (counts are 55:1,
  45:2, 78:3, then 76:4).
