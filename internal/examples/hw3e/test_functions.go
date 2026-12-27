package main

func f(x, y int) int {
	return x + g(y)
}

func g(x int) int {
	return x * 3
}

func h(x, y int) int {
	if false {
		return f(x, y)
	}

	if x > y {
		return x + y
	} else {
		return x + y
	}
}

func main() {
	f(1, 2)
}
