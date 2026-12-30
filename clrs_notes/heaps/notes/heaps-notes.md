### heaps

(binary) heap data structure is an array object that we can view as a nearly complete binary tree.

Binary tree - each node has at most 2 children, referred to as the left child and the right child

```
Parent(i)
	return [i/2]
	
	//shift i right on bit position
Left(i)
	return 2i
	
	// can compute 2i in one instruction by shifting the binary rep of i by one bit position
	
Right(i)
	return 2i + 1
	
	//computes by shifting the binary rep of i left by one bit position and then adding in a 1 as the lower order bit

```
2 kinds of binary heaps:
max-heaps - is that every node `i` other than the root, A[Parent[i]] >= A[i], the value of a node is at most the value of its parent, thus the largest element in a max heap is stored at the root.

min-heaps - is that every node `i` other than the root, A[Parent[i]] <= A[i], smallest element in a min-heap is at the root.

They satisfy a heap property (the specifics depend on the kind of heap)

heapsort algo we use max-heaps
priority queues  we use min-heaps

height of heap - height of its root
height of a node in a heap to be a number of edges on the the longest simple downward path from the node to a leaf

max-heapify - O(logn) - key to maintaining the max-heap property
build-max-heap O(n) - produces a max-heap from an unordered input array
heap sort - O(nlgn) - sorts an array in place

max-heap-insert
heap-extract-max
heap-increase-key
heap-maximum                  (all 4) O(lgn) - allow the heap data structure to implement a priority queue