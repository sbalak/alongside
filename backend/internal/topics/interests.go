package topics

import "strings"

// curatedInterestWorlds maps normalized interest labels (from the client spark list)
// onto a learning world so Today can prefer that child's worlds without brittle
// substring matches against world slugs like "human".
var curatedInterestWorlds = map[string]string{
	"human body":        "the-human-world",
	"movement & sports": "the-human-world",
	"cooking":           "the-human-world",
	"trains & vehicles": "the-world-of-machines",
	"trains":            "the-world-of-machines",
	"inventions":        "the-world-of-machines",
	"robots & code":     "the-world-of-machines",
	"stories & myths":   "the-world-of-stories-and-history",
	"history":           "the-world-of-stories-and-history",
	"drawing & craft":   "the-world-of-stories-and-history",
	"music & sound":     "the-world-of-stories-and-history",
	"puzzles & numbers": "the-world-of-numbers",
	"space & stars":     "the-world-around-us",
	"animals":           "the-world-around-us",
	"dinosaurs":         "the-world-around-us",
	"weather & sky":     "the-world-around-us",
	"oceans":            "the-world-around-us",
	"plants & gardens":  "the-world-around-us",
	"maps & places":     "the-human-society",
}

func interestWorldSet(interests []string) map[string]bool {
	out := map[string]bool{}
	for _, name := range interests {
		key := strings.ToLower(strings.TrimSpace(name))
		if world, ok := curatedInterestWorlds[key]; ok {
			out[world] = true
		}
	}
	return out
}

func interestTokens(interests []string) []string {
	tokens := make([]string, 0, len(interests)*2)
	for _, interest := range interests {
		for _, part := range strings.FieldsFunc(strings.ToLower(interest), func(r rune) bool {
			return r == ' ' || r == '&' || r == ',' || r == '-' || r == '/'
		}) {
			if len(part) >= 3 && part != "and" && part != "the" {
				tokens = append(tokens, part)
			}
		}
	}
	return tokens
}

// textMatchesInterest checks title/subject/summary only — never the learning-world slug,
// so "Human body" does not boost every the-human-* topic.
func textMatchesInterest(topic Topic, interests []string) bool {
	tokens := interestTokens(interests)
	if len(tokens) == 0 {
		return false
	}
	haystack := strings.ToLower(topic.Title + " " + topic.Subject + " " + topic.Summary)
	for _, tok := range tokens {
		if strings.Contains(haystack, tok) {
			return true
		}
	}
	return false
}
