package main

import "fmt"

func probe() {
	hb, lb, halted, accepted := StepPolynomials()
	for name, p := range map[string]Poly{
		"hb_next": hb, "lb_next": lb, "halted_next": halted, "accepted_next": accepted,
	} {
		s := computeStats(p)
		fmt.Printf("  raw %s: %d monos, max|c|=%d, max_deg=%d, vars=%v\n",
			name, s.monomials, s.maxCoeff, s.maxDeg, sortedVarNames(p))
	}
}

func sortedVarNames(p Poly) []string {
	set := p.Variables()
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	return names
}
