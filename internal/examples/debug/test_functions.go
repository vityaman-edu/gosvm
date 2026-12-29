package main

type LightPerson struct {
	ID  int
	Age int
}

func debug() LightPerson {
	var p LightPerson
	p.Age = 25
	p.ID = 1001
	return p
}

func peekRefStruct() int {
	p := LightPerson{}
	p.Age = 1
	p.ID = 2

	c := p
	p.Age = 3
	p.ID = 4

	d := LightPerson{Age: 5, ID: 6}

	return c.Age + p.Age + d.Age
}

func peekRefPrimitive() int {
	x := 1
	y := &x
	return *y
}

func main() {

}
