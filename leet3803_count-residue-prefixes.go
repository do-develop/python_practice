func residuePrefixes(s string) int {
    seen := make(map[byte]bool)
    totalResidue := 0
    distinctCount := 0

    for i := 0; i < len(s); i++ {
        if !seen[s[i]] {
            seen[s[i]] = true
            distinctCount++
        }

        if distinctCount == ((i + 1) % 3) {
            totalResidue++
        }
    }

    return totalResidue
}