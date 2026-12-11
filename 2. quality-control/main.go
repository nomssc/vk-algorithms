package main

import (
	"bufio"
	"fmt"
	"os"
	"qualitycontrol/solution"
	"strconv"
)

type IO struct {
	s *bufio.Scanner
	w *bufio.Writer
}

func NewIO() *IO {
	s := bufio.NewScanner(os.Stdin)
	w := bufio.NewWriter(os.Stdout)

	s.Split(bufio.ScanWords)

	return &IO{s: s, w: w}
}

func (io *IO) Flush() {
	io.w.Flush()
}

func (io *IO) ReadInput() (int, []int) {
	n := 0
	nums := make([]int, n)

	io.s.Scan()
	n, _ = strconv.Atoi(io.s.Text())

	for i := 0; i < n; i++ {
		io.s.Scan()
		nums[i], _ = strconv.Atoi(io.s.Text())
	}

	return n, nums
}

func (io *IO) WriteOutput(res int) {
	fmt.Fprintf(io.w, "%v", res)
}

func main() {
	io := NewIO()
	defer io.Flush()

	n, nums := io.ReadInput()

	res := solution.QualityControl(n, nums)

	io.WriteOutput(res)
}
