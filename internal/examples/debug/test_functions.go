package main

type Someone struct {
	ID  int
	Age int
}

func debug() int {
	s1 := Someone{Age: 25, ID: 1001}
	s2 := s1
	s3 := &s1
	return s1.Age + s2.Age + s3.Age
}

func main() {

}
