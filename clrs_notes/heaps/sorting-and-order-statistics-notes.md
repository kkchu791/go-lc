### Sorting and Order Statistics

Sorting problem:
Input: a sequence of n numbers (a1, a2...an).
Output: a permutation of the input sequence such that a1 <= a2 <= ... <= an

record - contains a key (value to be sorted)
satellite data - the rest of the record

permutes - change the order or arrangement of a set of things

Often we permute an array of pointers to records rather than records themselves to minimize data movement.

Why sorting is fundamental problem in algos:
- apps need sorted info
- algo use sorting as a key subroutine (function, named resuable piece of code)
- sorting has many approaches to learn
- we can prove a lower bound for sorting
- alot fo engineering issues when impl sorting

subroutine - (func, procedure, or method) - a named resuable block of code designed to perform a specific task.

insertion - O(n^2) - fast in place sorting algo for small input sizes
merge - O(nlgn) - does not operate in place

heapsorts - O(nlgn) - sorts in place
quicksort - O(n^2) - running time is O(nlogn) and generally out performs heapsort in practice. Popular for large arrays

The others:
Radix sort
counting sort
bucket sort
order statistic aglo

