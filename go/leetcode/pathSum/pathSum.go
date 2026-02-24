package pathsum

func getSubSum(root *TreeNode) (sums []int) {
	if root.Left == nil && root.Right == nil {
		return append(sums, root.Val)
	}

	if root.Left != nil {
		for _, num := range getSubSum(root.Left) {
			sums = append(sums, root.Val+num)
		}
	}
	if root.Right != nil {
		for _, num := range getSubSum(root.Right) {
			sums = append(sums, root.Val+num)
		}
	}

	return sums
}

func hasPathSum(root *TreeNode, targetSum int) bool {
	if root == nil {
		return false
	}

	sums := getSubSum(root)

	for _, num := range sums {
		if num == targetSum {
			return true
		}
	}

	return false
}
