package main

import (
	"fmt"
	"math/big"
	"strings"
	"time"
)

const (
	MaxMonomials   = 1_000_000
	MaxStepSeconds = 600.0
)

type polyStats struct {
	monomials int
	maxCoeff  *big.Int
	maxDeg    int
}

func computeStats(p Poly) polyStats {
	maxCoeff := big.NewInt(0)
	maxDeg := 0
	for _, t := range p.terms {
		abs := new(big.Int).Abs(t.coeff)
		if abs.Cmp(maxCoeff) > 0 {
			maxCoeff = abs
		}
		for _, vp := range t.varPowers {
			if vp.Exponent > maxDeg {
				maxDeg = vp.Exponent
			}
		}
	}
	return polyStats{len(p.terms), maxCoeff, maxDeg}
}

// formatBig renders huge coefficients compactly:
// "9207852736812145054" (≤15 digits) passes through.
// Bigger → "1.234e+42 (43 digits)".
func formatBig(c *big.Int) string {
	s := c.String()
	neg := ""
	if c.Sign() < 0 {
		neg = "-"
		s = s[1:]
	}
	if len(s) <= 15 {
		return neg + s
	}
	head := s[:4]
	return fmt.Sprintf("%s%s.%se+%d (%d digits)", neg, head[:1], head[1:], len(s)-1, len(s))
}

func safeSubstitute(p Poly, name string, rep Poly) Poly {
	if _, ok := p.Variables()[name]; !ok {
		return p
	}
	return p.Substitute(name, rep)
}

func safeApply(p Poly, vals map[string]int) Poly {
	myVars := p.Variables()
	present := map[string]int{}
	for k, v := range vals {
		if _, ok := myVars[k]; ok {
			present[k] = v
		}
	}
	if len(present) == 0 {
		return p
	}
	return p.Apply(present)
}

// Compose applies the step function symbolically, six times, with
// the accumulated state polynomials as inputs. Returns
// (hb, lb, halted, accepted) as polynomials in (h0, l0).
func Compose(program []string, verbose bool) ([4]Poly, bool) {
	labels := [4]string{"hb", "lb", "halted", "accepted"}

	state := [4]Poly{
		Var("h0"),
		Var("l0"),
		Zero(),
		Zero(),
	}

	if verbose {
		fmt.Printf("%4s  %-5s  %-28s  %-25s  %6s  %7s\n",
			"step", "op", "monos[hb,lb,hlt,acc]", "max|c|", "max_deg", "time")
		fmt.Println(strings.Repeat("-", 92))
	}

	for i, opName := range program {
		op, ok := opCodes[opName]
		if !ok {
			panic("unknown op: " + opName)
		}
		opHb := op / 2
		opLb := op % 2

		start := time.Now()

		nextHb, nextLb, nextHalted, nextAccepted := ConstructPolynomials(
			state[0], state[1], state[2], state[3],
			Constant(opHb), Constant(opLb),
		)
		// Reduce h0, l0 powers back to first power after each
		// step. Both are {0,1}-valued, so x^k = x preserves
		// every value the polynomial takes on the boolean domain.
		// Without this, degrees and coefficients balloon
		// super-exponentially.
		boolVars := map[string]struct{}{"h0": {}, "l0": {}}
		newState := [4]Poly{
			nextHb.ReduceBooleans(boolVars),
			nextLb.ReduceBooleans(boolVars),
			nextHalted.ReduceBooleans(boolVars),
			nextAccepted.ReduceBooleans(boolVars),
		}

		for k, p := range newState {
			s := computeStats(p)
			if s.monomials > MaxMonomials {
				fmt.Printf("ABORT at step %d (%s) on %s: %d monomials > %d\n",
					i+1, opName, labels[k], s.monomials, MaxMonomials)
				return [4]Poly{}, false
			}
		}
		if time.Since(start).Seconds() > MaxStepSeconds {
			fmt.Printf("ABORT at step %d (%s): exceeded %.1fs\n",
				i+1, opName, MaxStepSeconds)
			return [4]Poly{}, false
		}

		state = newState
		elapsed := time.Since(start)

		if verbose {
			stats := [4]polyStats{}
			for k := range labels {
				stats[k] = computeStats(state[k])
			}
			monos := fmt.Sprintf("[%d,%d,%d,%d]",
				stats[0].monomials, stats[1].monomials,
				stats[2].monomials, stats[3].monomials)
			maxC := big.NewInt(0)
			maxDeg := 0
			for _, s := range stats {
				if s.maxCoeff.Cmp(maxC) > 0 {
					maxC = s.maxCoeff
				}
				if s.maxDeg > maxDeg {
					maxDeg = s.maxDeg
				}
			}
			fmt.Printf("%4d  %-5s  %-28s  %-25s  %6d  %7.3fs\n",
				i+1, opName, monos, formatBig(maxC), maxDeg, elapsed.Seconds())
		}
	}

	return state, true
}

func Verify(program []string, accepted Poly) {
	polyStr := accepted.String()
	if len(polyStr) > 200 {
		polyStr = polyStr[:200] + "... (truncated)"
	}
	fmt.Printf("  accepted(h0, l0) = %s\n", polyStr)
	for n := 0; n < 4; n++ {
		hbVal := n / 2
		lbVal := n % 2
		vars := accepted.Variables()
		vals := map[string]int{}
		if _, ok := vars["h0"]; ok {
			vals["h0"] = hbVal
		}
		if _, ok := vars["l0"]; ok {
			vals["l0"] = lbVal
		}
		var got *big.Int
		if len(vars) == 0 {
			if len(accepted.terms) > 0 {
				got = new(big.Int).Set(accepted.terms[0].coeff)
			} else {
				got = big.NewInt(0)
			}
		} else {
			got = accepted.Eval(vals)
		}
		expected := 0
		if runProgram(n, program) {
			expected = 1
		}
		flag := "OK"
		if got.Int64() != int64(expected) || got.IsInt64() == false {
			flag = "MISMATCH"
		}
		fmt.Printf("  input %d: composed=%s, interpreter=%d  %s\n",
			n, got.String(), expected, flag)
		if flag == "MISMATCH" {
			panic(fmt.Sprintf("mismatch at input %d", n))
		}
	}
}
