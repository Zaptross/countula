package rules

import "github.com/zaptross/countula/internal/emoji"

const (
	// Order matters here
	IncrementRule1Id     = 1 << iota
	IncrementRule2Id     = 1 << iota
	IncrementRule3Id     = 1 << iota
	IncrementRule7Id     = 1 << iota
	TakeTurnsRuleId      = 1 << iota
	GuessNormallyRuleId  = 1 << iota
	NoValidateRuleId     = 1 << iota
	FibonacciRuleId      = 1 << iota
	RomanNumeralRuleId   = 1 << iota
	JeopardyRuleId       = 1 << iota
	GoodyTwoShoesRuleId  = 1 << iota
	KeepyUppiesRuleId    = 1 << iota
	CountOfTheHillRuleId = 1 << iota
	// Deprecated: maths rule id is kept for historical reasons only
	MathsRuleId           = 1 << iota
	GoodyThreeShoesRuleId = 1 << iota
	DoublingSeasonRuleId  = 1 << iota
	InvisibleInkRuleId    = 1 << iota
	// Add new rules above this line only
)

// Default Rule Weights
const (
	// Pre-Validate Rules
	GuessNormallyRuleWeight = 54
	RomanNumeralRuleWeight  = 28
	JeopardyRuleWeight      = 10
	// Deprecated: maths rule weight is kept for historical reasons only
	MathsRuleWeight = 0

	// Count Rules
	IncrementRule1Weight      = 16
	IncrementRule2Weight      = 20
	IncrementRule3Weight      = 20
	IncrementRule7Weight      = 12
	FibonacciRuleWeight       = 6
	GoodyTwoShoesRuleWeight   = 7
	GoodyThreeShoesRuleWeight = 3
	CountOfTheHillRuleWeight  = 10
	DoublingSeasonRuleWeight  = 6

	// Validate Rules
	NoValidateRuleWeight   = 25
	TakeTurnsRuleWeight    = 50
	KeepyUppiesRuleWeight  = 15
	InvisibleInkRuleWeight = 10
)

func OverrideSuccessEmoji(ruleId int) string {
	switch ruleId {
	case KeepyUppiesRuleId:
		return emoji.BALLOON
	case InvisibleInkRuleId:
		return ""
	}
	return emoji.CHECK
}

func OverrideRuleSelections(rules int) int {
	switch true {
	case rules&(TakeTurnsRuleId|CountOfTheHillRuleId) == TakeTurnsRuleId|CountOfTheHillRuleId:
		// Replace Take Turns with NoValidate while Count of the Hill is active,
		// because Count of the Hill has custom behavior for taking turns.
		return rules ^ (TakeTurnsRuleId | NoValidateRuleId)
	}
	return rules
}
