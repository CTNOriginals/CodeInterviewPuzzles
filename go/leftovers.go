// I did not have a file structure yet when i made these things, but i dont want to throw m away either so ill keep m here.

package main

import "fmt"

func splitInt(n int) []int {
	slc := []int{}
	for n > 0 {
		slc = append(slc, n%10)
		n = n / 10
	}
	return slc
}

func GetBit(split []string, index int) byte {
	if index >= len(split) || split[index] == "0" {
		return 0b0
	}

	return 0b1
}

func stringToBin(s string) (binString string) {
	for _, c := range s {
		binString = fmt.Sprintf("%s%b", binString, c)
	}
	return
}

func reverse(arr []string) (ret []string) {
	ret = make([]string, len(arr))

	for i, str := range arr {
		ret[len(arr)-1-i] = str
	}

	return ret
}

func twoSum(nums []int, target int) (ret []int) {
	for i := range nums {
		for j := range nums {
			if i == j {
				continue
			}

			if (nums[i] + nums[j]) == target {
				ret = append(ret, i, j)
				break
			}
		}

		if len(ret) > 0 {
			break
		}
	}

	return ret
}
