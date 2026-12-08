# Day 4: Perilous Pier

## Part 1

### Goal

Find "the fewest number of instructions required to reprint each barcode in the list" and
report "the total number of required instructions".

### Terms

- **List** (the puzzle input): the list of all existing barcodes; "each line of text in the list
  represents a single barcode".
- **Barcode**: "an ordered list of any of six colors"; one line of the list.
- **Color**: one of "red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)".
- **Illegible color**: a position where "a color can't be determined, a question mark (?) is
  given instead".
- **Position**: the place of one color or illegible color in a barcode, counted from 0 at the
  left.
- **Length**: the number of positions in a barcode.
- **Instruction**: "Each instruction consists of a single color".
- **Instructions**: the "sequence of instructions" given to the barcode printer for one barcode.
- **Barcode printer**: repeats "that list of instructions until it has produced a barcode of the
  desired length"; the rest is "cut off automatically".
- **Match**: printed output matches a barcode when it has "all of the known colors in the
  correct positions"; illegible colors match any color.
- **Required instructions**: the fewest instructions whose printed output matches the barcode.

### Input format

One barcode per line, each a non-empty string of the characters `r`, `o`, `y`, `g`, `b`, `v`
and `?`. A trailing newline is allowed.

### Rules

1. For a barcode of length `n`, instructions of count `k` (at least 1) print a barcode of
   length `n` whose color at position `i` is instruction number `i mod k`.
2. Instructions are chosen freely per barcode; nothing carries over between barcodes.
3. The printed output matches when every position that is not an illegible color gets the same
   color as the barcode. Illegible colors may get any color.
4. So a count `k` works when, for each `j` from 0 to `k-1`, all known colors at positions
   `j`, `j+k`, `j+2k`, ... are the same color.
5. The required instructions of a barcode are the smallest count `k` that works. `k = n`
   always works, so the answer is at most the length.
6. The answer is the sum of required instructions over all barcodes in the list.

### Acceptance criteria

Input:

```text
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
```

Expected answer: `16` (3 + 2 + 5 + 4 + 1 + 1)

Per barcode, from the puzzle:

| Barcode      | Required instructions |
| ------------ | --------------------- |
| `rgbrgbrgbr` | `3`                   |
| `?rv`        | `2`                   |
| `o??v???y`   | `5`                   |
| `??bg?v??`   | `4`                   |
| `??b?????`   | `1`                   |
| `???`        | `1`                   |

### Edge cases

- The last repetition may be partial: `rgb` prints `rgbrgbrgbr` (first barcode).
- A barcode of only illegible colors still needs one instruction (`???` needs `1`).

## Part 2

### Part 2 goal

Treat the whole list as "one barcode" and find "the fewest number of instructions required to
reprint the single giant barcode".

### Part 2 terms

All part 1 terms apply, plus:

- **Document** (the puzzle input): the text the Elves gave; it "wasn't a list of barcodes - it
  was one barcode", with "random newlines" in it.
- **Giant barcode**: "the actual, very long barcode" left after "removing all of the newlines"
  in the document.

### Part 2 input format

Same as part 1: lines of the characters `r`, `o`, `y`, `g`, `b`, `v` and `?`, of varying
lengths. A trailing newline is allowed.

### Part 2 rules

1. Remove all newlines from the document, joining its lines in order into the giant barcode.
2. The answer is the required instructions of the giant barcode, by part 1 rules 1, 3, 4 and 5.

### Part 2 acceptance criteria

Input:

```text
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
```

Giant barcode:

```text
rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r
```

Expected answer: `16` (for example `rrovbrgogryybvro`)

### Part 2 edge cases

- Line breaks carry no meaning: a repetition of the instructions may span several lines.
