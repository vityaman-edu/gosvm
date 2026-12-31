package main

func testLocalVal(r int) {
	x := 1
	y := x

	if y == r {
		panic("expect")
	}
}

func testLocalPtr(r int) {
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

type Someone struct {
	ID  int
	Age int
}

func testSomeoneInitValNil(r int) {
	var s Someone
	s.Age = 25
	s.ID = 1001

	if s.Age == r {
		panic("expect")
	}

	if s.ID == r {
		panic("expect")
	}
}

func testSomeoneInitValImm(r int) {
	s := Someone{Age: 25, ID: 1001}

	if s.Age == r {
		panic("expect")
	}

	if s.ID == r {
		panic("expect")
	}
}

func testSomeoneInitPtrImm(r int) {
	s := &Someone{Age: 25, ID: 1001}

	if s.Age == r {
		panic("expect")
	}

	if s.ID == r {
		panic("expect")
	}
}

func testNilDereference(a int) int {
	var p *int
	if a == 1 {
		p = nil
	} else {
		p = new(2)
	}
	return *p
}

func testAliasingInt(a, b *int) {
	*a = 1
	*b = 2
	if *a == *b {
		panic("aliased")
	}
}

func main() {

}
