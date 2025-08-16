package conditionals

import "fmt"

func Demo4() {

	a, b, c := 80, 50, 100

	max := a

	if b > max {
		max = b
	}

	if c > max {
		max = c
	}

	fmt.Println("En büyük değer:", max)

}
