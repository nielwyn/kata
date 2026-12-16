// Given the root of a binary tree, return the preorder traversal of its nodes' values.
// Input: root = [1,null,2,3]
// Output: [1,2,3]
//
// Example 2:
// Input: root = [1,2,3,4,5,null,8,null,null,6,7,9]
// Output: [1,2,4,5,6,7,3,8,9]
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

package binarytreepreordertraversal

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// O(n) time, O(h) space
// func preorderTraversal(root *TreeNode) []int {
// 	var out []int
// 	var dfs func(*TreeNode)
// 	dfs = func(node *TreeNode) {
// 		if node == nil {
// 			return
// 		}
// 		out = append(out, node.Val)
// 		dfs(node.Left)
// 		dfs(node.Right)
// 	}
// 	dfs(root)
// 	return out
// }

// Follow up: iteratively
// O(n) time, O(h) space
func preorderTraversal(root *TreeNode) []int {
	curr := root
	var stack []*TreeNode
	var out []int
	for curr != nil || len(stack) > 0 {
		for curr != nil {
			stack = append(stack, curr)
			out = append(out, curr.Val)
			curr = curr.Left
		}
		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		curr = curr.Right
	}
	return out
}

// TODO: revisit inorder/preorder/postorder traversal
