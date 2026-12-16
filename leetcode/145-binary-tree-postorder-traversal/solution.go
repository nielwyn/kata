// Given the root of a binary tree, return the postorder traversal of its nodes' values.
//
// Example 1:
// Input: root = [1,null,2,3]
// Output: [3,2,1]
//
// Example 2:
// Input: root = [1,2,3,4,5,null,8,null,null,6,7,9]
// Output: [4,6,7,5,2,9,8,3,1]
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
// The number of the nodes in the tree is in the range [0, 100].
// -100 <= Node.val <= 100
//
// Follow up: Recursive solution is trivial, could you do it iteratively?

package binarytreepostordertraversal

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// O(n) time, O(h) space
// func postorderTraversal(root *TreeNode) []int {
// 	var out []int
// 	var dfs func(*TreeNode)
// 	dfs = func(node *TreeNode) {
// 		if node == nil {
// 			return
// 		}
// 		dfs(node.Left)
// 		dfs(node.Right)
// 		out = append(out, node.Val)
// 	}
// 	dfs(root)
// 	return out
// }

// Follow up: iteratively
// O(n) time, O(h) space
func postorderTraversal(root *TreeNode) []int {
	var out []int
	var stack []*TreeNode
	curr := root
	var lastVisited *TreeNode

	for curr != nil || len(stack) > 0 {
		for curr != nil {
			stack = append(stack, curr)
			curr = curr.Left
		}

		top := stack[len(stack)-1]

		if top.Right != nil && top.Right != lastVisited {
			curr = top.Right
		} else {
			stack = stack[:len(stack)-1]
			out = append(out, top.Val)
			lastVisited = top
		}
	}

	return out
}

// TODO: revisit inorder/preorder/postorder traversal
