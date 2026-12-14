func centeredSubarrays(nums []int) int {
    N := len(nums)
    count := 0

    for i := 0; i < N; i++ {
        seen := make(map[int]bool)
        sum := 0

        for j := i; j < N; j++ {
            seen[nums[j]] = true
            sum += nums[j]
            if seen[sum] {
                count++
            }
        }
    }
    return count
}