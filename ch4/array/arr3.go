package array

import "fmt"

func Run3() {

	var q [3]int = [3]int{1, 2, 3}
	var r [3]int = [3]int{1, 2}
	fmt.Println(r[2])
	fmt.Println(q[2])

	s := [...]int{1, 2, 3, 4, 5}
	fmt.Printf("%T\n", s)
}
