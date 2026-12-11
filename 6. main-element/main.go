package main

import (
	"bufio"
	"fmt"
	"mainelement/solution"
	"os"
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

	return &IO{
		s: s,
		w: w,
	}
}

func (o *IO) Close() error {
	return o.w.Flush()
}

func (o *IO) ReadConditions() ([]int, int) {
	o.s.Scan()
	n, _ := strconv.Atoi(o.s.Text())

	elements := make([]int, n)

	for i := 0; i < n; i++ {
		o.s.Scan()
		elements[i], _ = strconv.Atoi(o.s.Text())
	}

	return elements, n
}

func (o *IO) WriteResult(v int) {
	fmt.Fprintln(o.w, v)
}

func main() {
	o := NewIO()
	defer o.Close()

	elements, n := o.ReadConditions()

	res := solution.MainElement(elements, n)

	o.WriteResult(res)
}
