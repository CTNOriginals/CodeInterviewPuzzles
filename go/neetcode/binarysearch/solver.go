package binarysearch

import "fmt"

func search(nums []int, target int) int {
	var channel = make(chan int, 1)

	go searcher(channel, nums, 0, target)

	var msg int
	// done:
	for range len(nums) {
		msg = <-channel
		fmt.Printf("msg: %v\n", msg)

		switch msg {
		case -1:
			continue
		default:
			return msg
		}
	}

	return -1
}

func searcher(channel chan int, nums []int, i int, target int) {
	if i == len(nums) {
		return
	}

	go searcher(channel, nums, i+1, target)

	if nums[i] == target {
		channel <- i
		return
	}

	channel <- -1
}
