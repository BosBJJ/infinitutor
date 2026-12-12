package lessons

// Search text for the dashboard's topic search box.

import (
	"html"
	"regexp"
	"strings"
	"sync"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/glossary"
)

var (
	searchTextOnce  sync.Once
	searchTexts     map[string]string
	searchNameTexts map[string]string
	htmlTag         = regexp.MustCompile(`<[^>]*>`)
	notWordChars    = regexp.MustCompile(`[^a-z0-9²³]+`)
)

// searchAliases adds the other ways a student might type a word: "sqrt" for a
// square root, "log" for a logarithm, and so on. Keys are matched against
// the topic's text; values are appended when a key is found.
var searchAliases = map[string]string{
	"√":           "square root sqrt radical",
	"square root": "sqrt radical",
	"radical":     "square root sqrt",
	"logarithm":   "log logs",
	"exponent":    "power powers",
	"π":           "pi",
	"²":           "squared square",
	"trig":        "trigonometry sine cosine tangent sin cos tan",
	"sine":        "sin trig",
	"cosine":      "cos trig",
	"tangent":     "tan trig",
	"inequalit":   "inequality inequalities",
	"fraction":    "fractions",
	"parabola":    "quadratic graph",
	"quadratic":   "parabola",
	"asymptote":   "asymptotes",
	"percent":     "%",
}

// SearchText is a topic's searchable text, lower case: its name, its area, the
// words in its "Words to know" box with common aliases (such as "sqrt" for
// square roots), and its key idea with the HTML removed.
func SearchText(topicID string) string {
	searchTextOnce.Do(buildSearchTexts)
	return searchTexts[topicID]
}

// SearchNameText is just the topic's name with its aliases, lower case. The
// dashboard lists topics whose name matches a search first, and tucks the
// ones that only use the term (in their key words or idea) behind a toggle.
func SearchNameText(topicID string) string {
	searchTextOnce.Do(buildSearchTexts)
	return searchNameTexts[topicID]
}

// withAliases lower-cases text and appends the aliases of words it contains.
func withAliases(text string) string {
	text = strings.ToLower(text)
	for key, more := range searchAliases {
		if strings.Contains(text, key) {
			text += " " + more
		}
	}
	return text
}

// searchWords keeps only letters, digits and ² ³, one space between words.
func searchWords(text string) string {
	return strings.Join(strings.Fields(notWordChars.ReplaceAllString(text, " ")), " ")
}

func buildSearchTexts() {
	searchTexts, searchNameTexts = map[string]string{}, map[string]string{}
	for _, t := range catalog.Topics {
		searchNameTexts[t.ID] = searchWords(withAliases(t.Name))
		lesson := ByTopic[t.ID]
		core := []string{t.Name}
		for _, k := range lesson.Words {
			core = append(core, glossary.Entries[k].Term)
		}
		// aliases come from the name and key words only, so a stray √ in an
		// example, or an area called "Exponents & Radicals", doesn't make a
		// lesson show up for "square root"
		text := withAliases(strings.Join(core, " "))
		text += " " + strings.ToLower(catalog.AreaByID[t.Area].Name)
		text += " " + strings.ToLower(html.UnescapeString(htmlTag.ReplaceAllString(lesson.Idea, " ")))
		searchTexts[t.ID] = searchWords(text)
	}
}
