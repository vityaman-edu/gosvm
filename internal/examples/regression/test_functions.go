package main

// High Coverage Means OK

func testPhi() int {
	a, b := 1, 2
	for i := 0; i < 1; i++ {
		a, b = b, a
	}

	r := a*10 + b
	if r != 21 {
		return r
	}

	t1 := 1
	t2 := 2
	t3 := 3
	return t1 + t2 + t3
}

func main() {

}
