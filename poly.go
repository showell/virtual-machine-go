package main

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// Coefficients are *big.Int so we never overflow, no matter how
// deep the composition goes. Structure mirrors the Python poly.py;
// only the coefficient arithmetic changes.

var bigZero = big.NewInt(0)
var bigOne = big.NewInt(1)

func bi(n int) *big.Int { return big.NewInt(int64(n)) }

func bigAbs(a *big.Int) *big.Int { return new(big.Int).Abs(a) }

type varPower struct {
	Name     string
	Exponent int
}

func newVarPower(name string, exponent int) varPower {
	if exponent <= 0 {
		panic(fmt.Sprintf("varPower exponent %d not positive", exponent))
	}
	return varPower{Name: name, Exponent: exponent}
}

func (vp varPower) sig() string {
	if vp.Exponent == 1 {
		return vp.Name
	}
	return fmt.Sprintf("(%s**%d)", vp.Name, vp.Exponent)
}

// power evaluates vp at integer x. For our composition we only
// eval at 0 or 1, so int64 is safe.
func (vp varPower) power(x int) int64 {
	r := int64(1)
	for i := 0; i < vp.Exponent; i++ {
		r *= int64(x)
	}
	return r
}

type term struct {
	coeff     *big.Int
	varPowers []varPower
	sig       string
	varMap    map[string]int
}

func newTerm(coeff *big.Int, vps []varPower) term {
	vpsCopy := make([]varPower, len(vps))
	copy(vpsCopy, vps)
	sort.Slice(vpsCopy, func(i, j int) bool { return vpsCopy[i].Name < vpsCopy[j].Name })
	for i := 1; i < len(vpsCopy); i++ {
		if vpsCopy[i].Name == vpsCopy[i-1].Name {
			panic("duplicate variable in term: " + vpsCopy[i].Name)
		}
	}
	sigs := make([]string, len(vpsCopy))
	m := make(map[string]int, len(vpsCopy))
	for i, vp := range vpsCopy {
		sigs[i] = vp.sig()
		m[vp.Name] = vp.Exponent
	}
	return term{
		coeff:     coeff,
		varPowers: vpsCopy,
		sig:       strings.Join(sigs, "*"),
		varMap:    m,
	}
}

func (t term) isConstant() bool { return len(t.varPowers) == 0 }
func (t term) isOne() bool      { return t.coeff.Cmp(bigOne) == 0 && len(t.varPowers) == 0 }
func (t term) isZero() bool     { return t.coeff.Sign() == 0 }

func (t term) negate() term {
	return newTerm(new(big.Int).Neg(t.coeff), t.varPowers)
}

func (t term) factorizeOnVar(name string) (term, int) {
	exp, ok := t.varMap[name]
	if !ok {
		return t, 0
	}
	newVps := make([]varPower, 0, len(t.varPowers)-1)
	for _, vp := range t.varPowers {
		if vp.Name != name {
			newVps = append(newVps, vp)
		}
	}
	return newTerm(t.coeff, newVps), exp
}

func (t term) apply(vals map[string]int) term {
	newCoeff := new(big.Int).Set(t.coeff)
	newVps := make([]varPower, 0, len(t.varPowers))
	touched := false
	for _, vp := range t.varPowers {
		if v, ok := vals[vp.Name]; ok {
			newCoeff.Mul(newCoeff, big.NewInt(vp.power(v)))
			touched = true
		} else {
			newVps = append(newVps, vp)
		}
	}
	if !touched {
		return t
	}
	return newTerm(newCoeff, newVps)
}

func (t term) eval(vals map[string]int) *big.Int {
	product := int64(1)
	for _, vp := range t.varPowers {
		v, ok := vals[vp.Name]
		if !ok {
			panic("missing assignment for " + vp.Name)
		}
		product *= vp.power(v)
	}
	return new(big.Int).Mul(t.coeff, big.NewInt(product))
}

func mulTerms(a, b term) term {
	if a.coeff.Sign() == 0 || b.coeff.Sign() == 0 {
		return newTerm(big.NewInt(0), nil)
	}
	if a.isOne() {
		return b
	}
	if b.isOne() {
		return a
	}
	coeff := new(big.Int).Mul(a.coeff, b.coeff)
	exps := make(map[string]int, len(a.varPowers)+len(b.varPowers))
	for _, vp := range a.varPowers {
		exps[vp.Name] = vp.Exponent
	}
	for _, vp := range b.varPowers {
		exps[vp.Name] += vp.Exponent
	}
	vps := make([]varPower, 0, len(exps))
	for name, exp := range exps {
		vps = append(vps, newVarPower(name, exp))
	}
	return newTerm(coeff, vps)
}

func (t term) sortKey(varNames []string) []int {
	key := make([]int, len(varNames))
	for i, n := range varNames {
		key[i] = t.varMap[n]
	}
	return key
}

func termString(t term) string {
	coeffStr := ""
	if t.coeff.Sign() >= 0 {
		coeffStr = t.coeff.String()
	} else {
		coeffStr = "(" + t.coeff.String() + ")"
	}
	if t.isConstant() {
		return coeffStr
	}
	if t.coeff.Cmp(bigOne) == 0 {
		return t.sig
	}
	return coeffStr + "*" + t.sig
}

type Poly struct {
	terms []term
}

func newPoly(terms []term) Poly {
	p := Poly{terms: terms}
	p.simplify()
	p.putTermsInOrder()
	return p
}

func (p Poly) IsZero() bool { return len(p.terms) == 0 }
func (p Poly) IsOne() bool  { return len(p.terms) == 1 && p.terms[0].isOne() }

func (p *Poly) simplify() {
	ts := p.terms
	if len(ts) == 0 {
		return
	}
	if len(ts) == 1 {
		if ts[0].coeff.Sign() == 0 {
			p.terms = nil
		}
		return
	}
	buckets := make(map[string][]term)
	for _, t := range ts {
		buckets[t.sig] = append(buckets[t.sig], t)
	}
	newTerms := make([]term, 0, len(buckets))
	for _, group := range buckets {
		sum := new(big.Int).Set(group[0].coeff)
		for _, t := range group[1:] {
			sum.Add(sum, t.coeff)
		}
		if sum.Sign() != 0 {
			newTerms = append(newTerms, newTerm(sum, group[0].varPowers))
		}
	}
	p.terms = newTerms
}

func (p *Poly) putTermsInOrder() {
	if len(p.terms) <= 1 {
		return
	}
	varSet := map[string]struct{}{}
	for _, t := range p.terms {
		for _, vp := range t.varPowers {
			varSet[vp.Name] = struct{}{}
		}
	}
	sortedVars := make([]string, 0, len(varSet))
	for n := range varSet {
		sortedVars = append(sortedVars, n)
	}
	sort.Strings(sortedVars)
	sort.Slice(p.terms, func(i, j int) bool {
		a := p.terms[i].sortKey(sortedVars)
		b := p.terms[j].sortKey(sortedVars)
		for k := range a {
			if a[k] != b[k] {
				return a[k] > b[k]
			}
		}
		return false
	})
}

// ReduceBooleans rewrites x^k → x for every varPower whose name
// is in `boolVars`, on the domain-knowledge claim that those
// variables live in {0, 1}. On {0, 1} we have x^k = x for all
// k ≥ 1, so the reduction preserves every value the polynomial
// takes on the {0, 1} domain — but shrinks the representation,
// because many formerly-distinct terms become equivalent and
// collapse in simplify().
//
// Zero effect on polynomials that only use bool vars to the
// first power already. Load-bearing for the step-composition
// pipeline where boolean powers otherwise accumulate across
// compose steps.
func (p Poly) ReduceBooleans(boolVars map[string]struct{}) Poly {
	if len(p.terms) == 0 || len(boolVars) == 0 {
		return p
	}
	newTerms := make([]term, 0, len(p.terms))
	for _, t := range p.terms {
		newVPs := make([]varPower, len(t.varPowers))
		changed := false
		for i, vp := range t.varPowers {
			if _, ok := boolVars[vp.Name]; ok && vp.Exponent > 1 {
				newVPs[i] = varPower{Name: vp.Name, Exponent: 1}
				changed = true
			} else {
				newVPs[i] = vp
			}
		}
		if changed {
			newTerms = append(newTerms, newTerm(new(big.Int).Set(t.coeff), newVPs))
		} else {
			newTerms = append(newTerms, t)
		}
	}
	return newPoly(newTerms)
}

func (p Poly) Variables() map[string]struct{} {
	s := map[string]struct{}{}
	for _, t := range p.terms {
		for _, vp := range t.varPowers {
			s[vp.Name] = struct{}{}
		}
	}
	return s
}

func (p Poly) String() string {
	if len(p.terms) == 0 {
		return "0"
	}
	parts := make([]string, len(p.terms))
	for i, t := range p.terms {
		parts[i] = termString(t)
	}
	return strings.Join(parts, "+")
}

func (p Poly) Eval(vals map[string]int) *big.Int {
	for name := range p.Variables() {
		if _, ok := vals[name]; !ok {
			panic("no assignment for " + name)
		}
	}
	sum := big.NewInt(0)
	for _, t := range p.terms {
		sum.Add(sum, t.eval(vals))
	}
	return sum
}

func (p Poly) Apply(vals map[string]int) Poly {
	myVars := p.Variables()
	for name := range vals {
		if _, ok := myVars[name]; !ok {
			panic(name + " is not a variable in the polynomial")
		}
	}
	newTerms := make([]term, len(p.terms))
	for i, t := range p.terms {
		newTerms[i] = t.apply(vals)
	}
	return newPoly(newTerms)
}

func (p Poly) Neg() Poly {
	newTerms := make([]term, len(p.terms))
	for i, t := range p.terms {
		newTerms[i] = t.negate()
	}
	return newPoly(newTerms)
}

func (p Poly) Add(other Poly) Poly {
	if p.IsZero() {
		return other
	}
	if other.IsZero() {
		return p
	}
	merged := make([]term, 0, len(p.terms)+len(other.terms))
	merged = append(merged, p.terms...)
	merged = append(merged, other.terms...)
	return newPoly(merged)
}

func (p Poly) Sub(other Poly) Poly {
	if other.IsZero() {
		return p
	}
	return p.Add(other.Neg())
}

func (p Poly) Mul(other Poly) Poly {
	if p.IsZero() {
		return p
	}
	if other.IsZero() {
		return other
	}
	if p.IsOne() {
		return other
	}
	if other.IsOne() {
		return p
	}
	out := make([]term, 0, len(p.terms)*len(other.terms))
	for _, a := range p.terms {
		for _, b := range other.terms {
			out = append(out, mulTerms(a, b))
		}
	}
	return newPoly(out)
}

func (p Poly) Pow(exp int) Poly {
	if exp < 0 {
		panic("negative exponent")
	}
	if exp == 0 {
		return One()
	}
	if exp == 1 {
		return p
	}
	return p.Mul(p.Pow(exp - 1))
}

func (p Poly) Substitute(name string, rep Poly) Poly {
	if _, ok := p.Variables()[name]; !ok {
		panic("unknown variable " + name)
	}
	maxExp := 0
	for _, t := range p.terms {
		if e, ok := t.varMap[name]; ok && e > maxExp {
			maxExp = e
		}
	}
	powers := make([]Poly, maxExp+1)
	if maxExp >= 0 {
		powers[0] = One()
	}
	for i := 1; i <= maxExp; i++ {
		powers[i] = powers[i-1].Mul(rep)
	}
	newPolys := make([]Poly, 0, len(p.terms))
	for _, t := range p.terms {
		smaller, exp := t.factorizeOnVar(name)
		smallPoly := newPoly([]term{smaller})
		if exp == 0 {
			newPolys = append(newPolys, smallPoly)
		} else {
			newPolys = append(newPolys, smallPoly.Mul(powers[exp]))
		}
	}
	return Sum(newPolys)
}

func Sum(polys []Poly) Poly {
	if len(polys) == 0 {
		return Zero()
	}
	if len(polys) == 1 {
		return polys[0]
	}
	n := 0
	for _, p := range polys {
		n += len(p.terms)
	}
	merged := make([]term, 0, n)
	for _, p := range polys {
		merged = append(merged, p.terms...)
	}
	return newPoly(merged)
}

func Constant(c int) Poly {
	if c == 0 {
		return Zero()
	}
	return newPoly([]term{newTerm(bi(c), nil)})
}

func Var(name string) Poly {
	return newPoly([]term{newTerm(bigOne, []varPower{newVarPower(name, 1)})})
}

func Zero() Poly { return Poly{} }
func One() Poly  { return Constant(1) }
