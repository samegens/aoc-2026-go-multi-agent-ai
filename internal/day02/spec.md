# Day 2: Fulminating Farmland

## Part 1

### Goal

Starting at a red waypoint, compute the total distance the robot travels while following its
program.

### Terms

- **Waypoint**: a point the robot can go to. Each waypoint has a color.
- **Color**: one of red (`r`), orange (`o`), yellow (`y`), green (`g`), blue (`b`), violet (`v`).
- **Pattern**: the waypoints repeat forever in the color order `roygbv`.
- **Robot**: starts at a red waypoint (the first waypoint of the pattern).
- **Program** (the puzzle input): a sequence of instructions.
- **Instruction**: a color letter telling the robot which color of waypoint to go to next.
- **Distance**: the number of waypoints the robot travels for one instruction.
- **Total distance**: the sum of the distances of all instructions in the program.

### Input format

A single line of letters, each one of `r`, `o`, `y`, `g`, `b`, `v`. A trailing newline is
allowed.

### Rules

1. The robot starts at a red waypoint.
2. For each instruction, in order, the robot goes to the very next waypoint of the instructed
   color, after its current position.
3. The distance of an instruction is the number of waypoints from the robot's position to that
   next waypoint. It is 1 to 6, never 0: an instruction for the color the robot is on has
   distance 6.
4. The answer is the total distance of the whole program.

### Acceptance criteria

Input:

```text
obbvb
```

Expected answer: `16`

Input:

```text
roygbv
```

Expected answer: `11`

Input:

```text
vbgyor
```

Expected answer: `30`

Input:

```text
vvvvvv
```

Expected answer: `35`

### Edge cases

- An instruction for the current color travels a full 6.
- The program is much longer than the examples.
