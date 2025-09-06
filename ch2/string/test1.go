package string

import "fmt"

func IndexStr() {
	s := "Hello, world!"
	s = `test worlds
	sdfsdf`
	fmt.Println(len(s))
	fmt.Println(s[0], s[7])
}
