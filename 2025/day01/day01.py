#!/usr/bin/env python

import sys

lines = [line.strip() for line in sys.stdin]

dial = 50
p1 = p2 = 0
for line in lines:
    dp = dial

    # Adjust dial by the number of moves specified
    nr = int(line[1:])
    if line[0] == "R":
        nr = -nr
    dial += nr

    # Part2: how many times did we cross '0' during or at the end of the move?
    if dial < 1:
        p2 += int(dial/-100)+1-(dp==0)
    elif dial > 99:
        p2 += int(dial/100)

    # Get dial back into shape - in range of 0-99
    dial %= 100

    # Part1: How many times did we stop at 0 after a rotation?
    p1 += dial == 0

print(f"p1: {p1}\np2: {p2}")
