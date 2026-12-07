package bst

import (
	"iter"
)

func (t *BST[K, V]) InOrder() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var stack []*node[K, V]
		curr := t.root

		for curr != nil || len(stack) > 0 {
			for curr != nil {
				stack = append(stack, curr)
				curr = curr.left
			}

			curr = stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if !yield(curr.key, curr.value) {
				return
			}
			curr = curr.right
		}
	}
}

func (t *BST[K, V]) PreOrder() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var walk func(*node[K, V]) bool
		walk = func(n *node[K, V]) bool {
			if n == nil {
				return true
			}
			if !yield(n.key, n.value) {
				return false
			}
			return walk(n.left) && walk(n.right)
		}
		walk(t.root)
	}
}

func (t *BST[K, V]) PostOrder() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var walk func(*node[K, V]) bool
		walk = func(n *node[K, V]) bool {
			if n == nil {
				return true
			}
			if !walk(n.left) || !walk(n.right) {
				return false
			}
			return yield(n.key, n.value)
		}
		walk(t.root)
	}
}
