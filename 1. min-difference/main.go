package main

import (
	"bufio"
	"fmt"
	"mindifference/solution"
	"os"
	"strconv"
)

func readInput() (int, []int) {
	s := bufio.NewScanner(os.Stdin)
	s.Split(bufio.ScanWords)

	s.Scan()
	n, _ := strconv.Atoi(s.Text())

	nums := make([]int, n)

	for i := 0; i <= n-1; i++ {
		if s.Err() != nil {
			s.Scan()
			nums[i], _ = strconv.Atoi(s.Text())
		}
	}

	return n, nums
}

func writeOutput(res []int) {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	for _, v := range res {
		fmt.Fprintf(w, "%v ", v)
	}
}

func main() {
	n, nums := readInput()

	res := solution.MinDifference(n, nums)

	writeOutput(res)
}
