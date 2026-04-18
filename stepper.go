package main

// Faithful port of stepper.py. Boolean operators lifted into
// polynomial arithmetic: NOT(x) = 1 - x, AND = x*y, OR = x + y - x*y.
// Inputs stay in {0,1} and outputs do too.

func boolNot(x Poly) Poly { return Constant(1).Sub(x) }
func boolAnd(x, y Poly) Poly { return x.Mul(y) }
func boolOr(x, y Poly) Poly  { return x.Add(y).Sub(x.Mul(y)) }

func boolOr4(w, x, y, z Poly) Poly {
	return boolOr(boolOr(w, x), boolOr(y, z))
}

// StepPolynomials returns (hbNext, lbNext, haltedNext, acceptedNext)
// as polynomials in (hb, lb, halted, accepted, op_hb, op_lb).
// This is the "master step polynomial" — the Cook-Levin artifact
// for numeric evaluation. For symbolic composition it's unwieldy;
// use ConstructPolynomials directly with polynomial inputs instead.
func StepPolynomials() (Poly, Poly, Poly, Poly) {
	return ConstructPolynomials(
		Var("hb"), Var("lb"),
		Var("halted"), Var("accepted"),
		Var("op_hb"), Var("op_lb"),
	)
}

// ConstructPolynomials applies the step function symbolically on
// polynomial inputs. When called with bare variables, it produces
// the master step polynomial. When called with state polynomials
// in (h0, l0), it produces the next state polynomials directly —
// no variable substitution pass required.
//
// Opcode encoding (must agree with vm.go):
//
//	op = 0 (halve): AX ← AX/2
//	op = 1 (zero):  AX=0 → halt+accept; else no-op
//	op = 2 (decr):  AX=0 → halt (reject); else AX--
//	op = 3 (mod2):  AX ← AX mod 2
//
// Halt semantics: once `halted` is 1, AX freezes — modeled via a
// separate freeze branch that fires purely on `halted`, independent
// of the opcode. Non-halted opcode branches (runsHalve/runsCheck/
// runsDecr/runsMod2) gate on (not halted) so they don't double-fire.
func ConstructPolynomials(hb, lb, halted, accepted, opHb, opLb Poly) (Poly, Poly, Poly, Poly) {
	is3 := boolAnd(hb, lb)
	is2 := boolAnd(hb, boolNot(lb))
	is1 := boolAnd(boolNot(hb), lb)
	is0 := boolAnd(boolNot(hb), boolNot(lb))

	isHalve := boolAnd(boolNot(opHb), boolNot(opLb))
	isCheck := boolAnd(boolNot(opHb), opLb)
	isDecr := boolAnd(opHb, boolNot(opLb))
	isMod2 := boolAnd(opHb, opLb)

	runsHalve := boolAnd(isHalve, boolNot(halted))
	runsCheck := boolAnd(isCheck, boolNot(halted))
	runsDecr := boolAnd(isDecr, boolNot(halted))
	runsMod2 := boolAnd(isMod2, boolNot(halted))

	zero := Zero()

	// Halt freeze: if already halted, AX stays at its current value
	// regardless of opcode.
	freeze1 := boolAnd(is1, halted)
	freeze2 := boolAnd(is2, halted)
	freeze3 := boolAnd(is3, halted)

	// halve: 0→0, 1→0, 2→1, 3→1
	halve2to1 := boolAnd(is2, runsHalve)
	halve3to1 := boolAnd(is3, runsHalve)
	halveAccepts := zero
	halveHalts := zero

	// zero (check): AX=0 halts-and-accepts; else stays.
	check1 := boolAnd(is1, runsCheck)
	check2 := boolAnd(is2, runsCheck)
	check3 := boolAnd(is3, runsCheck)
	checkAccepts := boolAnd(is0, runsCheck)
	checkHalts := checkAccepts // accept implies halt (vm.go zero-op)

	// decr: AX=0 halts; else AX--
	decr1 := boolAnd(is2, runsDecr)
	decr2 := boolAnd(is3, runsDecr)
	decr3 := zero
	decrAccepts := zero
	decrHalts := boolAnd(is0, runsDecr)

	// mod2: AX ← AX mod 2 ⇒ 0→0, 1→1, 2→0, 3→1
	mod1 := boolAnd(boolOr(is3, is1), runsMod2)
	mod2 := zero
	mod3 := zero
	modAccepts := zero
	modHalts := zero

	newlyAccepted := boolOr4(halveAccepts, checkAccepts, decrAccepts, modAccepts)
	acceptedNext := boolOr(accepted, newlyAccepted)

	newlyHalted := boolOr4(halveHalts, checkHalts, decrHalts, modHalts)
	haltedNext := boolOr(halted, newlyHalted)

	// becomes1: everything that puts AX=1 on the next step.
	becomes1 := boolOr4(
		boolOr(freeze1, halve2to1),
		boolOr(halve3to1, check1),
		decr1, mod1,
	)
	becomes2 := boolOr4(freeze2, check2, decr2, mod2)
	becomes3 := boolOr4(freeze3, check3, decr3, mod3)

	hbNext := boolOr(becomes3, becomes2)
	lbNext := boolOr(becomes3, becomes1)

	return hbNext, lbNext, haltedNext, acceptedNext
}
