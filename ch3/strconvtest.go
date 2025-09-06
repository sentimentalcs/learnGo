package ch3

import (
	"fmt"
	"strconv"
)

func TestStrConv() {
	a := "10"
	b, _ := strconv.ParseInt(a, 10, 64)
	fmt.Println(b)
	a = "299.32131231"
	var c int
	c, _ = strconv.Atoi(a)
	fmt.Println(c)

	d := 123
	s := strconv.FormatInt(int64(d), 10)
	splus := fmt.Sprintf("x=%d", d)
	fmt.Println(s)
	fmt.Println(splus)
}
