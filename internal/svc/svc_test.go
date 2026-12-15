package svc

import "testing"

func TestGreet(t *testing.T) {
	if Greet("") != "hello" {
		t.Fatal("empty name wrong")
	}
	if Greet("bob") != "hello, bob" {
		t.Fatal("named greeting wrong")
	}
}

func TestMath(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Fatal("add wrong")
	}
	if Mul(2, 3) != 6 {
		t.Fatal("mul wrong")
	}
	if Sub(5, 2) != 3 {
		t.Fatal("sub wrong")
	}
	if Div(5, 0) != 0 {
		t.Fatal("div-by-zero wrong")
	}
	if Div(6, 2) != 3 {
		t.Fatal("div wrong")
	}
}
