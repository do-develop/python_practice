class Solution:
    def countPairs(self, words: List[str]) -> int:
        mp = defaultdict(int)
        for word in words:
            diff = []
            for i in range(len(word)):
                diff.append((ord(word[i]) - ord(word[i - 1]) + 26) % 26)
            mp[tuple(diff)] += 1

        count = 0
        for word in mp:
            if mp[word] > 1:
                total = mp[word]
                count += total * (total - 1) // 2
        return count
