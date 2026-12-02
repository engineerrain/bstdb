package bst

import "cmp"

type node[K cmp.Ordered, V any] struct {
	key   K
	value V
	left  *node[K, V]
	righy *node[K, V]
}

type BST[K cmp.Ordered, V any] struct {
	root *node[K, V]
	size int
}

func (t *BST[K, V]) Len() int {
	return t.size
}
