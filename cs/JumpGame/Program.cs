

public class Solution {
	public static void Main() {
		List<List<int>> tests = new List<List<int>>{
			new List<int> {0},
			new List<int> {0, 1},
			new List<int> {2, 3, 1, 1, 4},
			new List<int> {3, 2, 1, 0, 4},
			new List<int> {20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0},
		};

		foreach (List<int> test in tests) {
			// string items = "[";
			// foreach (int num in test) {
			// 	items += num + " ";
			// }
			Console.WriteLine(String.Format("[{0}]: {1}", String.Join(' ', test), CanJump(test.ToArray())));
		}

	}

	public static bool CanJump(int[] nums) {
		// Console.WriteLine("{0}", nums.Count);
		if (nums.Length == 1) {
			return true;
		}

		if (nums[0] == 0) {
			return false;
		}

		for (int jumps = nums[0]; jumps >= 1; jumps--) {
			if (jumps > nums.Length) {
				continue;
			}

			if (jumps == nums.Length - 1) {
				return true;
			}

			// Console.WriteLine("{0} {1}", jumps, nums.Length);

			List<int> newNums = new List<int>();
			for (int i = jumps; i < nums.Length; i++) {
				newNums.Add(nums[i]);
			}

			if (CanJump(newNums.ToArray())) {
				return true;
			}
		}

		return false;
	}
}