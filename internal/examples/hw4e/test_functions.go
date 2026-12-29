package main

func testLocalVal(r int) {
	x := 1
	y := x

	if y == r {
		panic("expect")
	}
}

func testLocalRef(r int) {
	x := 1
	y := &x

	if *y == r {
		panic("expect")
	}
}

func testLocalEsc(r int) {
	x := 1
	y := &x

	if *y == r {
		panic("expect")
	}
}

func main() {

}
