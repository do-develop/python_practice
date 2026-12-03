class Solution:
    def minLength(self, nums: List[int], k: int) -> int:
        count = Counter()
        i = 0
        res = inf

        for j, n in enumerate(nums):
            count[n] += 1
            if count[n] == 1:
                k -= n
            
            while k <= 0:
                res = min(res, j - i + 1)
                count[nums[i]] -= 1
                if count[nums[i]] == 0:
                    k += nums[i]
                i += 1
        
        return res if res < inf else -1
