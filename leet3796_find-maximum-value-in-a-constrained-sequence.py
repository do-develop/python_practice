class Solution:
    def findMaxVal(self, n: int, restrictions: List[List[int]], diff: List[int]) -> int:
        dp = [inf] * n
        dp[0] = 0

        for i, v in restrictions:
            dp[i] = v
        
        for i in range(1, n):
            dp[i] = min(dp[i], dp[i - 1] + diff[i - 1])
        
        for i in range(n - 2, -1, -1):
            dp[i] = min(dp[i], dp[i + 1] + diff[i])
        
        return max(dp)