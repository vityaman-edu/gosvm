package main

func f(x, y int) int {
	return x + g(y)
}

func g(x int) int {
	return x * 3
}

func main() {
	f(1, 2)
}
