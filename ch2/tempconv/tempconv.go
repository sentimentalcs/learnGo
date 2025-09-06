package tempconv

import "fmt"

type Celisus float64
type Fahrenheit float64

const (
	AbsoluteZeroC Celisus = -273.15
	FreezingC     Celisus = 0
	BoilingC      Celisus = 100
)

func (c Celisus) String() string { return fmt.Sprintf("%.2f°C", float64(c)) }

func (c Fahrenheit) String() string { return fmt.Sprintf("%.2f°C", float64(c)) }
