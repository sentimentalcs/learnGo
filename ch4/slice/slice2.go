package slice

import "fmt"

func Run2() {
	//[...]是数组推断长度，如果省略了这三个点，则就是切片了
	months := []string{1: "January", 2: "Feberay", 3: "March"}
	fmt.Println(months[1], len(months), append(months, "April"))

	var testMkeInt []int = make([]int, 1, 5)
	testMkeInt = append(testMkeInt, 1)

	fmt.Println(testMkeInt)

	//复用mothns数组，避免重新分配
	months = months[:0]
	months = append(months, "Decemeber")
	fmt.Println("reused slice month is:", months, "lenght,", len(months))

}
