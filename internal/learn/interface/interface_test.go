package interface_test

import (
	"fmt"
	"testing"
)

func TestPtr(t *testing.T) {
	qux := foo{1}
	bar(qux)
	fmt.Println(qux.key)
	baz(&qux)
	fmt.Println(qux.key)
}

func TestInterface(t *testing.T) {
	v := foo{}
	p := &v
	quxify(v)
	quxify(p)
}

type foo struct {
	key int
}

func bar(f foo) {
	f.key += 1
	f.value()
	f.ptr()
}

func baz(f *foo) {
	f.key += 1
	fmt.Println(f.key)
	f.value()
	fmt.Println(f.key)
	f.ptr()
	fmt.Println(f.key)
}

func (f foo) value() {
	f.key += 1
}
func (f *foo) ptr() {

	f.key += 1
}

type qux interface {
	value()
}

func quxify(f qux) {}
