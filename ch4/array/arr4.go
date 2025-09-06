package array

import "fmt"

func Run4() {
	type Currency int
	const (
		USD Currency = iota
		EUR
		GBP
		RMB
	)

	symbol := [...]string{USD: "$", RMB: "￥"}
	anotherSymbol := [...]string{0: "test", 1: "go"}
	fmt.Println(RMB, symbol[RMB])
	fmt.Println(anotherSymbol[1])
}
