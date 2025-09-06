package types

import "fmt"

type Point struct {
	x, Y int
}

func Run2() {
	//相当于 p := new(Point); *pp = {1,2}
	p := &Point{1, 2}
	newP := scale(p, 20)

	fmt.Println("-----ch4 >>> type2.go start------")
	fmt.Println(p)
	fmt.Println(newP)
	fmt.Println("-----ch4 >>> type2.go end------")
}

func scale(p *Point, factor int) *Point {
	p.x = p.x * factor
	return p
}
