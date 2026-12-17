func minOperations(nums []int, target []int) int {
    ops := make(map[int]bool)

    for i := 0; i < len(nums); i++ {
        if nums[i] != target[i] {
            ops[nums[i]] = true
        }
    }
    return len(ops)
}