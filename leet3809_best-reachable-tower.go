func bestTower(towers [][]int, center []int, radius int) []int {
    maxq := -1
    var bestx, besty int
    for i := 0; i < len(towers); i++ {
        if abs(center[0] - towers[i][0]) + abs(center[1] - towers[i][1]) <= radius {
            if towers[i][2] > maxq {
                bestx = towers[i][0]
                besty = towers[i][1]
                maxq = towers[i][2]
            } else if towers[i][2] == maxq {
                if towers[i][0] < bestx || (towers[i][0] == bestx && towers[i][1] < besty) {
                    bestx = towers[i][0]
                    besty = towers[i][1]
                }
            }
        }
    }

    if maxq == -1 {
        return []int{-1, -1}
    }
    return []int{bestx, besty}
}

func abs(x int) int {
    if x < 0 {
        return -x
    }
    return x
}