package array

import "fmt"

func Run1() {

	var a [3]int
	fmt.Println(a[0])
	fmt.Println(a[len(a)-1])

	for i, v := range a {
		fmt.Printf("index=%d val=%d", i, v)
	}

	fmt.Println("")

	for _, v := range a {
		fmt.Printf("%d\n", v)
	}
}
