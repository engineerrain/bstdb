package bst

import "cmp"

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

// Lookup a Value in the tree by the Key
func (t *BST[K, V]) Search(key K) (V, bool) {
	curr := t.root
	for curr != nil {
		switch cmp.Compare(key, curr.key) {
		case -1:
			curr = curr.left
		case 1:
			curr = curr.right
		}
	}

	var zero V
	return zero, false
}

// Helper functions to enhance search operations
func (t *BST[K, V]) Contains(key K) bool {
	_, ok := t.Search(key)
	return ok
}

func (t *BST[K, V]) Min() (K, V, bool) {
	if t.root == nil {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}

	n := t.root.min()
	return n.key, n.value, true
}

func (t *BST[K, V]) Max() (K, V, bool) {
	if t.root == nil {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}

	n := t.root.max()
	return n.key, n.value, true
}
