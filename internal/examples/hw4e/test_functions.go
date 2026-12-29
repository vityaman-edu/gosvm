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

type LightPerson struct {
	ID  int
	Age int
}

func testLightPersonBasic(r int) {
	var p LightPerson
	p.Age = 25
	p.ID = 1001

	if p.Age == r {
		panic("expect")
	}

	if p.ID == r {
		panic("expect")
	}
}

func main() {

}
