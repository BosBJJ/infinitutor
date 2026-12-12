package glossary

// Words for the sequences and conic sections topics.

import "github.com/BosBJJ/infinitutor/internal/mathfmt"

func init() {
	sub := func(s string) string { return "<sub>" + s + "</sub>" }
	an, a1 := mathfmt.VarHTML("a")+sub(mathfmt.VarHTML("n")), mathfmt.VarHTML("a")+sub("1")
	words := map[string]Entry{
		"sequence":             {"sequence", "A list of numbers in a set order, such as 3, 7, 11, 15, …. The “…” means the list keeps going by the same rule."},
		"seq_term":             {"term (of a sequence)", "One number in a sequence. The 1st term is written " + a1 + ", the 2nd " + mathfmt.VarHTML("a") + sub("2") + ", and the " + mathfmt.VarHTML("n") + "th term " + an + ". In 3, 7, 11, …, " + a1 + " = 3 and " + mathfmt.VarHTML("a") + sub("3") + " = 11."},
		"arithmetic_sequence":  {"arithmetic sequence", "A sequence where you add the same number every time to get the next term: 3, 7, 11, 15, … adds 4 each time. Its dots on a graph lie on a straight line."},
		"common_difference":    {"common difference", "In an arithmetic sequence, the amount added each time, written " + mathfmt.VarHTML("d") + ". Find it by subtracting any term from the next one: in 3, 7, 11, …, " + mathfmt.VarHTML("d") + " = 7 − 3 = 4. It is negative if the terms go down."},
		"geometric_sequence":   {"geometric sequence", "A sequence where you multiply by the same number every time to get the next term: 3, 6, 12, 24, … multiplies by 2 each time. Its dots curve upward (or shrink toward 0)."},
		"common_ratio":         {"common ratio", "In a geometric sequence, the number you multiply by each time, written " + mathfmt.VarHTML("r") + ". Find it by dividing any term by the one before: in 3, 6, 12, …, " + mathfmt.VarHTML("r") + " = 6 ÷ 3 = 2."},
		"seq_sum":              {"sum of a sequence (series)", "What you get by adding up terms of a sequence. The sum of the first 4 terms of 3, 7, 11, 15, … is 3 + 7 + 11 + 15 = 36. It is written " + mathfmt.VarHTML("S") + sub(mathfmt.VarHTML("n")) + " for the first " + mathfmt.VarHTML("n") + " terms."},
		"infinite_sum":         {"infinite geometric sum", "Adding all the terms of a geometric sequence forever. It only gives a number when the terms shrink, meaning the ratio is between −1 and 1. Then 1 + ½ + ¼ + ⅛ + … gets closer and closer to 2, so the sum is 2."},
		"circle":               {"circle", "All the points that are the same distance (the radius) from one point (the center)."},
		"circle_radius":        {"radius", "The distance from the center of a circle to any point on it. A circle with radius 3 reaches 3 units left, right, up and down from its center."},
		"circle_standard_form": {"standard form of a circle", "(" + mathfmt.VarHTML("x") + " − " + mathfmt.VarHTML("h") + ")² + (" + mathfmt.VarHTML("y") + " − " + mathfmt.VarHTML("k") + ")² = " + mathfmt.VarHTML("r") + "². The center is (" + mathfmt.VarHTML("h") + ", " + mathfmt.VarHTML("k") + ") and the radius is " + mathfmt.VarHTML("r") + ". It comes from the distance formula: every point (" + mathfmt.VarHTML("x") + ", " + mathfmt.VarHTML("y") + ") is " + mathfmt.VarHTML("r") + " away from the center."},
		"complete_square":      {"completing the square", "Adding the right number to " + mathfmt.VarHTML("x") + "² + " + mathfmt.VarHTML("b") + mathfmt.VarHTML("x") + " so it becomes a perfect square. The number is (half of " + mathfmt.VarHTML("b") + ")². For " + mathfmt.VarHTML("x") + "² + 6" + mathfmt.VarHTML("x") + ", add 3² = 9: " + mathfmt.VarHTML("x") + "² + 6" + mathfmt.VarHTML("x") + " + 9 = (" + mathfmt.VarHTML("x") + " + 3)²."},
		"conic_section":        {"conic section", "One of the four curves you get by slicing a cone with a flat plane: a circle, an ellipse, a parabola or a hyperbola. Their equations have " + mathfmt.VarHTML("x") + "², " + mathfmt.VarHTML("y") + "², or both."},
		"conic_ellipse":        {"ellipse", "A stretched circle, like an oval. In standard form, (" + mathfmt.VarHTML("x") + " − " + mathfmt.VarHTML("h") + ")²/" + mathfmt.VarHTML("a") + "² + (" + mathfmt.VarHTML("y") + " − " + mathfmt.VarHTML("k") + ")²/" + mathfmt.VarHTML("b") + "² = 1: its center is (" + mathfmt.VarHTML("h") + ", " + mathfmt.VarHTML("k") + "), and it reaches " + mathfmt.VarHTML("a") + " units left and right and " + mathfmt.VarHTML("b") + " units up and down."},
		"conic_hyperbola":      {"hyperbola", "A curve with two separate, mirror-image branches that open away from each other. Its equation has " + mathfmt.VarHTML("x") + "² and " + mathfmt.VarHTML("y") + "² with opposite signs, such as " + mathfmt.VarHTML("x") + "²/9 − " + mathfmt.VarHTML("y") + "²/4 = 1."},
		"major_axis":           {"major axis", "The longest line across an ellipse, through its center. Its length is twice the bigger of " + mathfmt.VarHTML("a") + " and " + mathfmt.VarHTML("b") + ". The shortest line across is the minor axis."},
	}
	for k, e := range words {
		if _, dup := Entries[k]; dup {
			panic("duplicate glossary term " + k)
		}
		Entries[k] = e
	}
}
