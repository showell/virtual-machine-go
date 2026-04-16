package main

var opCodes = map[string]int{"halve": 0, "zero": 1, "decr": 2, "mod2": 3}

func runProgram(n int, program []string) bool {
	halted := false
	accepted := false
	ax := n
	for _, op := range program {
		if halted {
			continue
		}
		switch op {
		case "halve":
			ax = ax / 2
		case "zero":
			if ax == 0 {
				halted = true
				accepted = true
			}
		case "decr":
			if ax == 0 {
				halted = true
			} else {
				ax--
			}
		case "mod2":
			ax %= 2
		default:
			panic("unknown op: " + op)
		}
	}
	return accepted
}
