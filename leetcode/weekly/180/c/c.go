package main

import . "github.com/EndlessCheng/codeforces-go/leetcode/testutil"

// 94. Parcurgerea în ordine a arborelui binar
func inorderTraversal(root *TreeNode) (ans []int) {
	var dfs func(*TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		dfs(node.Left)              // Stânga
		ans = append(ans, node.Val) // Rădăcină (dacă mutăm această linie înainte, devine preordine; dacă o mutăm după, devine postordine)
		dfs(node.Right)             // Dreapta
	}
	dfs(root)
	return
}

// 108. Conversie array sortat în arbore binar de căutare
func sortedArrayToBST(nums []int) *TreeNode {
	if len(nums) == 0 {
		return nil
	}
	m := len(nums) / 2
	return &TreeNode{
		Val:   nums[m],
		Left:  sortedArrayToBST(nums[:m]),
		Right: sortedArrayToBST(nums[m+1:]),
	}
}

func balanceBST(root *TreeNode) *TreeNode {
	nums := inorderTraversal(root)
	return sortedArrayToBST(nums)
}
