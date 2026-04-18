package main

// Mode A of the two-mode execution study: run a program through
// the master step polynomial by evaluating it numerically at each
// step. State starts as integer bits; the master polynomial is
// called once per step with the current (state, opcode) bits; the
// result bits feed the next step. No symbolic composition, no
// accumulated degree, no coefficient blow-up — just one polynomial
// evaluation per step.
//
// This is the "absurdity-free" companion to Compose: it
// demonstrates that the master step polynomial is a faithful
// mechanical translation of the VM's step function without
// requiring the bloated all-in-one polynomial.
//
// Compare with vm.go's runProgram (imperative switch statement).
// Both must agree for every (program, n) pair — the bridge
// RunStepByStep ↔ runProgram is the Mode-A half of the
// enumerate-and-bridge.

import "fmt"

// RunStepByStep executes `program` on initial AX=n by evaluating
// the master step polynomial once per opcode. Returns true iff the
// program accepted.
func RunStepByStep(program []string, n int) bool {
	hbP, lbP, haltedP, acceptedP := StepPolynomials()

	state := map[string]int{
		"hb":       (n >> 1) & 1,
		"lb":       n & 1,
		"halted":   0,
		"accepted": 0,
	}

	for _, opName := range program {
		op, ok := opCodes[opName]
		if !ok {
			panic("unknown op: " + opName)
		}
		state["op_hb"] = op / 2
		state["op_lb"] = op % 2

		// Each master polynomial is {0,1}-valued at {0,1}
		// inputs, so Eval returns a big.Int that fits easily
		// in int64.
		newHb := hbP.Eval(state).Int64()
		newLb := lbP.Eval(state).Int64()
		newHalted := haltedP.Eval(state).Int64()
		newAccepted := acceptedP.Eval(state).Int64()

		state["hb"] = int(newHb)
		state["lb"] = int(newLb)
		state["halted"] = int(newHalted)
		state["accepted"] = int(newAccepted)
	}

	return state["accepted"] == 1
}

// VerifyStepByStep cross-checks RunStepByStep against runProgram
// for every input in {0, 1, 2, 3}. Prints a table and panics on
// mismatch. Used as the Mode-A half of Verify.
func VerifyStepByStep(program []string) {
	for n := 0; n < 4; n++ {
		got := RunStepByStep(program, n)
		want := runProgram(n, program)
		flag := "OK"
		if got != want {
			flag = "MISMATCH"
		}
		fmt.Printf("  input %d: step-by-step=%v, interpreter=%v  %s\n", n, got, want, flag)
		if got != want {
			panic(fmt.Sprintf("step-by-step mismatch at input %d", n))
		}
	}
}
