func reversePrefix(s string, k int) string {
    if k == 1{
        return s
    }

    arr := strings.Split(s, "")
    left := 0
    right := k - 1

    for left < right {
        arr[left], arr[right] = arr[right], arr[left]

        left++
        right--
    }

    return strings.Join(arr, "")
}