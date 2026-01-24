# LEM IN


## Project Logic
lem-in is a Go program that replicates an ant farm digitally. The goal is to move all ants from the start room to the end room in the minimum amount of turns following strict movement rules.

## Requirements
- Go 1.20+

## Input Format
- The first non-comment line must be a positive integer
- Define each room with the format:
``` bash
room_name x y
```
- Links (such as start-A) define a connection between two rooms

Example input:
```
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1
```

## Output Format
L<ant_number>-<room_name>

Example:
```
L1-2
L1-3 L2-2
L1-1 L2-3 L3-2
L2-1 L3-3 L4-2
L3-1 L4-3
L4-1
```

## Usage
To use the program, run:

```bash
go run . <filename.txt>
```


### Pathfinding - Detailed Explanation
Pathfinding is about finding the optimal way to move all ants from START to END in the minimum number of turns.

Understanding the Problem
Key Insight: It's NOT just finding the shortest path!
Example:

You have 10 ants
Path A: 3 rooms long
Path B: 5 rooms long

Question: Should you send all ants through Path A (shortest)?
Answer: NO! Using BOTH paths simultaneously might be faster!
Why Use Multiple Paths?
Using only Path A (3 rooms):

Turn 1: Ant1 moves
Turn 2: Ant2 moves, Ant1 moves
Turn 3: Ant3 moves, Ant2 moves, Ant1 arrives
...continues...
Total: ~12 turns

Using Path A (3 rooms) AND Path B (5 rooms):

More ants can move simultaneously
Less congestion
Total: ~7 turns ✅


The Algorithm Strategy
Phase 1: Find ALL Possible Paths (BFS/DFS)
Phase 2: Select Best Combination of Paths
Phase 3: Distribute Ants Across Paths
Phase 4: Simulate Movement Turn by Turn

Phase 1: Find All Paths Using BFS
What is BFS (Breadth-First Search)?
BFS explores the graph level by level, guaranteeing the shortest path.
Start → [neighbors] → [neighbors of neighbors] → ... → End
Algorithm Steps:

Start from START room
Visit all neighbors
Track the path taken to reach each room
Stop when you reach END room
Repeat to find alternative paths