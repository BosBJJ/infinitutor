package problems

// Generators for the precalc trig topics: the laws of sines and cosines,
// graphs of sine and cosine, inverse trig functions, and trig equations.

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

// ---------- shared helpers ----------

// exactTrig returns the exact value of fn ("sin", "cos" or "tan") at a
// special angle in degrees, as typed text ("-sqrt(3)/2") and HTML, with its
// decimal value. ok is false where tan is undefined (90° and 270°).
func exactTrig(fn string, deg int) (text, html string, value float64, ok bool) {
	d := ((deg % 360) + 360) % 360
	ref := d % 180
	if ref > 90 {
		ref = 180 - ref
	}
	rad := float64(deg) * math.Pi / 180
	var entry [2]string
	switch fn {
	case "sin":
		value, entry = math.Sin(rad), sinTable[ref]
	case "cos":
		value, entry = math.Cos(rad), sinTable[90-ref]
	default:
		if d == 90 || d == 270 {
			return "", "", 0, false
		}
		value, entry = math.Tan(rad), tanTable[ref]
	}
	if math.Abs(value) < 1e-12 {
		value = 0
	}
	text, html = entry[0], entry[1]
	if value < 0 {
		text, html = "-"+text, "−"+html
	}
	return text, html, value, true
}

// plainTrigText turns a typed exact value such as "-sqrt(3)/2" into the
// label text used inside figures: "−√3/2".
var plainTrigText = strings.NewReplacer("sqrt(3)", "√3", "sqrt(2)", "√2", "-", "−").Replace

// radiansAnswerText writes an angle given in degrees as typed radians:
// −60 → "-pi/3", 150 → "5pi/6", 0 → "0".
func radiansAnswerText(deg int) string {
	if deg == 0 {
		return "0"
	}
	f := mathfmt.NewFrac(deg, 180)
	sign, n := "", f.N
	if n < 0 {
		sign, n = "-", -n
	}
	top := "pi"
	if n != 1 {
		top = strconv.Itoa(n) + "pi"
	}
	if f.D == 1 {
		return sign + top
	}
	return sign + top + "/" + strconv.Itoa(f.D)
}

// angleHTML writes an angle given in degrees, in radians (as a multiple of π)
// or in degrees.
func angleHTML(deg int, inRadians bool) string {
	if !inRadians {
		return mathfmt.DegreesHTML(deg)
	}
	if deg == 0 {
		return "0"
	}
	return radiansHTML(mathfmt.NewFrac(deg, 180))
}

// angleLabel writes an angle given in degrees as figure text: "5π/6" or "150°".
func angleLabel(deg int, inRadians bool) string {
	if !inRadians {
		return strings.Replace(strconv.Itoa(deg), "-", "−", 1) + "°"
	}
	if deg < 0 {
		return "−" + figures.RadiansLabel(-deg)
	}
	return figures.RadiansLabel(deg)
}

// referenceAngleOf returns the acute angle between an angle's ending side and
// the x-axis, for an angle in degrees.
func referenceAngleOf(deg int) int {
	d := ((deg % 360) + 360) % 360
	ref := d % 180
	if ref > 90 {
		ref = 180 - ref
	}
	return ref
}

// signedDecimal writes a decimal with a true minus sign: −0.515.
func signedDecimal(x float64, decimals int) string {
	return strings.Replace(mathfmt.FormatFloat(x, decimals), "-", "−", 1)
}

// parenNegative puts a negative number in parentheses so a product reads clearly.
func parenNegative(s string) string {
	if strings.HasPrefix(s, "−") {
		return "(" + s + ")"
	}
	return s
}

// round1 rounds to the nearest tenth.
func round1(x float64) float64 { return math.Round(x*10) / 10 }

// tenth writes a number rounded to the nearest tenth.
func tenth(x float64) string { return mathfmt.FormatFloat(round1(x), 1) }

// degreesTenthHTML writes an angle rounded to the nearest tenth of a degree.
func degreesTenthHTML(x float64) string { return tenth(x) + "°" }

// ================= Law of sines =================

// GenLawSines makes law-of-sines problems: find a side from two angles and a
// side, find an angle when the known angle's side is the longer one, or
// decide how many triangles fit two sides and an angle not between them.
func GenLawSines(r *rand.Rand) Problem {
	switch r.IntN(3) {
	case 0:
		return lawSinesFindSide(r)
	case 1:
		return lawSinesFindAngle(r)
	default:
		return lawSinesAmbiguous(r)
	}
}

// lawSinesWhenText explains when the law of sines applies.
func lawSinesWhenText() string {
	return "The triangle has no right angle, so SOH-CAH-TOA doesn't apply. We know an angle <b>and the side across from it</b>, a matched pair, so the " + glossary.Term("law_of_sines") + " works: " +
		mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.VarHTML("a"), "sin "+mathfmt.VarHTML("A"))+" = "+mathfmt.StackedFractionHTML(mathfmt.VarHTML("b"), "sin "+mathfmt.VarHTML("B"))+" = "+mathfmt.StackedFractionHTML(mathfmt.VarHTML("c"), "sin "+mathfmt.VarHTML("C"))) + "."
}

func lawSinesFindSide(r *rand.Rand) Problem {
	A := randInt(r, 30, 80)
	B := randInt(r, 30, 140-A)
	C := 180 - A - B
	a := randInt(r, 6, 20)
	rad := func(d int) float64 { return float64(d) * math.Pi / 180 }
	askC := r.IntN(2) == 0
	var p Problem
	p.Hint = "Round to the nearest tenth."
	as, Ad, Bd := strconv.Itoa(a), mathfmt.DegreesHTML(A), mathfmt.DegreesHTML(B)
	v := mathfmt.VarHTML
	if !askC {
		b := float64(a) * math.Sin(rad(B)) / math.Sin(rad(A))
		p.Prompt = fmt.Sprintf("In triangle ABC, %s, %s, and %s. Find %s. Round to the nearest tenth.",
			mathfmt.MathHTML(v("A")+" = "+Ad), mathfmt.MathHTML(v("B")+" = "+Bd), mathfmt.MathHTML(v("a")+" = "+as), mathfmt.MathHTML(v("b"))) +
			figures.Figure(figures.ObliqueTriangle{AngleA: float64(A), AngleB: float64(B), LabelA: strconv.Itoa(A) + "°", LabelB: strconv.Itoa(B) + "°", SideA: as, SideB: "b", Highlight: "b", NotToScale: true}.SVG(), "")
		p.Steps = []string{
			lawSinesWhenText() + " Here the pair is angle " + mathfmt.MathHTML(v("A")+" = "+Ad) + " and side " + mathfmt.MathHTML(v("a")+" = "+as) + ".",
			"Use the part with " + mathfmt.MathHTML(v("b")) + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(v("b"), "sin "+Bd)+" = "+mathfmt.StackedFractionHTML(as, "sin "+Ad)) + ".",
			"Multiply both sides by " + mathfmt.MathHTML("sin "+Bd) + " to get " + mathfmt.MathHTML(v("b")) + " alone: " + mathfmt.MathHTML(v("b")+" = "+mathfmt.StackedFractionHTML(as+" · sin "+Bd, "sin "+Ad)) + ".",
			"Calculator in degree mode: " + mathfmt.MathHTML("sin "+Bd+" ≈ "+mathfmt.FormatFloat(math.Sin(rad(B)), 4)) + " and " + mathfmt.MathHTML("sin "+Ad+" ≈ "+mathfmt.FormatFloat(math.Sin(rad(A)), 4)) + ", so " +
				mathfmt.MathHTML(v("b")+" ≈ "+mathfmt.StackedFractionHTML(as+" × "+mathfmt.FormatFloat(math.Sin(rad(B)), 4), mathfmt.FormatFloat(math.Sin(rad(A)), 4))+" ≈ "+mathfmt.FormatFloat(b, 3)) + ". Rounded: " + mathfmt.MathHTML(tenth(b)) + ".",
			"Sense check: the bigger angle is always across from the bigger side. " + lawSinesSizeCheck(B, A, "b", "a", b, float64(a)),
		}
		return decimalAnswer(p, b, 1, 0.051)
	}
	c := float64(a) * math.Sin(rad(C)) / math.Sin(rad(A))
	Cd := mathfmt.DegreesHTML(C)
	p.Prompt = fmt.Sprintf("In triangle ABC, %s, %s, and %s. Find %s. Round to the nearest tenth.",
		mathfmt.MathHTML(v("A")+" = "+Ad), mathfmt.MathHTML(v("B")+" = "+Bd), mathfmt.MathHTML(v("a")+" = "+as), mathfmt.MathHTML(v("c"))) +
		figures.Figure(figures.ObliqueTriangle{AngleA: float64(A), AngleB: float64(B), LabelA: strconv.Itoa(A) + "°", LabelB: strconv.Itoa(B) + "°", SideA: as, SideC: "c", Highlight: "c", NotToScale: true}.SVG(), "")
	p.Steps = []string{
		"Side " + mathfmt.MathHTML(v("c")) + " is across from angle " + mathfmt.MathHTML(v("C")) + ", which we don't know yet. The three angles of any triangle add to 180°: " + mathfmt.MathHTML(v("C")+" = 180° − "+Ad+" − "+Bd+" = "+Cd) + ".",
		lawSinesWhenText() + " Here the known pair is angle " + mathfmt.MathHTML(v("A")+" = "+Ad) + " and side " + mathfmt.MathHTML(v("a")+" = "+as) + ".",
		"Use the part with " + mathfmt.MathHTML(v("c")) + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(v("c"), "sin "+Cd)+" = "+mathfmt.StackedFractionHTML(as, "sin "+Ad)) + ", so " + mathfmt.MathHTML(v("c")+" = "+mathfmt.StackedFractionHTML(as+" · sin "+Cd, "sin "+Ad)) + ".",
		"Calculator in degree mode: " + mathfmt.MathHTML(v("c")+" ≈ "+mathfmt.StackedFractionHTML(as+" × "+mathfmt.FormatFloat(math.Sin(rad(C)), 4), mathfmt.FormatFloat(math.Sin(rad(A)), 4))+" ≈ "+mathfmt.FormatFloat(c, 3)) + ". Rounded: " + mathfmt.MathHTML(tenth(c)) + ".",
		"Sense check: the bigger angle is always across from the bigger side. " + lawSinesSizeCheck(C, A, "c", "a", c, float64(a)),
	}
	return decimalAnswer(p, c, 1, 0.051)
}

// lawSinesSizeCheck compares two angles and the sides across from them.
func lawSinesSizeCheck(angle1, angle2 int, side1, side2 string, len1, len2 float64) string {
	v := mathfmt.VarHTML
	switch {
	case angle1 > angle2:
		return fmt.Sprintf("%s° is bigger than %d°, and %s is longer than %s ✓", strconv.Itoa(angle1), angle2, mathfmt.MathHTML(v(side1)+" ≈ "+tenth(len1)), mathfmt.MathHTML(v(side2)+" = "+mathfmt.FormatFloat(len2, 0)))
	case angle1 < angle2:
		return fmt.Sprintf("%s° is smaller than %d°, and %s is shorter than %s ✓", strconv.Itoa(angle1), angle2, mathfmt.MathHTML(v(side1)+" ≈ "+tenth(len1)), mathfmt.MathHTML(v(side2)+" = "+mathfmt.FormatFloat(len2, 0)))
	}
	return "The two angles are equal, so the two sides are equal too ✓"
}

func lawSinesFindAngle(r *rand.Rand) Problem {
	A := randInt(r, 35, 110)
	b := randInt(r, 5, 14)
	a := b + randInt(r, 2, 8)
	rad := float64(A) * math.Pi / 180
	sinB := float64(b) * math.Sin(rad) / float64(a)
	B := math.Asin(sinB) * 180 / math.Pi
	v := mathfmt.VarHTML
	as, bs, Ad := strconv.Itoa(a), strconv.Itoa(b), mathfmt.DegreesHTML(A)
	var p Problem
	p.Hint = "Round to the nearest tenth of a degree. Type just the number."
	p.Prompt = fmt.Sprintf("In triangle ABC, %s, %s, and %s. Find angle %s in degrees. Round to the nearest tenth.",
		mathfmt.MathHTML(v("A")+" = "+Ad), mathfmt.MathHTML(v("a")+" = "+as), mathfmt.MathHTML(v("b")+" = "+bs), mathfmt.MathHTML(v("B"))) +
		figures.Figure(figures.ObliqueTriangle{AngleA: float64(A), AngleB: B, LabelA: strconv.Itoa(A) + "°", LabelB: "?", SideA: as, SideB: bs, NotToScale: true}.SVG(), "")
	p.Steps = []string{
		lawSinesWhenText() + " Here the pair is angle " + mathfmt.MathHTML(v("A")+" = "+Ad) + " and side " + mathfmt.MathHTML(v("a")+" = "+as) + ".",
		"Angles are easier to find with the law flipped upside down (it's still true): " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("sin "+v("B"), bs)+" = "+mathfmt.StackedFractionHTML("sin "+Ad, as)) + ".",
		"Multiply both sides by " + bs + ": " + mathfmt.MathHTML("sin "+v("B")+" = "+mathfmt.StackedFractionHTML(bs+" · sin "+Ad, as)+" ≈ "+mathfmt.StackedFractionHTML(bs+" × "+mathfmt.FormatFloat(math.Sin(rad), 4), as)+" ≈ "+mathfmt.FormatFloat(sinB, 4)) + ".",
		"Undo the sine with the " + glossary.Term("inverse_trig", "inverse sine") + " (the sin" + mathfmt.SuperscriptHTML("−1") + " key, degree mode): " + mathfmt.MathHTML(v("B")+" ≈ sin"+mathfmt.SuperscriptHTML("−1")+"("+mathfmt.FormatFloat(sinB, 4)+") ≈ "+mathfmt.FormatFloat(B, 3)+"°") + ". Rounded: " + mathfmt.MathHTML(degreesTenthHTML(B)) + ".",
		"Could " + mathfmt.MathHTML(v("B")) + " be the obtuse partner " + mathfmt.MathHTML("180° − "+degreesTenthHTML(B)) + " instead? No: side " + mathfmt.MathHTML(v("b")+" = "+bs) + " is shorter than " + mathfmt.MathHTML(v("a")+" = "+as) + ", so " + mathfmt.MathHTML(v("B")) + " must be smaller than " + mathfmt.MathHTML(Ad) + ". Only the acute answer fits ✓",
	}
	return decimalAnswer(p, B, 1, 0.051)
}

func lawSinesAmbiguous(r *rand.Rand) Problem {
	v := mathfmt.VarHTML
	var A, a, b, count int
	var h float64
	for {
		A = randInt(r, 25, 65)
		b = randInt(r, 8, 16)
		h = float64(b) * math.Sin(float64(A)*math.Pi/180)
		count = r.IntN(3) // number of triangles wanted
		switch count {
		case 0:
			a = int(math.Floor(h)) - r.IntN(2)
		case 1:
			a = b + randInt(r, 0, 5)
		default:
			lo := int(math.Floor(h)) + 1
			if lo > b-1 {
				continue
			}
			a = randInt(r, lo, b-1)
		}
		if a >= 2 && math.Abs(float64(a)-h) > 0.15 {
			break
		}
	}
	as, bs, Ad := strconv.Itoa(a), strconv.Itoa(b), mathfmt.DegreesHTML(A)
	sinA := math.Sin(float64(A) * math.Pi / 180)
	var p Problem
	p.Prompt = fmt.Sprintf("In triangle ABC, %s, %s, and %s. How many different triangles have these measurements? (Type 0 if none fits.)",
		mathfmt.MathHTML(v("A")+" = "+Ad), mathfmt.MathHTML(v("a")+" = "+as), mathfmt.MathHTML(v("b")+" = "+bs))
	p.Steps = []string{
		"We know two sides and an angle that is <b>not</b> between them (side, side, angle). That's the " + glossary.Term("trig_ambiguous") + ": side " + mathfmt.MathHTML(v("a")) + " swings from corner C and may hit the bottom line twice, once, or not at all.",
		"Find the height " + mathfmt.MathHTML(v("h")) + " from corner C down to the bottom side, the shortest reach side " + mathfmt.MathHTML(v("a")) + " needs: " +
			mathfmt.MathHTML(v("h")+" = "+v("b")+" · sin "+v("A")+" = "+bs+" × sin "+Ad+" ≈ "+bs+" × "+mathfmt.FormatFloat(sinA, 4)+" ≈ "+mathfmt.FormatFloat(h, 2)) + ".",
	}
	B := math.Asin(float64(b)*sinA/float64(a)) * 180 / math.Pi
	switch count {
	case 0:
		p.Steps = append(p.Steps, "Compare: "+mathfmt.MathHTML(v("a")+" = "+as)+" is shorter than "+mathfmt.MathHTML(v("h")+" ≈ "+mathfmt.FormatFloat(h, 2))+". Side "+mathfmt.MathHTML(v("a"))+" can't reach the bottom line at all, so <b>no triangle</b> fits.",
			"Check with the "+glossary.Term("law_of_sines")+": it would need "+mathfmt.MathHTML("sin "+v("B")+" = "+mathfmt.StackedFractionHTML(bs+" · sin "+Ad, as)+" ≈ "+mathfmt.FormatFloat(float64(b)*sinA/float64(a), 3))+", but a sine can never be more than 1 ✓")
	case 1:
		p.Steps = append(p.Steps, "Compare: "+mathfmt.MathHTML(v("a")+" = "+as)+" is at least as long as "+mathfmt.MathHTML(v("b")+" = "+bs)+". It reaches past the height and can only land on one side of corner A, so <b>exactly one triangle</b> fits.",
			"Its angle "+mathfmt.MathHTML(v("B")+" ≈ "+degreesTenthHTML(B))+" (from the law of sines). The obtuse partner "+mathfmt.MathHTML("180° − "+degreesTenthHTML(B)+" = "+degreesTenthHTML(180-B))+" is too big: added to "+mathfmt.MathHTML(Ad)+" it leaves no room for angle "+mathfmt.MathHTML(v("C"))+"."+
				figures.Figure(figures.ObliqueTriangle{AngleA: float64(A), AngleB: B, LabelA: strconv.Itoa(A) + "°", SideA: as, SideB: bs, NotToScale: true}.SVG(), "The one triangle that fits."))
	default:
		p.Steps = append(p.Steps, "Compare: "+mathfmt.MathHTML(v("h")+" ≈ "+mathfmt.FormatFloat(h, 2))+" < "+mathfmt.MathHTML(v("a")+" = "+as)+" < "+mathfmt.MathHTML(v("b")+" = "+bs)+". Side "+mathfmt.MathHTML(v("a"))+" is long enough to reach the bottom line, but shorter than "+mathfmt.MathHTML(v("b"))+", so it can land in two places: <b>exactly two triangles</b>.",
			"The law of sines gives "+mathfmt.MathHTML(v("B")+" ≈ "+degreesTenthHTML(B))+" or its "+glossary.Term("supplementary_ang", "supplementary")+" partner "+mathfmt.MathHTML("180° − "+degreesTenthHTML(B)+" = "+degreesTenthHTML(180-B))+", and both leave room for angle "+mathfmt.MathHTML(v("C"))+"."+
				figures.Row(
					figures.Figure(figures.ObliqueTriangle{AngleA: float64(A), AngleB: B, LabelA: strconv.Itoa(A) + "°", LabelB: tenth(B) + "°", SideA: as, SideB: bs, NotToScale: true}.SVG(), "Triangle 1: angle B is acute."),
					figures.Figure(figures.ObliqueTriangle{AngleA: float64(A), AngleB: 180 - B, LabelA: strconv.Itoa(A) + "°", LabelB: tenth(180-B) + "°", SideA: as, SideB: bs, NotToScale: true}.SVG(), "Triangle 2: angle B is obtuse.")))
	}
	p.Hint = "Type a number: 0, 1 or 2."
	return integerAnswer(p, count)
}

// ================= Law of cosines =================

// GenLawCosines makes law-of-cosines problems: the side across from a known
// angle between two known sides, the largest angle of a triangle with three
// known sides, and a word problem about two paths that split apart.
func GenLawCosines(r *rand.Rand) Problem {
	switch r.IntN(3) {
	case 0:
		return lawCosinesSide(r, false)
	case 1:
		return lawCosinesAngle(r)
	default:
		return lawCosinesSide(r, true)
	}
}

// lawCosinesFormulaHTML writes the law of cosines for side a.
func lawCosinesFormulaHTML() string {
	v, sq := mathfmt.VarHTML, mathfmt.SuperscriptHTML("2")
	return mathfmt.MathHTML(v("a") + sq + " = " + v("b") + sq + " + " + v("c") + sq + " − 2" + v("b") + v("c") + " cos " + v("A"))
}

func lawCosinesSide(r *rand.Rand, story bool) Problem {
	b, c := randInt(r, 4, 18), randInt(r, 4, 18)
	A := randInt(r, 25, 140)
	if A == 90 {
		A = 95
	}
	rad := float64(A) * math.Pi / 180
	a2 := float64(b*b+c*c) - 2*float64(b*c)*math.Cos(rad)
	a := math.Sqrt(a2)
	B := math.Acos((a2+float64(c*c)-float64(b*b))/(2*a*float64(c))) * 180 / math.Pi
	v, sq := mathfmt.VarHTML, mathfmt.SuperscriptHTML("2")
	bs, cs, Ad := strconv.Itoa(b), strconv.Itoa(c), mathfmt.DegreesHTML(A)
	var p Problem
	p.Hint = "Round to the nearest tenth."
	fig := figures.ObliqueTriangle{AngleA: float64(A), AngleB: B, LabelA: strconv.Itoa(A) + "°", SideB: bs, SideC: cs, SideA: "a", Highlight: "a", NotToScale: true}.SVG()
	if story {
		p.Prompt = fmt.Sprintf("Two hikers leave camp A at the same time. One walks %d km in a straight line to point C; the other walks %d km to point B. The angle between their paths is %d°. How far apart are they? Round to the nearest tenth of a kilometer.", b, c, A) + figures.Figure(fig, "")
	} else {
		p.Prompt = fmt.Sprintf("In triangle ABC, %s, %s, and %s. Find %s. Round to the nearest tenth.",
			mathfmt.MathHTML(v("b")+" = "+bs), mathfmt.MathHTML(v("c")+" = "+cs), mathfmt.MathHTML(v("A")+" = "+Ad), mathfmt.MathHTML(v("a"))) + figures.Figure(fig, "")
	}
	steps := []string{}
	if story {
		steps = append(steps, "Draw it as triangle ABC: the paths are sides "+mathfmt.MathHTML(v("b")+" = "+bs)+" (A to C) and "+mathfmt.MathHTML(v("c")+" = "+cs)+" (A to B), with the "+mathfmt.MathHTML(Ad)+" angle at camp A between them. The distance between the hikers is side "+mathfmt.MathHTML(v("a"))+", from B to C.")
	}
	steps = append(steps,
		"We know two sides and the "+glossary.Term("included_angle")+" (the angle between them), but no angle with its own across-side, so the law of sines can't start. Use the "+glossary.Term("law_of_cosines")+": "+lawCosinesFormulaHTML()+".",
		"Put in the numbers: "+mathfmt.MathHTML(v("a")+sq+" = "+bs+sq+" + "+cs+sq+" − 2 · "+bs+" · "+cs+" · cos "+Ad)+".",
		"Work it out: "+mathfmt.MathHTML(strconv.Itoa(b*b)+" + "+strconv.Itoa(c*c)+" − "+strconv.Itoa(2*b*c)+" × "+parenNegative(signedDecimal(math.Cos(rad), 4))+" ≈ "+mathfmt.FormatFloat(a2, 3))+
			cosineSignNote(A),
		"Take the "+glossary.Term("square_root")+": "+mathfmt.MathHTML(v("a")+" ≈ "+mathfmt.SqrtHTML(mathfmt.FormatFloat(a2, 3))+" ≈ "+mathfmt.FormatFloat(a, 3))+". Rounded: "+mathfmt.MathHTML(tenth(a))+".",
	)
	p.Steps = steps
	return decimalAnswer(p, a, 1, 0.051)
}

// cosineSignNote explains what the cosine of the angle does to the sum.
func cosineSignNote(A int) string {
	if A > 90 {
		return ". (The angle is more than 90°, so its cosine is negative and the last part actually <b>adds</b>: the side across from a wide angle is long.)"
	}
	return ". (The angle is less than 90°, so its cosine is positive and the last part takes some away.)"
}

func lawCosinesAngle(r *rand.Rand) Problem {
	var a, b, c int
	for {
		s := []int{randInt(r, 4, 16), randInt(r, 4, 16), randInt(r, 4, 16)}
		sort.Ints(s)
		a, b, c = s[0], s[1], s[2]
		if a+b > c+1 && c > b {
			break
		}
	}
	cosC := float64(a*a+b*b-c*c) / float64(2*a*b)
	C := math.Acos(cosC) * 180 / math.Pi
	cosA := float64(b*b+c*c-a*a) / float64(2*b*c)
	A := math.Acos(cosA) * 180 / math.Pi
	v, sq := mathfmt.VarHTML, mathfmt.SuperscriptHTML("2")
	as, bs, cs := strconv.Itoa(a), strconv.Itoa(b), strconv.Itoa(c)
	var p Problem
	p.Hint = "Round to the nearest tenth of a degree. Type just the number."
	p.Prompt = fmt.Sprintf("A triangle has sides %s, %s, and %s. Find angle %s, the largest angle. Round to the nearest tenth of a degree.",
		mathfmt.MathHTML(v("a")+" = "+as), mathfmt.MathHTML(v("b")+" = "+bs), mathfmt.MathHTML(v("c")+" = "+cs), mathfmt.MathHTML(v("C"))) +
		figures.Figure(figures.ObliqueTriangle{AngleA: A, AngleB: 180 - A - C, LabelC: "?", SideA: as, SideB: bs, SideC: cs, NotToScale: true}.SVG(), "")
	kind := "acute (less than 90°)"
	if cosC < 0 {
		kind = "obtuse (more than 90°)"
	}
	p.Steps = []string{
		"We know all three sides and no angles, so use the " + glossary.Term("law_of_cosines") + ". Written for angle " + mathfmt.MathHTML(v("C")) + " (across from side " + mathfmt.MathHTML(v("c")) + "): " +
			mathfmt.MathHTML(v("c")+sq+" = "+v("a")+sq+" + "+v("b")+sq+" − 2"+v("a")+v("b")+" cos "+v("C")) + ".",
		"Put in the sides: " + mathfmt.MathHTML(cs+sq+" = "+as+sq+" + "+bs+sq+" − 2 · "+as+" · "+bs+" · cos "+v("C")) + ", which is " + mathfmt.MathHTML(strconv.Itoa(c*c)+" = "+strconv.Itoa(a*a+b*b)+" − "+strconv.Itoa(2*a*b)+" cos "+v("C")) + ".",
		"Get " + mathfmt.MathHTML("cos "+v("C")) + " alone: subtract " + strconv.Itoa(a*a+b*b) + " from both sides, then divide by " + mathfmt.NumHTML(-2*a*b) + ": " +
			mathfmt.MathHTML("cos "+v("C")+" = "+mathfmt.StackedFractionHTML(strconv.Itoa(c*c)+" − "+strconv.Itoa(a*a+b*b), mathfmt.NumHTML(-2*a*b))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(a*a+b*b-c*c), strconv.Itoa(2*a*b))+" ≈ "+signedDecimal(cosC, 4)) + ".",
		"Undo the cosine with the " + glossary.Term("inverse_trig", "inverse cosine") + " (cos" + mathfmt.SuperscriptHTML("−1") + " key, degree mode): " + mathfmt.MathHTML(v("C")+" ≈ cos"+mathfmt.SuperscriptHTML("−1")+"("+signedDecimal(cosC, 4)+") ≈ "+mathfmt.FormatFloat(C, 3)+"°") + ". Rounded: " + mathfmt.MathHTML(degreesTenthHTML(C)) + ".",
		"Check: the cosine came out " + map[bool]string{true: "negative", false: "positive"}[cosC < 0] + ", so the angle is " + kind + ". And it's across from the longest side, so it should be the biggest angle ✓",
	}
	return decimalAnswer(p, C, 1, 0.051)
}

// ================= Graphs of sine and cosine =================

// sinusoid is y = A·fn(B·x − shift) + D with B = Bn/Bd and the shift a
// multiple of π (ShiftN/ShiftD · π).
type sinusoid struct {
	fn             string
	A, Bn, Bd, D   int
	ShiftN, ShiftD int
}

func (s sinusoid) b() float64 { return float64(s.Bn) / float64(s.Bd) }

// eval computes the function at x (radians).
func (s sinusoid) eval(x float64) float64 {
	arg := s.b()*x - float64(s.ShiftN)/float64(max(s.ShiftD, 1))*math.Pi
	if s.fn == "sin" {
		return float64(s.A)*math.Sin(arg) + float64(s.D)
	}
	return float64(s.A)*math.Cos(arg) + float64(s.D)
}

// periodFrac is the period as a multiple of π: 2π ÷ B.
func (s sinusoid) periodFrac() mathfmt.Frac { return mathfmt.NewFrac(2*s.Bd, s.Bn) }

// parts writes the equation's pieces, as HTML or as plain figure text.
func (s sinusoid) write(plain bool) string {
	x := mathfmt.VarHTML("x")
	if plain {
		x = "x"
	}
	var out strings.Builder
	out.WriteString("y = ")
	switch s.A {
	case 1:
	case -1:
		out.WriteString("−")
	default:
		out.WriteString(strings.Replace(strconv.Itoa(s.A), "-", "−", 1) + " ")
	}
	out.WriteString(s.fn)
	var inner string
	switch {
	case s.Bn == 1 && s.Bd == 1:
		inner = x
	case s.Bd == 1:
		inner = strconv.Itoa(s.Bn) + x
	default:
		if plain {
			inner = x + "/" + strconv.Itoa(s.Bd)
		} else {
			inner = mathfmt.StackedFractionHTML(strconv.Itoa(s.Bn), strconv.Itoa(s.Bd)) + x
		}
	}
	if s.ShiftN != 0 {
		sh := figures.PiLabel(mathfmt.AbsInt(s.ShiftN), s.ShiftD)
		if !plain {
			sh = radiansHTML(mathfmt.NewFrac(mathfmt.AbsInt(s.ShiftN), s.ShiftD))
		}
		op := " − "
		if s.ShiftN < 0 {
			op = " + "
		}
		inner += op + sh
	}
	if inner == x {
		out.WriteString(" " + x)
	} else {
		out.WriteString("(" + inner + ")")
	}
	switch {
	case s.D > 0:
		out.WriteString(" + " + strconv.Itoa(s.D))
	case s.D < 0:
		out.WriteString(" − " + strconv.Itoa(-s.D))
	}
	return out.String()
}

func (s sinusoid) html() string  { return mathfmt.MathHTML(s.write(false)) }
func (s sinusoid) plain() string { return s.write(true) }

// window picks a graph window that shows at least one full cycle and the
// x-axis, with x ticks every π/2 (or every π for long periods).
func (s sinusoid) window() (xmax, ymin, ymax, xstep float64) {
	period := s.periodFrac().Float() * math.Pi
	xmax, xstep = 2*math.Pi, 0.5
	if period > 2*math.Pi+1e-9 {
		xmax, xstep = period, 1
	}
	amp := float64(mathfmt.AbsInt(s.A))
	ymin = math.Min(0, float64(s.D)-amp) - 1
	ymax = math.Max(0, float64(s.D)+amp) + 1
	return
}

// graph draws the wave alone, the way a problem shows it.
func (s sinusoid) graph() *figures.TrigGraph {
	xmax, ymin, ymax, xstep := s.window()
	g := figures.NewTrigGraph(0, xmax, ymin, ymax)
	g.XStep = xstep
	g.Curve(s.eval, figures.PenMain)
	return g
}

// explainedFigure draws the wave with its midline, amplitude and period marked.
func (s sinusoid) explainedFigure(caption string) string {
	g := s.graph()
	amp := float64(mathfmt.AbsInt(s.A))
	period := s.periodFrac().Float() * math.Pi
	g.HorizontalLine(float64(s.D), figures.PenGuide)
	// the first high point after x = 0 (not on the y-axis, so the arrow is clear)
	best := 0.0
	xmax, _, _, _ := s.window()
	for i := 1; i <= 2000; i++ {
		x := xmax * float64(i) / 2000
		if x > 0.15 && s.eval(x) > float64(s.D)+amp-1e-6 {
			best = x
			break
		}
	}
	if best > 0 {
		g.VerticalMeasure(best, float64(s.D), float64(s.D)+amp, "amplitude "+strconv.Itoa(int(amp)), figures.PenRise)
	}
	g.HorizontalMeasure(0, period, float64(s.D)+amp+0.5, "period "+figures.PiLabel(s.periodFrac().N, s.periodFrac().D), figures.PenRun)
	return figures.Figure(g.SVG("graph of "+s.plain()), caption)
}

// randomSinusoid picks a wave whose period lines up with π/2 ticks.
func randomSinusoid(r *rand.Rand, allowThirds bool) sinusoid {
	s := sinusoid{fn: pickOne(r, "sin", "cos"), A: randNonZero(r, -4, 4), D: randInt(r, -2, 2), ShiftD: 1}
	bs := [][2]int{{1, 1}, {2, 1}, {4, 1}, {1, 2}}
	if allowThirds {
		bs = append(bs, [2]int{3, 1})
	}
	b := pickOne(r, bs...)
	s.Bn, s.Bd = b[0], b[1]
	return s
}

// GenTrigGraph makes problems about graphs of sine and cosine: amplitude,
// period, highest or lowest value, phase shift, matching an equation to a
// graph, and reading the amplitude or period off a graph.
func GenTrigGraph(r *rand.Rand) Problem {
	switch r.IntN(6) {
	case 0:
		return trigGraphAmplitude(r)
	case 1:
		return trigGraphPeriod(r)
	case 2:
		return trigGraphExtreme(r)
	case 3:
		return trigGraphPhaseShift(r)
	case 4:
		return trigGraphMatchEquation(r)
	default:
		return trigGraphRead(r)
	}
}

func amplitudeSteps(s sinusoid) []string {
	steps := []string{
		"In " + mathfmt.MathHTML("y = "+mathfmt.VarHTML("A")+" "+s.fn+"("+mathfmt.VarHTML("B")+mathfmt.VarHTML("x")+") + "+mathfmt.VarHTML("D")) + ", the number in front of " + s.fn + " stretches the wave up and down. The " + glossary.Term("trig_amplitude") + " is its size without the sign: " + mathfmt.MathHTML("|"+mathfmt.VarHTML("A")+"|") + ".",
		"Here " + mathfmt.MathHTML(mathfmt.VarHTML("A")+" = "+mathfmt.NumHTML(s.A)) + ", so the amplitude is " + mathfmt.MathHTML("|"+mathfmt.NumHTML(s.A)+"| = "+strconv.Itoa(mathfmt.AbsInt(s.A))) + ".",
	}
	if s.A < 0 {
		steps = append(steps, "The minus sign doesn't change the size. It flips the wave upside down, so it heads down first where "+s.fn+" would head up.")
	}
	if s.D != 0 {
		steps = append(steps, "The "+mathfmt.MathHTML(mathfmt.NumInParensHTML(s.D))+" at the end lifts or lowers the whole wave (its "+glossary.Term("trig_midline")+" is "+mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.NumHTML(s.D))+"), but the wave is still "+strconv.Itoa(mathfmt.AbsInt(s.A))+" tall above and below that line.")
	}
	return steps
}

func trigGraphAmplitude(r *rand.Rand) Problem {
	s := randomSinusoid(r, true)
	var p Problem
	p.Prompt = "What is the amplitude of " + s.html() + "?"
	p.Steps = append(amplitudeSteps(s), "So the amplitude is "+strconv.Itoa(mathfmt.AbsInt(s.A))+"."+s.explainedFigure("The dashed line is the midline. The green arrow is the amplitude: how far the wave rises above it."))
	return integerAnswer(p, mathfmt.AbsInt(s.A))
}

func periodSteps(s sinusoid) []string {
	pf := s.periodFrac()
	bHTML := mathfmt.FractionHTML(mathfmt.NewFrac(s.Bn, s.Bd))
	return []string{
		"Plain " + mathfmt.MathHTML(s.fn+" "+mathfmt.VarHTML("x")) + " repeats every " + mathfmt.MathHTML("2π") + ", one full turn of the unit circle. That length is its " + glossary.Term("trig_period") + ".",
		"The number multiplying " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " inside, " + mathfmt.MathHTML(mathfmt.VarHTML("B")) + ", speeds the wave up (or slows it down). Period " + mathfmt.MathHTML("= "+mathfmt.StackedFractionHTML("2π", mathfmt.VarHTML("B"))) + ".",
		"Here " + mathfmt.MathHTML(mathfmt.VarHTML("B")+" = "+bHTML) + ", so the period is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2π", bHTML)+" = "+radiansHTML(pf)) + ".",
	}
}

func trigGraphPeriod(r *rand.Rand) Problem {
	s := randomSinusoid(r, true)
	pf := s.periodFrac()
	var p Problem
	p.Prompt = "What is the period of " + s.html() + "?"
	p.Hint = "Type pi for π, e.g. pi/2 or 4pi."
	p.Steps = append(periodSteps(s), "Sense check: "+map[bool]string{true: "B is bigger than 1, so the wave repeats faster and the period is shorter than 2π ✓", false: "B is less than 1, so the wave is stretched out and the period is longer than 2π ✓"}[s.b() > 1]+s.explainedFigure("The orange arrow spans one full cycle: the period."))
	if s.Bn == 1 && s.Bd == 1 {
		p.Steps[len(p.Steps)-1] = "There's no number squeezing " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ", so the period stays 2π." + s.explainedFigure("The orange arrow spans one full cycle: the period.")
	}
	p.Kind = KindNumber
	p.Ans.Value = pf.Float() * math.Pi
	p.Canonical, p.Display = radiansText(pf), mathfmt.MathHTML(radiansHTML(pf))
	return p
}

func trigGraphExtreme(r *rand.Rand) Problem {
	s := randomSinusoid(r, true)
	amp := mathfmt.AbsInt(s.A)
	askMax := r.IntN(2) == 0
	word, val, op := "maximum (highest)", s.D+amp, "+"
	if !askMax {
		word, val, op = "minimum (lowest)", s.D-amp, "−"
	}
	var p Problem
	p.Prompt = "What is the " + word + " value of " + s.html() + "?"
	p.Steps = []string{
		"On its own, " + mathfmt.MathHTML(s.fn+" "+mathfmt.VarHTML("x")) + " swings between −1 and 1.",
		"Multiplying by " + mathfmt.MathHTML(mathfmt.NumHTML(s.A)) + " makes it swing between " + mathfmt.MathHTML(mathfmt.NumHTML(-amp)) + " and " + mathfmt.MathHTML(strconv.Itoa(amp)) + " (the " + glossary.Term("trig_amplitude") + " is " + strconv.Itoa(amp) + "; a minus sign only flips it, the range is the same).",
		"Adding " + mathfmt.MathHTML(mathfmt.NumInParensHTML(s.D)) + " moves everything to the " + glossary.Term("trig_midline") + " " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.NumHTML(s.D)) + ". The wave goes from " +
			mathfmt.MathHTML(mathfmt.NumHTML(s.D)+" − "+strconv.Itoa(amp)+" = "+mathfmt.NumHTML(s.D-amp)) + " up to " + mathfmt.MathHTML(mathfmt.NumHTML(s.D)+" + "+strconv.Itoa(amp)+" = "+mathfmt.NumHTML(s.D+amp)) + ".",
		"So the " + strings.Split(word, " ")[0] + " is midline " + op + " amplitude = " + mathfmt.MathHTML(mathfmt.NumHTML(val)) + "." + s.explainedFigure("The wave rocks around the dashed midline, going the amplitude above and below it."),
	}
	return integerAnswer(p, val)
}

func trigGraphPhaseShift(r *rand.Rand) Problem {
	shifts := [][2]int{{1, 6}, {1, 4}, {1, 3}, {1, 2}, {2, 3}, {3, 4}, {1, 1}}
	sh := pickOne(r, shifts...)
	dir := randSign(r)
	s := sinusoid{fn: pickOne(r, "sin", "cos"), A: pickOne(r, 1, 2, 3), Bn: 1, Bd: 1, ShiftN: dir * sh[0], ShiftD: sh[1]}
	amount := figures.PiLabel(sh[0], sh[1])
	amountHTML := radiansHTML(mathfmt.NewFrac(sh[0], sh[1]))
	correct := amount + " to the right"
	if dir < 0 {
		correct = amount + " to the left"
	}
	var p Problem
	p.Prompt = "Compared with the graph of " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+map[bool]string{true: "", false: strconv.Itoa(s.A) + " "}[s.A == 1]+s.fn+" "+mathfmt.VarHTML("x")) + ", the graph of " + s.html() + " is shifted sideways. How far is it shifted to the <b>right</b>? (A shift to the left is a negative number.)"
	p.Hint = "Type pi for π, like pi/4 for a shift right or -pi/4 for a shift left."
	signed := "minus"
	if dir < 0 {
		signed = "plus"
	}
	parent := sinusoid{fn: s.fn, A: s.A, Bn: 1, Bd: 1, ShiftD: 1}
	g := figures.NewTrigGraph(0, 2*math.Pi, -float64(s.A)-1, float64(s.A)+1.6)
	g.Curve(parent.eval, figures.PenParent).Curve(s.eval, figures.PenMain)
	peak := 0.0 // where the parent reaches its first high point (sin: π/2, cos: 0)
	if s.fn == "sin" {
		peak = math.Pi / 2
	}
	shiftBy := float64(dir*sh[0]) / float64(sh[1]) * math.Pi
	from, to := peak, peak+shiftBy
	if to < 0 { // shifted off the left edge: follow the next high point instead
		from, to = peak+2*math.Pi, peak+2*math.Pi+shiftBy
	}
	if from > 2*math.Pi {
		from, to = from-2*math.Pi, to-2*math.Pi
	}
	g.HorizontalMeasure(from, to, float64(s.A)+0.6, map[bool]string{true: "right ", false: "left "}[dir > 0]+amount, figures.PenRun)
	p.Steps = []string{
		"Inside the function, " + mathfmt.MathHTML("("+mathfmt.VarHTML("x")+" − "+mathfmt.VarHTML("c")+")") + " slides a graph " + mathfmt.MathHTML(mathfmt.VarHTML("c")) + " to the <b>right</b>, and " + mathfmt.MathHTML("("+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("c")+")") + " slides it to the <b>left</b>. This slide is the " + glossary.Term("trig_phase_shift") + ".",
		"Why the opposite of the sign? The new graph reaches each height when " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" "+map[bool]string{true: "−", false: "+"}[dir > 0]+" "+amountHTML) + " equals the old input, so it gets there " + map[bool]string{true: "later (further right)", false: "earlier (further left)"}[dir > 0] + ".",
		"Here the inside is " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " " + signed + " " + mathfmt.MathHTML(amountHTML) + ", so the graph moves " + correct + "." +
			figures.Figure(g.SVG("the parent graph and the shifted graph"), "Dashed: "+parent.plain()+". Blue: "+s.plain()+". Every point slides "+correct+"."),
	}
	shiftFrac := mathfmt.NewFrac(dir*sh[0], sh[1])
	p.Steps = append(p.Steps, "Moving "+correct+" is a shift right of "+mathfmt.MathHTML(radiansHTML(shiftFrac))+map[bool]string{true: ".", false: " (left counts as negative)."}[dir > 0])
	p.Kind = KindNumber
	p.Ans.Value = shiftFrac.Float() * math.Pi
	p.Canonical, p.Display = radiansText(shiftFrac), mathfmt.MathHTML(radiansHTML(shiftFrac))
	return p
}

// typed writes the equation the way a student types it, such as
// "y = -2*sin(x/2 - pi/4) + 1".
func (s sinusoid) typed() string {
	inner := "x"
	switch {
	case s.Bn != 1 && s.Bd != 1:
		inner = fmt.Sprintf("%dx/%d", s.Bn, s.Bd)
	case s.Bd != 1:
		inner = fmt.Sprintf("x/%d", s.Bd)
	case s.Bn != 1:
		inner = fmt.Sprintf("%dx", s.Bn)
	}
	if s.ShiftN != 0 {
		op := " - "
		if s.ShiftN < 0 {
			op = " + "
		}
		inner += op + radiansText(mathfmt.NewFrac(mathfmt.AbsInt(s.ShiftN), max(s.ShiftD, 1)))
	}
	out := "y = "
	switch s.A {
	case 1:
	case -1:
		out += "-"
	default:
		out += strconv.Itoa(s.A)
	}
	out += s.fn + "(" + inner + ")"
	switch {
	case s.D > 0:
		out += fmt.Sprintf(" + %d", s.D)
	case s.D < 0:
		out += fmt.Sprintf(" - %d", -s.D)
	}
	return out
}

func trigGraphMatchEquation(r *rand.Rand) Problem {
	s := randomSinusoid(r, false)
	amp := mathfmt.AbsInt(s.A)
	var p Problem
	p.Prompt = "Write an equation of the form " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("A")+" sin("+mathfmt.VarHTML("Bx")+") + "+mathfmt.VarHTML("D")) + " or " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("A")+" cos("+mathfmt.VarHTML("Bx")+") + "+mathfmt.VarHTML("D")) + " for the graph shown." + figures.Figure(s.graph().SVG("graph of a sine or cosine wave"), "")
	start := "At " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = 0") + " the graph "
	switch {
	case s.fn == "sin" && s.A > 0:
		start += "is on its midline and heading <b>up</b>: that's how sine starts."
	case s.fn == "sin":
		start += "is on its midline and heading <b>down</b>: an upside-down sine (negative in front)."
	case s.A > 0:
		start += "is at its <b>highest</b> point: that's how cosine starts."
	default:
		start += "is at its <b>lowest</b> point: an upside-down cosine (negative in front)."
	}
	pf := s.periodFrac()
	p.Steps = []string{
		"Find the " + glossary.Term("trig_midline") + ": halfway between the highest value " + mathfmt.MathHTML(mathfmt.NumHTML(s.D+amp)) + " and the lowest value " + mathfmt.MathHTML(mathfmt.NumHTML(s.D-amp)) + ", which is " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.NumHTML(s.D)) + ". " + map[bool]string{true: "So nothing is added at the end of the equation.", false: "So the equation ends in " + mathfmt.MathHTML(map[bool]string{true: "+ ", false: "− "}[s.D > 0]+strconv.Itoa(mathfmt.AbsInt(s.D))) + "."}[s.D == 0],
		"The " + glossary.Term("trig_amplitude") + " is the distance from the midline to the top: " + mathfmt.MathHTML(mathfmt.NumHTML(s.D+amp)+" − "+mathfmt.NumInParensHTML(s.D)+" = "+strconv.Itoa(amp)) + ".",
		start,
		"One full " + glossary.Term("trig_cycle") + " takes " + mathfmt.MathHTML(radiansHTML(pf)) + " (count the grid lines), so the " + glossary.Term("trig_period") + " is " + mathfmt.MathHTML(radiansHTML(pf)) + " and " + mathfmt.MathHTML(mathfmt.VarHTML("B")+" = "+mathfmt.StackedFractionHTML("2π", "period")+" = "+mathfmt.FractionHTML(mathfmt.NewFrac(s.Bn, s.Bd))) + ".",
		"Together: " + s.html() + "." + s.explainedFigure("Midline dashed, amplitude in green, one period in orange."),
	}
	p = equationAnswer(p, s.typed(), s.html())
	p.Hint = "Type it like y = 3sin(2x) + 1 or y = -2cos(x/2) - 1. Any equation with exactly this graph counts."
	return p
}

func trigGraphRead(r *rand.Rand) Problem {
	s := randomSinusoid(r, false)
	amp := mathfmt.AbsInt(s.A)
	var p Problem
	g := s.graph()
	if r.IntN(2) == 0 {
		p.Prompt = "The graph of a sine or cosine function is shown. What is its amplitude?" + figures.Figure(g.SVG("graph of a sine or cosine wave"), "")
		p.Steps = []string{
			"Read the highest value (" + mathfmt.MathHTML(mathfmt.NumHTML(s.D+amp)) + ") and the lowest value (" + mathfmt.MathHTML(mathfmt.NumHTML(s.D-amp)) + ") off the graph.",
			"The " + glossary.Term("trig_amplitude") + " is half the distance between them: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(s.D+amp)+" − "+mathfmt.NumInParensHTML(s.D-amp), "2")+" = "+mathfmt.StackedFractionHTML(strconv.Itoa(2*amp), "2")+" = "+strconv.Itoa(amp)) + ".",
			"Another way: the " + glossary.Term("trig_midline") + " is " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.NumHTML(s.D)) + ", and the wave rises " + strconv.Itoa(amp) + " above it." + s.explainedFigure("The green arrow measures from the midline up to a high point."),
		}
		return integerAnswer(p, amp)
	}
	pf := s.periodFrac()
	p.Prompt = "The graph of a sine or cosine function is shown. What is its period?" + figures.Figure(g.SVG("graph of a sine or cosine wave"), "")
	p.Hint = "Type pi for π, e.g. pi/2 or 4pi."
	p.Steps = []string{
		"The " + glossary.Term("trig_period") + " is how far you go along the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-axis before the pattern repeats.",
		"Start where the graph crosses the y-axis, at height " + mathfmt.MathHTML(signedDecimal(s.eval(0), 0)) + ", and follow it until it is back at that height going the same way. That happens at " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+radiansHTML(pf)) + ".",
		"So the period is " + mathfmt.MathHTML(radiansHTML(pf)) + "." + s.explainedFigure("The orange arrow spans one full cycle."),
	}
	p.Kind = KindNumber
	p.Ans.Value = pf.Float() * math.Pi
	p.Canonical, p.Display = radiansText(pf), mathfmt.MathHTML(radiansHTML(pf))
	return p
}

// ================= Inverse trig functions =================

// inverseTrigRange describes what an inverse trig function may answer with.
type inverseTrigRange struct {
	name, fn         string
	angles           []int // the special angles in its range, in degrees
	from, to         float64
	ends             [2]string
	rangeDeg, rangeR string // the range in words, degrees and radians
}

var inverseTrigRanges = []inverseTrigRange{
	{"arcsin", "sin", []int{-90, -60, -45, -30, 0, 30, 45, 60, 90}, -90, 90, [2]string{"−π/2", "π/2"}, "−90° to 90°", "−π/2 to π/2"},
	{"arccos", "cos", []int{0, 30, 45, 60, 90, 120, 135, 150, 180}, 0, 180, [2]string{"0", "π"}, "0° to 180°", "0 to π"},
	{"arctan", "tan", []int{-60, -45, -30, 0, 30, 45, 60}, -90, 90, [2]string{"−π/2", "π/2"}, "between −90° and 90°", "between −π/2 and π/2"},
}

// GenInverseTrig makes inverse trig problems: exact values of arcsin, arccos
// and arctan (in radians or degrees), and expressions like sin(arccos(3/5))
// worked out with a right triangle.
func GenInverseTrig(r *rand.Rand) Problem {
	if r.IntN(3) == 0 {
		return inverseTrigComposition(r)
	}
	return inverseTrigExact(r, r.IntN(2) == 0)
}

// inverseName writes arcsin as "arcsin" or as "sin⁻¹".
func inverseName(rg inverseTrigRange, useArc bool) string {
	if useArc {
		return rg.name
	}
	return rg.fn + mathfmt.SuperscriptHTML("−1")
}

func inverseTrigExact(r *rand.Rand, inRadians bool) Problem {
	rg := pickOne(r, inverseTrigRanges...)
	ans := pickOne(r, rg.angles...)
	text, html, value, _ := exactTrig(rg.fn, ans)
	_ = text
	name := inverseName(rg, r.IntN(2) == 0)
	ref := referenceAngleOf(ans)
	var p Problem
	units := "radians"
	p.Hint = "Type pi for π, e.g. -pi/6."
	if !inRadians {
		units = "degrees"
		p.Hint = "Type the angle in degrees, e.g. -30 (no ° sign needed)."
	}
	p.Prompt = "Find the exact value of " + mathfmt.MathHTML(name+"("+html+")") + ". Give your answer in " + units + "."
	rangeText := rg.rangeR
	if !inRadians {
		rangeText = rg.rangeDeg
	}
	p.Steps = []string{
		mathfmt.MathHTML(name+"("+html+")") + " asks: <b>which angle has " + map[string]string{"sin": "sine", "cos": "cosine", "tan": "tangent"}[rg.fn] + " equal to " + mathfmt.MathHTML(html) + "?</b> Many angles do (the functions repeat), so this " + glossary.Term("inverse_trig") + " only answers with an angle in its " + glossary.Term("trig_range") + ": " + rangeText + ".",
	}
	_, refHTML, _, _ := exactTrig(rg.fn, ref)
	switch {
	case value == 0 || math.Abs(math.Abs(value)-1) < 1e-9 && rg.fn != "tan":
		p.Steps = append(p.Steps, "This value sits right on an axis of the "+glossary.Term("unit_circle")+": "+mathfmt.MathHTML(rg.fn+" "+angleHTML(ans, inRadians)+" = "+html)+", and "+mathfmt.MathHTML(angleHTML(ans, inRadians))+" is inside the range.")
	default:
		p.Steps = append(p.Steps, "Ignore any minus sign first. Which basic angle gives "+mathfmt.MathHTML(strings.TrimPrefix(html, "−"))+"? "+mathfmt.MathHTML(rg.fn+" "+angleHTML(ref, inRadians)+" = "+refHTML)+". So the "+glossary.Term("reference_angle")+" is "+mathfmt.MathHTML(angleHTML(ref, inRadians))+".")
		switch {
		case value > 0:
			p.Steps = append(p.Steps, "The value is positive, so the answer is the first-quadrant angle itself: "+mathfmt.MathHTML(angleHTML(ans, inRadians))+".")
		case rg.fn == "cos":
			p.Steps = append(p.Steps, "The value is negative. arccos answers in the top half of the circle (0 to π), and cosine is negative on its left side, so go back from π: "+mathfmt.MathHTML(angleHTML(180, inRadians)+" − "+angleHTML(ref, inRadians)+" = "+angleHTML(ans, inRadians))+".")
		default:
			p.Steps = append(p.Steps, "The value is negative. "+rg.name+" answers in the right half of the circle, and there "+rg.fn+" is negative below the x-axis, so turn clockwise: the answer is the negative angle "+mathfmt.MathHTML(angleHTML(ans, inRadians))+".")
		}
	}
	fig := figures.RangeCircle{From: rg.from, To: rg.to, EndLabels: rg.ends, Angle: float64(ans), AngleLabel: angleLabel(ans, inRadians)}.SVG()
	if !inRadians {
		fig = figures.RangeCircle{From: rg.from, To: rg.to, EndLabels: [2]string{angleLabel(int(rg.from), false), angleLabel(int(rg.to), false)}, Angle: float64(ans), AngleLabel: angleLabel(ans, false)}.SVG()
	}
	p.Steps = append(p.Steps, "Check: "+mathfmt.MathHTML(rg.fn+"("+angleHTML(ans, inRadians)+") = "+html)+", and the angle is inside the range ✓"+
		figures.Figure(fig, "The thick orange arc is where "+rg.name+" is allowed to answer. The answer, "+angleLabel(ans, inRadians)+", is on it."))
	if inRadians {
		p.Kind = KindNumber
		p.Ans.Value = float64(ans) * math.Pi / 180
		p.Canonical, p.Display = radiansAnswerText(ans), mathfmt.MathHTML(angleHTML(ans, true))
		return p
	}
	return integerAnswer(p, ans)
}

func inverseTrigComposition(r *rand.Rand) Problem {
	triples := [][3]int{{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}}
	t := pickOne(r, triples...)
	a, b, c := t[0], t[1], t[2]
	if r.IntN(2) == 0 {
		a, b = b, a
	}
	// θ's triangle: opposite, adjacent, hypotenuse
	type form struct {
		inner, outer   string
		known          [2]int // the fraction inside
		opp, adj, hyp  int
		missing        string // which side has to be found
		ansN, ansD     int
		innerExplained string
	}
	forms := []form{
		{"cos", "sin", [2]int{a, c}, b, a, c, "opposite", b, c, ""},
		{"sin", "cos", [2]int{a, c}, a, b, c, "adjacent", b, c, ""},
		{"sin", "tan", [2]int{a, c}, a, b, c, "adjacent", a, b, ""},
		{"cos", "tan", [2]int{a, c}, b, a, c, "opposite", b, a, ""},
		{"tan", "sin", [2]int{a, b}, a, b, c, "hypotenuse", a, c, ""},
		{"tan", "cos", [2]int{a, b}, a, b, c, "hypotenuse", b, c, ""},
	}
	f := pickOne(r, forms...)
	useArc := r.IntN(2) == 0
	innerName := "arc" + f.inner
	if !useArc {
		innerName = f.inner + mathfmt.SuperscriptHTML("−1")
	}
	known := mathfmt.StackedFractionHTML(strconv.Itoa(f.known[0]), strconv.Itoa(f.known[1]))
	ratio := map[string]string{"sin": "opposite ÷ hypotenuse", "cos": "adjacent ÷ hypotenuse", "tan": "opposite ÷ adjacent"}
	sq := mathfmt.SuperscriptHTML("2")
	var p Problem
	p.Prompt = "Find the exact value of " + mathfmt.MathHTML(f.outer+"("+innerName+"("+known+"))") + "."
	p.Hint = "Exact form, e.g. 12/13."
	tri := figures.RightTriangle{Angle: "θ", NotToScale: true}
	given := figures.RightTriangle{Angle: "θ", NotToScale: true}
	set := func(rt *figures.RightTriangle, side string, val string) {
		switch side {
		case "opposite":
			rt.Opposite = val
		case "adjacent":
			rt.Adjacent = val
		default:
			rt.Hypotenuse = val
		}
	}
	sides := map[string]int{"opposite": f.opp, "adjacent": f.adj, "hypotenuse": f.hyp}
	for _, sd := range []string{"opposite", "adjacent", "hypotenuse"} {
		set(&tri, sd, strconv.Itoa(sides[sd]))
		if sd == f.missing {
			set(&given, sd, "?")
		} else {
			set(&given, sd, strconv.Itoa(sides[sd]))
		}
	}
	tri.Highlight = f.missing
	var findMissing string
	switch f.missing {
	case "hypotenuse":
		findMissing = mathfmt.MathHTML("hyp = " + mathfmt.SqrtHTML(strconv.Itoa(f.opp)+sq+" + "+strconv.Itoa(f.adj)+sq) + " = " + mathfmt.SqrtHTML(strconv.Itoa(f.opp*f.opp+f.adj*f.adj)) + " = " + strconv.Itoa(f.hyp))
	default:
		known1 := f.opp
		if f.missing == "opposite" {
			known1 = f.adj
		}
		findMissing = mathfmt.MathHTML(f.missing + " = " + mathfmt.SqrtHTML(strconv.Itoa(f.hyp)+sq+" − "+strconv.Itoa(known1)+sq) + " = " + mathfmt.SqrtHTML(strconv.Itoa(f.hyp*f.hyp-known1*known1)) + " = " + strconv.Itoa(sides[f.missing]))
	}
	ans := mathfmt.NewFrac(f.ansN, f.ansD)
	p.Steps = []string{
		"Work from the inside out. Call the inside angle θ: " + mathfmt.MathHTML("θ = "+innerName+"("+known+")") + ". That means " + mathfmt.MathHTML(f.inner+" θ = "+known) + ", and since the fraction is positive, θ is an acute angle (first quadrant).",
		f.inner + " is " + ratio[f.inner] + ", so draw a " + glossary.Term("right_triangle") + " with angle θ and those two sides: " + strconv.Itoa(f.known[0]) + " and " + strconv.Itoa(f.known[1]) + "." + figures.Figure(given.SVG(), ""),
		"Find the missing " + f.missing + " with the Pythagorean theorem: " + findMissing + ".",
		"Now read the outside function off the triangle: " + f.outer + " θ = " + ratio[f.outer] + " = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(strconv.Itoa(f.ansN), strconv.Itoa(f.ansD))) + "." + figures.Figure(tri.SVG(), "The whole triangle, with the side we found highlighted."),
		"So " + mathfmt.MathHTML(f.outer+"("+innerName+"("+known+")) = "+mathfmt.FractionHTML(ans)) + ". (Positive, as it should be in the first quadrant.)",
	}
	return fractionAnswer(p, ans, true)
}

// ================= Trig equations =================

// trigBasicSolutions lists the special angles in [0°, 360°) where fn equals
// value, in order.
func trigBasicSolutions(fn string, value float64) []int {
	var out []int
	for _, d := range figures.SpecialAngles {
		if _, _, v, ok := exactTrig(fn, d); ok && math.Abs(v-value) < 1e-9 {
			out = append(out, d)
		}
	}
	return out
}

// trigSolutionsStep explains where fn equals a value on the unit circle and
// lists the angles.
func trigSolutionsStep(fn string, valueText, valueHTML string, value float64, inRadians bool) (string, []int) {
	sols := trigBasicSolutions(fn, value)
	coord := map[string]string{"sin": "height (the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-coordinate)", "cos": "left-right position (the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-coordinate)", "tan": "slope of the radius"}[fn]
	list := func() string {
		var parts []string
		for _, d := range sols {
			parts = append(parts, mathfmt.MathHTML(angleHTML(d, inRadians)))
		}
		return strings.Join(parts, " and ")
	}
	step := "Where on the " + glossary.Term("unit_circle") + " is the " + coord + " equal to " + mathfmt.MathHTML(valueHTML) + "? "
	if value == 0 || (math.Abs(math.Abs(value)-1) < 1e-9 && fn != "tan") {
		return step + "That happens on an axis: at " + list() + ".", sols
	}
	ref := referenceAngleOf(sols[0])
	_, refHTML, _, _ := exactTrig(fn, ref)
	step += "First the basic angle: " + mathfmt.MathHTML(fn+" "+angleHTML(ref, inRadians)+" = "+refHTML) + ", so the " + glossary.Term("reference_angle") + " is " + mathfmt.MathHTML(angleHTML(ref, inRadians)) + ". "
	quads := map[string]map[bool]string{
		"sin": {true: "Sine is positive above the x-axis (Quadrants I and II)", false: "Sine is negative below the x-axis (Quadrants III and IV)"},
		"cos": {true: "Cosine is positive right of the y-axis (Quadrants I and IV)", false: "Cosine is negative left of the y-axis (Quadrants II and III)"},
		"tan": {true: "Tangent is positive in Quadrants I and III", false: "Tangent is negative in Quadrants II and IV"},
	}
	step += quads[fn][value > 0] + ", so the angles with that reference angle there are " + list() + "."
	return step, sols
}

// GenTrigEq makes trig equations to solve over one full turn: a sine or
// cosine equal to a special value, a tangent equation, a squared equation
// (±), and a factorable quadratic in sine or cosine.
func GenTrigEq(r *rand.Rand) Problem {
	inRadians := r.IntN(2) == 0
	var p Problem
	x := mathfmt.VarHTML("x")
	interval := "[0, 2π)"
	if !inRadians {
		interval = "[0°, 360°)"
	}
	var steps []string
	var all []int
	var fig string
	switch r.IntN(4) {
	case 0: // c·fn x + m = n
		fn := pickOne(r, "sin", "cos")
		vals := []int{0, 30, 45, 60, 90, 120, 135, 150, 180, 210, 225, 240, 270, 300, 315, 330}
		d := pickOne(r, vals...)
		vText, vHTML, value, _ := exactTrig(fn, d)
		var eq string
		var isolate string
		switch {
		case strings.Contains(vText, "sqrt"):
			root := mathfmt.SqrtHTML(map[bool]string{true: "3", false: "2"}[strings.Contains(vText, "3")])
			if value < 0 {
				eq = "2 " + fn + " " + x + " + " + root + " = 0"
				isolate = "Subtract " + mathfmt.MathHTML(root) + " from both sides: " + mathfmt.MathHTML("2 "+fn+" "+x+" = −"+root) + ". Divide by 2: " + mathfmt.MathHTML(fn+" "+x+" = "+vHTML) + "."
			} else {
				eq = "2 " + fn + " " + x + " − " + root + " = 0"
				isolate = "Add " + mathfmt.MathHTML(root) + " to both sides: " + mathfmt.MathHTML("2 "+fn+" "+x+" = "+root) + ". Divide by 2: " + mathfmt.MathHTML(fn+" "+x+" = "+vHTML) + "."
			}
		default:
			c := 2
			twoV := int(math.Round(2 * value)) // 2 × value is a whole number here
			if twoV%2 == 0 {
				c = randInt(r, 2, 4)
			}
			cv := c * twoV / 2
			m := randNonZero(r, -5, 5)
			lhs := strconv.Itoa(c) + " " + fn + " " + x + map[bool]string{true: " + ", false: " − "}[m > 0] + strconv.Itoa(mathfmt.AbsInt(m))
			eq = lhs + " = " + mathfmt.NumHTML(m+cv)
			isolate = map[bool]string{true: "Subtract ", false: "Add "}[m > 0] + strconv.Itoa(mathfmt.AbsInt(m)) + map[bool]string{true: " from", false: " to"}[m > 0] + " both sides: " + mathfmt.MathHTML(strconv.Itoa(c)+" "+fn+" "+x+" = "+mathfmt.NumHTML(cv)) +
				". Divide by " + strconv.Itoa(c) + ": " + mathfmt.MathHTML(fn+" "+x+" = "+vHTML) + "."
		}
		p.Prompt = "Solve " + mathfmt.MathHTML(eq) + " for " + mathfmt.MathHTML(x) + " in the interval " + mathfmt.MathHTML(interval) + "."
		steps = append(steps, "This is a "+glossary.Term("trig_equation")+". Treat "+mathfmt.MathHTML(fn+" "+x)+" like a single unknown and get it alone, just like solving "+mathfmt.MathHTML("2"+mathfmt.VarHTML("u")+" − 1 = 0")+". "+isolate)
		step, sols := trigSolutionsStep(fn, vText, vHTML, value, inRadians)
		steps = append(steps, step)
		all = sols
		fig = trigSolutionsFigure(fn, []float64{value}, []string{plainTrigText(vText)}, sols, inRadians)
	case 1: // tangent
		d := pickOne(r, 0, 30, 45, 60, 120, 135, 150)
		vText, vHTML, value, _ := exactTrig("tan", d)
		var eq, isolate string
		switch vText {
		case "0":
			eq = "3 tan " + x + " = 0"
			isolate = "Divide both sides by 3: " + mathfmt.MathHTML("tan "+x+" = 0") + "."
		case "1", "-1":
			eq = "tan " + x + map[bool]string{true: " − 1", false: " + 1"}[value > 0] + " = 0"
			isolate = map[bool]string{true: "Add", false: "Subtract"}[value > 0] + " 1 " + map[bool]string{true: "to", false: "from"}[value > 0] + " both sides: " + mathfmt.MathHTML("tan "+x+" = "+vHTML) + "."
		case "sqrt(3)", "-sqrt(3)":
			eq = "tan " + x + map[bool]string{true: " − ", false: " + "}[value > 0] + mathfmt.SqrtHTML("3") + " = 0"
			isolate = "Move the " + mathfmt.MathHTML(mathfmt.SqrtHTML("3")) + " across: " + mathfmt.MathHTML("tan "+x+" = "+vHTML) + "."
		default: // ±√3/3
			eq = "3 tan " + x + map[bool]string{true: " − ", false: " + "}[value > 0] + mathfmt.SqrtHTML("3") + " = 0"
			isolate = "Move the " + mathfmt.MathHTML(mathfmt.SqrtHTML("3")) + " across and divide by 3: " + mathfmt.MathHTML("tan "+x+" = "+vHTML) + "."
		}
		p.Prompt = "Solve " + mathfmt.MathHTML(eq) + " for " + mathfmt.MathHTML(x) + " in the interval " + mathfmt.MathHTML(interval) + "."
		steps = append(steps, "Get "+mathfmt.MathHTML("tan "+x)+" alone. "+isolate)
		step, sols := trigSolutionsStep("tan", vText, vHTML, value, inRadians)
		steps = append(steps, step, "Tangent repeats every half turn ("+mathfmt.MathHTML(angleHTML(180, inRadians))+"), so the two answers are exactly "+mathfmt.MathHTML(angleHTML(180, inRadians))+" apart, on opposite ends of the same line through the center.")
		all = sols
		fig = trigSolutionsFigure("tan", nil, nil, sols, inRadians)
	case 2: // k·fn² x = m  →  fn x = ±√(m/k)
		type sqForm struct {
			fn       string
			eq       string
			isolate  string
			pos      int // a first-quadrant angle where fn has the positive value
			needsTwo bool
		}
		sq := mathfmt.SuperscriptHTML("2")
		fn := pickOne(r, "sin", "cos")
		forms := []sqForm{
			{fn, "4 " + fn + sq + " " + x + " − 1 = 0", "Add 1 and divide by 4: " + mathfmt.MathHTML(fn+sq+" "+x+" = "+mathfmt.StackedFractionHTML("1", "4")) + ".", 30, true},
			{fn, "2 " + fn + sq + " " + x + " − 1 = 0", "Add 1 and divide by 2: " + mathfmt.MathHTML(fn+sq+" "+x+" = "+mathfmt.StackedFractionHTML("1", "2")) + ".", 45, true},
			{fn, "4 " + fn + sq + " " + x + " = 3", "Divide by 4: " + mathfmt.MathHTML(fn+sq+" "+x+" = "+mathfmt.StackedFractionHTML("3", "4")) + ".", 60, true},
		}
		if fn == "cos" {
			forms[0].pos, forms[2].pos = 60, 30
		}
		f := pickOne(r, forms...)
		pText, pHTML, pv, _ := exactTrig(fn, f.pos)
		p.Prompt = "Solve " + mathfmt.MathHTML(f.eq) + " for " + mathfmt.MathHTML(x) + " in the interval " + mathfmt.MathHTML(interval) + "."
		steps = append(steps,
			mathfmt.MathHTML(fn+sq+" "+x)+" means "+mathfmt.MathHTML("("+fn+" "+x+")"+sq)+". Get it alone. "+f.isolate,
			"Take the "+glossary.Term("square_root")+" of both sides, and remember <b>both</b> signs (a negative number squared is positive too): "+mathfmt.MathHTML(fn+" "+x+" = "+pHTML)+" or "+mathfmt.MathHTML(fn+" "+x+" = −"+pHTML)+".",
		)
		s1, sols1 := trigSolutionsStep(fn, pText, pHTML, pv, inRadians)
		s2, sols2 := trigSolutionsStep(fn, "-"+pText, "−"+pHTML, -pv, inRadians)
		steps = append(steps, "Positive case: "+s1, "Negative case: "+s2)
		all = append(append([]int{}, sols1...), sols2...)
		fig = trigSolutionsFigure(fn, []float64{pv, -pv}, []string{plainTrigText(pText), "−" + plainTrigText(pText)}, all, inRadians)
	default: // factorable quadratic in sin or cos
		type quadForm struct {
			fn, eq, factored string
			values           []int // angles whose fn values are the two roots (one angle per root)
		}
		sq := mathfmt.SuperscriptHTML("2")
		forms := []quadForm{
			{"sin", "2 sin" + sq + " " + x + " − sin " + x + " = 0", "sin " + x + " (2 sin " + x + " − 1) = 0", []int{0, 30}},
			{"cos", "2 cos" + sq + " " + x + " − cos " + x + " = 0", "cos " + x + " (2 cos " + x + " − 1) = 0", []int{90, 60}},
			{"cos", "2 cos" + sq + " " + x + " + cos " + x + " − 1 = 0", "(2 cos " + x + " − 1)(cos " + x + " + 1) = 0", []int{60, 180}},
			{"sin", "2 sin" + sq + " " + x + " + 3 sin " + x + " + 1 = 0", "(2 sin " + x + " + 1)(sin " + x + " + 1) = 0", []int{210, 270}},
			{"sin", "2 sin" + sq + " " + x + " − 3 sin " + x + " + 1 = 0", "(2 sin " + x + " − 1)(sin " + x + " − 1) = 0", []int{30, 90}},
		}
		f := pickOne(r, forms...)
		p.Prompt = "Solve " + mathfmt.MathHTML(f.eq) + " for " + mathfmt.MathHTML(x) + " in the interval " + mathfmt.MathHTML(interval) + "."
		u := mathfmt.VarHTML("u")
		uEq := strings.ReplaceAll(strings.ReplaceAll(f.eq, f.fn+sq+" "+x, u+sq), f.fn+" "+x, u)
		uFact := strings.ReplaceAll(f.factored, f.fn+" "+x, u)
		steps = append(steps,
			"This is a "+glossary.Term("quadratic")+" in disguise. Let "+mathfmt.MathHTML(u+" = "+f.fn+" "+x)+": the equation becomes "+mathfmt.MathHTML(uEq)+".",
			"Factor it: "+mathfmt.MathHTML(uFact)+", so back in terms of "+mathfmt.MathHTML(x)+": "+mathfmt.MathHTML(f.factored)+".",
		)
		var levels []float64
		var labels []string
		for i, d := range f.values {
			vText, vHTML, value, _ := exactTrig(f.fn, d)
			s, sols := trigSolutionsStep(f.fn, vText, vHTML, value, inRadians)
			steps = append(steps, fmt.Sprintf("By the %s, one factor must be 0. Factor %d gives %s. ", glossary.Term("zero_product"), i+1, mathfmt.MathHTML(f.fn+" "+x+" = "+vHTML))+s)
			all = append(all, sols...)
			levels = append(levels, value)
			labels = append(labels, plainTrigText(vText))
		}
		fig = trigSolutionsFigure(f.fn, levels, labels, all, inRadians)
	}
	sort.Ints(all)
	var canon, disp []string
	var vals []float64
	for _, d := range all {
		vals = append(vals, float64(d)*math.Pi/180)
		if inRadians {
			canon = append(canon, radiansAnswerText(d))
		} else {
			canon = append(canon, strconv.Itoa(d))
			vals[len(vals)-1] = float64(d)
		}
		disp = append(disp, angleHTML(d, inRadians))
	}
	steps = append(steps, "All the solutions in "+mathfmt.MathHTML(interval)+" (one full turn, starting at 0 and stopping just before a full circle): "+mathfmt.MathHTML(strings.Join(disp, ", "))+"."+fig)
	p.Steps = steps
	p.Kind = KindList
	p.Ans.Values = vals
	p.Canonical = strings.Join(canon, ", ")
	p.Display = mathfmt.MathHTML(strings.Join(disp, ", "))
	if inRadians {
		p.Hint = "Separate answers with commas and type pi for π, e.g. pi/6, 5pi/6."
	} else {
		p.Hint = "Type the angles in degrees separated by commas, e.g. 30, 150 (no ° sign needed)."
	}
	return p
}

// trigSolutionsFigure shows the solutions on the unit circle, with dashed
// lines at the target heights (sine) or across-positions (cosine).
func trigSolutionsFigure(fn string, levels []float64, levelText []string, sols []int, inRadians bool) string {
	var labels []string
	for _, d := range sols {
		labels = append(labels, angleLabel(d, inRadians))
	}
	c := figures.TrigSolutionCircle{Angles: sols, Labels: labels}
	caption := "Each solution is a point on the unit circle."
	switch fn {
	case "sin":
		c.Line, c.Levels = "y", levels
		for _, t := range levelText {
			c.LevelLabels = append(c.LevelLabels, "y = "+t)
		}
		caption = "Sine is the height. The dashed line marks the height we want; it meets the circle at the solutions."
	case "cos":
		c.Line, c.Levels = "x", levels
		for _, t := range levelText {
			c.LevelLabels = append(c.LevelLabels, "x = "+t)
		}
		caption = "Cosine is the left-right position. The dashed line marks the position we want; it meets the circle at the solutions."
	default:
		caption = "The two solutions point in exactly opposite directions: the same line through the center, half a turn apart."
	}
	return figures.Figure(c.SVG(), caption)
}
