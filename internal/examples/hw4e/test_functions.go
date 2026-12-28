package main

func testLocalVal() int {
	x := 1
	y := x
	return y
}

func testLocalRef() int {
	x := 1
	y := &x
	return *y
}

func testLocalEsc() *int {
	x := 1
	y := &x
	return y
}

func main() {

}
