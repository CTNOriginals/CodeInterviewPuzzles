public class Solution {
	public static void Main() {
		Console.WriteLine("\n\nawdawdGello");
	}

	public static bool CanJump(int[] nums) {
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

			if (CanJump(new System.ArraySegment<int>(nums, jumps, nums.Length - 1).Array!)) {
				return true;
			}
		}

		return false;
	}
}