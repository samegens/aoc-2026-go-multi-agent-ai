# Day 4 tests

## Part 1

### TestSolvePart1

Calls `day04.SolvePart1(ctx, input)`.

| case                        | input                              | expected                 | covers                                |
| --------------------------- | ---------------------------------- | ------------------------ | ------------------------------------- |
| all illegible               | `???`                              | `1`                      | edge case: only `?` needs 1           |
| mostly illegible            | `??b?????`                         | `1`                      | one known color, k = 1                |
| partial last repetition     | `rgbrgbrgbr`                       | `3`                      | edge case: partial repetition         |
| illegible fills a gap       | `?rv`                              | `2`                      | rule 3: `?` matches any color         |
| sparse known colors         | `??bg?v??`                         | `4`                      | rule 4: positions j, j+k, ...         |
| conflicting colors          | `o??v???y`                         | `5`                      | rule 5: smallest working k            |
| example list                | `example` block                    | `16`                     | acceptance criterion, rule 6: sum     |
| example with final newline  | `example` block plus final newline | `16`                     | input format: trailing newline        |
| unknown character           | `rgx`                              | `aocerr.ErrInvalidInput` | input format: allowed characters only |
| upper case color            | `RGB`                              | `aocerr.ErrInvalidInput` | input format: lower case only         |
| empty line between barcodes | `blank-line` block                 | `aocerr.ErrInvalidInput` | input format: non-empty barcode       |
| space inside barcode        | `rg b`                             | `aocerr.ErrInvalidInput` | input format: allowed characters only |

`example` block:

```text
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
```

`blank-line` block (second line empty):

```text
rgb

rgb
```

## Part 2

### TestSolvePart2

Calls `day04.SolvePart2(ctx, input)`.

| case                       | input                                    | expected                 | covers                                  |
| -------------------------- | ---------------------------------------- | ------------------------ | --------------------------------------- |
| all illegible              | `???`                                    | `1`                      | rule 2: only `?` needs 1                |
| single line                | `rgbrgbrgbr`                             | `3`                      | rule 2: one line is the giant barcode   |
| repetition spans lines     | `span-lines` block                       | `3`                      | edge case: line breaks carry no meaning |
| example document           | `giant-example` block                    | `16`                     | acceptance criterion, rule 1: joined    |
| example with final newline | `giant-example` block plus final newline | `16`                     | input format: trailing newline          |
| unknown character          | `rgx`                                    | `aocerr.ErrInvalidInput` | input format: allowed characters only   |
| upper case color           | `RGB`                                    | `aocerr.ErrInvalidInput` | input format: lower case only           |

`span-lines` block (giant barcode `rgbrgb`, not the sum of the lines):

```text
rgb
rgb
```

`giant-example` block:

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

## New errors

None.
