package main

func f(x, y int) int {
	return x + g(y)
}

func g(x int) int {
	return x
}

func main() {
	f(1, 2)
}
