package main

func testPhi(y int) {
	a, b := 1, 2
	for i := 0; i < 1; i++ {
		a, b = b, a
	}

	r := a*10 + b
	if r == y {
		panic("expect")
	}
}

func main() {

}
