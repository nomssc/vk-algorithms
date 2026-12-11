package solution

func MaxRepeats(s string) int {
	if len(s) == 0 {
		return 0
	}

	max, freqs := 0, make(map[rune]int)

	for _, char := range s {
		freq, _ := freqs[char]
		freq++

		if max < freq {
			max = freq
		}

		freqs[char] = freq
	}

	return max
}
