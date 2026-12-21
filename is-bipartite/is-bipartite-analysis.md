# Intuition
no idea, it requires sort of tracking what the u was compared to its neighbors and the neighbors should be an alternative to u.

# Approach
DFS with a color tracking
0 is undiscoverd
1 is belonging to one set
-1 is blonging to another set

# Complexity
- Time complexity:
O(V+E), since we go through the adj list.

- Space complexity:
O(V) for colors
