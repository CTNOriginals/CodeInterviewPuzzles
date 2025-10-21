package projects

import "fmt"

func TestXor() {
	var x = []int{2, 1, 3}
	var y = []int{10, 2, 5, 0}

	var out = xorAllNums(x, y)

	fmt.Printf("XOR: %d\n", out)
}

// ----

func xor(a []int, b []int, out *int) {
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			*out = *out ^ (a[i] ^ b[j])
		}
	}
}

func xorAllNums(nums1 []int, nums2 []int) int {
	var cutoff = 2
	var initial = 0
	var sum *int = &initial

	if max(len(nums1), len(nums2)) < cutoff {
		xor(nums1, nums2, sum)
		return *sum
	}

	var parts = len(nums2) / cutoff

	for i := range parts {
		var start = i * cutoff
		go xor(nums1, nums2[start:start+cutoff], sum)
	}

	if len(nums2) > parts {
		go xor(nums1, nums2[parts*cutoff:], sum)
	}

	return *sum
}
