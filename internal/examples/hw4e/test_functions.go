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

func set(p *int, v int) {
	*p = v
}

func testPreserveMemoryOnReturn(r int) {
	p := new(1)
	set(p, 2)
	if *p == r {
		panic("expected")
	}
}

func testAliasingInt(a, b *int) {
	*a = 1
	*b = 2
	if *a == *b {
		panic("aliased")
	}
}

type N struct {
	V int
	N *N
}

func AliasingList(n *N) {
	n.N.V = 1
	n.V = 2
	if n.V == n.N.V {
		panic("alias")
	}
}

func AliasingListVal(n N) {
	n.N.V = 1
	n.V = 2
	if n.V == n.N.V {
		panic("alias")
	}
}

func main() {

}
