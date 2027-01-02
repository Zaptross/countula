package rules

import (
	"math/rand"
	"unicode"

	"github.com/bwmarrin/discordgo"
	"github.com/zaptross/countula/internal/database"
	"gorm.io/gorm"
)

const (
	invisibleInkDescription = "I seem to have spilled invisible ink on my green checkmarks! Correct counts will no longer receive a green checkmark reaction, so keep track carefully."
	invisibleInkSpillChance = 0.25
)

type InvisibleInkRule struct {
	RuleWeight
	id       int
	ruleType string
}

func (iir InvisibleInkRule) Id() int {
	return iir.id
}
func (iir InvisibleInkRule) Name() string {
	return "Invisible Ink"
}
func (iir InvisibleInkRule) Description() string {
	return spillInvisibleInk(invisibleInkDescription, nil)
}
func (iir InvisibleInkRule) Weight() int {
	return iir.Current
}
func (iir InvisibleInkRule) WithWeight(weight int) Rule {
	return InvisibleInkRule{
		id:         iir.id,
		ruleType:   iir.ruleType,
		RuleWeight: SetupWeight(weight),
	}
}
func (iir InvisibleInkRule) Type() string {
	return iir.ruleType
}
func (iir InvisibleInkRule) OnNewGame(_ *gorm.DB, _ *discordgo.Session, _ database.Turn, _ string) {}
func (iir InvisibleInkRule) OnFailure(fc *FailureContext) *FailureContext {
	return fc
}

func (iir InvisibleInkRule) Validate(_ *gorm.DB, _ database.Turn, _ discordgo.Message, _ int) bool {
	return true
}

func spillInvisibleInk(text string, rng *rand.Rand) string {
	runes := []rune(text)
	nonSpaceIndices := make([]int, 0, len(runes))
	for i, r := range runes {
		if !unicode.IsSpace(r) {
			nonSpaceIndices = append(nonSpaceIndices, i)
		}
	}

	if len(nonSpaceIndices) == 0 {
		return text
	}

	randFloat := rand.Float64
	randIntn := rand.Intn
	if rng != nil {
		randFloat = rng.Float64
		randIntn = rng.Intn
	}

	replaced := 0
	for _, idx := range nonSpaceIndices {
		if randFloat() < invisibleInkSpillChance {
			runes[idx] = ' '
			replaced++
		}
	}

	if replaced == 0 {
		runes[nonSpaceIndices[randIntn(len(nonSpaceIndices))]] = ' '
	} else if replaced == len(nonSpaceIndices) && len(nonSpaceIndices) > 1 {
		restoreIdx := nonSpaceIndices[randIntn(len(nonSpaceIndices))]
		runes[restoreIdx] = []rune(text)[restoreIdx]
	}

	return string(runes)
}

var (
	InvisibleInk = (func() ValidateRule {
		iir := InvisibleInkRule{
			id:         InvisibleInkRuleId,
			RuleWeight: SetupWeight(InvisibleInkRuleWeight),
			ruleType:   ValidateType,
		}

		registerRule(iir)

		return iir
	})()
)
