# LEM IN


## Project Logic
Breakdown of what the project can do:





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