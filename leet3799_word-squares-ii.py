class Solution:
    def wordSquares(self, words: List[str]) -> List[List[str]]:
        words.sort()
        candidates = []

        for (top, left, right, bottom) in permutations(words, 4):
            if top[0] == left[0] and top[3] == right[0]:
                if bottom[0] == left[3] and bottom[3] == right[3]:
                    candidates.append([top, left, right, bottom])
        
        return candidates