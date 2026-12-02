package bst

import "cmp"

type node[K cmp.Ordered, V any] struct {
	key   K
	value V
	left  *node[K, V]
	right *node[K, V]
}

type BST[K cmp.Ordered, V any] struct {
	root *node[K, V]
	size int
}

func (t *BST[K, V]) Len() int {
	return t.size
}

// Insert or update a key-value pair in the tree
func (t *BST[K, V]) Insert(key K, value V) bool {
	curr := &t.root

	for *curr != nil {
		switch cmp.Compare(key, (*curr).key) {
		case -1:
			curr = &(*curr).left
		case 1:
			curr = &(*curr).right
		default:
			(*curr).value = value
			return false
		}
	}

	*curr = &node[K, V]{key: key, value: value}
	t.size++
	return true
}
