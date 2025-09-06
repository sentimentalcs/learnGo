package tempconv

import "fmt"

func init() {
	fmt.Println("temconv.conv.go init triggers")
}
func CToF(c Celisus) Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func FToC(f Fahrenheit) Celisus {
	return Celisus((f - 32) * 5 / 9)
}
