package main

import "fmt"

func main() {
	program := []string{"decr", "halve", "zero", "mod2", "halve", "zero"}

	fmt.Println("=== Mode A: step-by-step evaluation of master polynomial ===")
	VerifyStepByStep(program)

	fmt.Println("\n=== Mode B: symbolic composition (reduced) ===")
	polys, ok := Compose(program, true)
	if ok {
		Verify(program, polys[3])
	}
}
