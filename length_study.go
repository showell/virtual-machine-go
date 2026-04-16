package main

import "fmt"

// Determine the minimum program length required to recognize all
// 16 languages over {0,1,2,3} using the 4-opcode VM. Enumerates
// every program up to length 6 and tracks which languages appear.

var allOps = []string{"halve", "zero", "decr", "mod2"}

func programLanguage(program []string) int {
	code := 0
	for n := 0; n < 4; n++ {
		if runProgram(n, program) {
			code |= 1 << n
		}
	}
	return code
}

func enumerateLength(length int) map[int][]string {
	languages := map[int][]string{}
	program := make([]string, length)
	var recurse func(pos int)
	recurse = func(pos int) {
		if pos == length {
			code := programLanguage(program)
			if _, seen := languages[code]; !seen {
				cp := make([]string, length)
				copy(cp, program)
				languages[code] = cp
			}
			return
		}
		for _, op := range allOps {
			program[pos] = op
			recurse(pos + 1)
		}
	}
	recurse(0)
	return languages
}

func languageBits(code int) []int {
	out := []int{}
	for i := 0; i < 4; i++ {
		if code&(1<<i) != 0 {
			out = append(out, i)
		}
	}
	return out
}

func lengthStudy() {
	fmt.Println("Minimum program length needed to recognize each language")
	fmt.Println("---------------------------------------------------------")

	firstAppearance := map[int]int{} // language code -> minimum length
	exampleAt := map[int][]string{}

	for length := 1; length <= 6; length++ {
		langs := enumerateLength(length)
		for code, prog := range langs {
			if _, ok := firstAppearance[code]; !ok {
				firstAppearance[code] = length
				exampleAt[code] = prog
			}
		}
		fmt.Printf("length %d: %d of 16 languages covered (cumulative: %d)\n",
			length, len(langs), len(firstAppearance))
	}

	fmt.Println()
	fmt.Println("First-appearance length per language:")
	for code := 0; code < 16; code++ {
		length, ok := firstAppearance[code]
		if !ok {
			fmt.Printf("  lang %2d %v: NEVER (up to length 6)\n",
				code, languageBits(code))
			continue
		}
		fmt.Printf("  lang %2d %-16v: length %d   e.g. %v\n",
			code, fmt.Sprint(languageBits(code)), length, exampleAt[code])
	}

	minLen := 0
	for _, l := range firstAppearance {
		if l > minLen {
			minLen = l
		}
	}
	fmt.Println()
	fmt.Printf("MIN PROGRAM LENGTH TO COVER ALL 16 LANGUAGES: %d\n", minLen)
}
