package main

func debug(r int) {
	x := 1
	y := &x

	if *y == r {
		panic("expect")
	}
}

func main() {

}
