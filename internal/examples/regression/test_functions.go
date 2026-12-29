package main

func testPhi(r int) {
	a, b := 1, 2
	for i := 0; i < 1; i++ {
		a, b = b, a
	}

	y := a*10 + b
	if y == r {
		panic("expect")
	}
}

func main() {

}
