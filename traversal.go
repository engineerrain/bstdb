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
