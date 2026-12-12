package glossary

// Words for trig graphs, inverse trig, trig equations and the laws of sines
// and cosines.

import "github.com/BosBJJ/infinitutor/internal/mathfmt"

func init() {
	x, y := mathfmt.VarHTML("x"), mathfmt.VarHTML("y")
	words := map[string]Entry{
		"trig_amplitude":    {"amplitude", "How far a sine or cosine wave rises above (and dips below) its middle line. In " + y + " = 3 sin " + x + " the wave goes from −3 up to 3, so the amplitude is 3. It's always a positive distance."},
		"trig_period":       {"period", "How long a repeating graph takes to do one full cycle before it starts over. " + y + " = sin " + x + " repeats every 2π, so its period is 2π. In " + y + " = sin(" + mathfmt.VarHTML("b") + x + ") the period is 2π ÷ " + mathfmt.VarHTML("b") + "."},
		"trig_midline":      {"midline", "The horizontal line halfway between a wave's highest and lowest points. In " + y + " = sin " + x + " + 2 the wave rocks around " + y + " = 2, so that is the midline."},
		"trig_phase_shift":  {"phase shift", "How far a sine or cosine graph is slid left or right. " + y + " = sin(" + x + " − π/4) is the graph of sin " + x + " moved π/4 to the right."},
		"trig_cycle":        {"cycle", "One complete up-and-down pattern of a wave, from a starting point until it is back at the same height going the same way."},
		"inverse_trig":      {"inverse trig function", "A function that works backwards from a trig value to an angle. arcsin(1/2) (also written sin" + mathfmt.SuperscriptHTML("−1") + "(1/2)) asks “which angle has sine 1/2?”, and answers π/6. The −1 is a label, not an exponent."},
		"trig_range":        {"range (of an inverse trig function)", "The set of angles an inverse trig function is allowed to answer with, so it gives just one answer. arcsin and arctan answer between −π/2 and π/2 (the right half of the circle); arccos answers between 0 and π (the top half)."},
		"trig_equation":     {"trig equation", "An equation with sin, cos or tan of the unknown, such as 2 sin " + x + " − 1 = 0. Because the functions repeat, it usually has more than one solution in a full turn."},
		"oblique_triangle":  {"oblique triangle", "A triangle with no right angle. The laws of sines and cosines work for these, where SOH-CAH-TOA does not."},
		"law_of_sines":      {"law of sines", "In any triangle, each side divided by the sine of the angle across from it gives the same number: " + mathfmt.StackedFractionHTML(mathfmt.VarHTML("a"), "sin "+mathfmt.VarHTML("A")) + " = " + mathfmt.StackedFractionHTML(mathfmt.VarHTML("b"), "sin "+mathfmt.VarHTML("B")) + " = " + mathfmt.StackedFractionHTML(mathfmt.VarHTML("c"), "sin "+mathfmt.VarHTML("C")) + ". Use it when you know an angle and the side across from it."},
		"law_of_cosines":    {"law of cosines", mathfmt.VarHTML("c") + "² = " + mathfmt.VarHTML("a") + "² + " + mathfmt.VarHTML("b") + "² − 2" + mathfmt.VarHTML("a") + mathfmt.VarHTML("b") + " cos " + mathfmt.VarHTML("C") + ". The Pythagorean theorem with a correction for angles that aren't 90°. Use it when you know two sides and the angle between them, or all three sides."},
		"included_angle":    {"included angle", "The angle between two given sides, where they meet. In triangle ABC, the angle included between sides " + mathfmt.VarHTML("a") + " and " + mathfmt.VarHTML("b") + " is " + mathfmt.VarHTML("C") + "."},
		"trig_ambiguous":    {"ambiguous case (SSA)", "When you know two sides and an angle that is not between them, there might be no triangle, one triangle, or two different triangles that fit. The missing angle could be acute or its obtuse partner (180° minus it)."},
		"opposite_angle":    {"opposite angle", "In a triangle, the angle directly across from a side. Side " + mathfmt.VarHTML("a") + " is across from angle " + mathfmt.VarHTML("A") + "; that's why they share a letter."},
		"supplementary_ang": {"supplementary angles", "Two angles that add to 180°. sin 30° = sin 150° because 30° and 150° are supplementary."},
	}
	for k, e := range words {
		if _, dup := Entries[k]; dup {
			panic("duplicate glossary key " + k)
		}
		Entries[k] = e
	}
}
