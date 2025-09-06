package slice

import "fmt"

func Run1() {

	var runes []rune

	for _, r := range "Hello,世界" {
		fmt.Println(r)
		runes = append(runes, r)
	}

	fmt.Printf("%q\n", runes)

}
