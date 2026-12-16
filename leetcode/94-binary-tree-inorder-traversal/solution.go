// Given the root of a binary tree, return the inorder traversal of its nodes' values.
//
// Example 1:
// Input: root = [1,null,2,3]
// Output: [1,3,2]
//
// Example 2:
// Input: root = [1,2,3,4,5,null,8,null,null,6,7,9]
// Output: [4,2,6,5,7,1,3,9,8]
//
// Example 3:
// Input: root = []
// Output: []
//
// Example 4:
// Input: root = [1]
// Output: [1]
//
// Constraints:
// The number of nodes in the tree is in the range [0, 100].
// -100 <= Node.val <= 100
//
// Follow up: Recursive solution is trivial, could you do it iteratively?

package binarytreeinordertraversal

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// O(n) time, O(h) space
// func inorderTraversal(root *TreeNode) []int {
// 	if root == nil {
// 		return nil
// 	}
// 	out := inorderTraversal(root.Left)
// 	out = append(out, root.Val)
// 	out = append(out, inorderTraversal(root.Right)...)
// 	return out
// }

// Follow up: iteratively
// O(n) time, O(h) space
func inorderTraversal(root *TreeNode) []int {
	var out []int
	var stack []*TreeNode
	curr := root
	for curr != nil || len(stack) > 0 {
		for curr != nil {
			stack = append(stack, curr)
			curr = curr.Left
		}
		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		out = append(out, curr.Val)
		curr = curr.Right
	}
	return out
}

// TODO: revisit inorder/preorder/postorder traversal
