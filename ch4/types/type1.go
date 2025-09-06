package types

import (
	"fmt"
	"time"
)

type Employee struct {
	ID        int
	Name      string
	Address   string
	Dob       time.Time
	Position  string
	salary    int
	ManagerID int
}

func Run1() {

	var edward Employee
	edward.ID = 10001
	edward.Name = "edward zhou"
	edward.salary = 100
	edward.ManagerID = 0
	edward.Position = "Director"

	fmt.Println(edward)
	fmt.Println(edward.Position)
	fmt.Println(&edward.Position)

}
