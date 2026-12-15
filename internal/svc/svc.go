package svc

func Greet(name string) string {
	if name == "" {
		return "hello"
	}
	return "hello, " + name
}

func Add(a, b int) int {
	return a + b
}

func Mul(a, b int) int {
	return a * b
}

func Sub(a, b int) int {
	return a - b
}

func Div(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

// Mod is intentionally untested (drives the "uncovered" line).
func Mod(a, b int) int {
	return a % b
}
