package maps

import "fmt"

func Run1() {
	ages := make(map[string]int)
	ages["xiaoming"] = 12
	ages["huahua"] = 11
	fmt.Println(ages)

	ages = map[string]int{
		"alice":   20,
		"charlie": 30,
	}
	delete(ages, "alice")
	fmt.Println(ages)

	//初始化一个空map
	ages = map[string]int{}

	ages["alice"] = 30
	fmt.Println(ages)

	aliceAge, ok := ages["alice"]
	if ok {
		fmt.Println("alice 存在于ages map")
		fmt.Println(aliceAge)
	}

	ages["nicole"] = 25
	ages["michole"] = 35

	//对map进行遍历
	for name, age := range ages {
		fmt.Printf("这是遍历的ages map %s\t%d\n", name, age)
	}
}
