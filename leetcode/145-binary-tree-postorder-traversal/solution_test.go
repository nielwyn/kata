package binarytreepostordertraversal

import (
	"reflect"
	"testing"
)

func buildTree(vals []any) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}

	root := &TreeNode{Val: vals[0].(int)}
	queue := []*TreeNode{root}
	i := 1

	for len(queue) > 0 && i < len(vals) {
		curr := queue[0]
		queue = queue[1:]

		if i < len(vals) && vals[i] != nil {
			curr.Left = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, curr.Left)
		}
		i++

		if i < len(vals) && vals[i] != nil {
			curr.Right = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, curr.Right)
		}
		i++
	}

	return root
}

func TestPostorderTraversal(t *testing.T) {
	tests := []struct {
		name  string
		input []any
		want  []int
	}{
		{
			name:  "Example 1",
			input: []any{1, nil, 2, 3},
			want:  []int{3, 2, 1},
		},
		{
			name:  "Example 2",
			input: []any{1, 2, 3, 4, 5, nil, 8, nil, nil, 6, 7, 9},
			want:  []int{4, 6, 7, 5, 2, 9, 8, 3, 1},
		},
		{
			name:  "Example 3 - empty tree",
			input: []any{},
			want:  []int{},
		},
		{
			name:  "Example 4 - single node",
			input: []any{1},
			want:  []int{1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := buildTree(tt.input)
			got := postorderTraversal(root)

			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("postorderTraversal(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
