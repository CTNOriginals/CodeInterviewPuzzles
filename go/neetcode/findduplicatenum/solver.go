package findduplicatenum

func findDuplicate(nums []int) int {
	var slow int
	var fast int

	for {
		slow = nums[slow]
		fast = nums[fast]
		fast = nums[fast]

		if slow == fast {
			slow = 0

			for slow != fast {
				slow = nums[slow]
				fast = nums[fast]
			}

			return slow
		}
	}
}
