package rules

import (
	"math/rand"
	"testing"
	"unicode"

	"github.com/bwmarrin/discordgo"
	"github.com/zaptross/countula/internal/database"
	"github.com/zaptross/countula/internal/emoji"
)

func TestInvisibleInkRule_RegistrationAndMetadata(t *testing.T) {
	if InvisibleInk.Id() != InvisibleInkRuleId {
		t.Fatalf("expected ID %d, got %d", InvisibleInkRuleId, InvisibleInk.Id())
	}
	if InvisibleInk.Name() != "Invisible Ink" {
		t.Fatalf("expected name %q, got %q", "Invisible Ink", InvisibleInk.Name())
	}
	if InvisibleInk.Type() != ValidateType {
		t.Fatalf("expected type %q, got %q", ValidateType, InvisibleInk.Type())
	}
	if InvisibleInk.Weight() != InvisibleInkRuleWeight {
		t.Fatalf("expected weight %d, got %d", InvisibleInkRuleWeight, InvisibleInk.Weight())
	}

	updated := InvisibleInk.WithWeight(42)
	if updated.Weight() != 42 {
		t.Fatalf("expected updated weight 42, got %d", updated.Weight())
	}

	if got := GetRuleByID(InvisibleInkRuleId); got == nil || got.Id() != InvisibleInkRuleId {
		t.Fatalf("expected InvisibleInk to be registered in AllRules")
	}

	if !InvisibleInk.Validate(nil, database.Turn{}, discordgo.Message{}, 1) {
		t.Fatalf("expected Validate to return true")
	}

	fc := &FailureContext{Emoji: emoji.CROSS}
	if InvisibleInk.OnFailure(fc) != fc {
		t.Fatalf("expected OnFailure to return unchanged FailureContext")
	}
}

func TestInvisibleInkRule_OverrideSuccessEmoji(t *testing.T) {
	if got := OverrideSuccessEmoji(InvisibleInkRuleId); got != "" {
		t.Fatalf("expected empty success emoji for InvisibleInkRuleId, got %q", got)
	}
	if got := OverrideSuccessEmoji(KeepyUppiesRuleId); got != emoji.BALLOON {
		t.Fatalf("expected balloon emoji for KeepyUppiesRuleId, got %q", got)
	}
	if got := OverrideSuccessEmoji(TakeTurnsRuleId); got != emoji.CHECK {
		t.Fatalf("expected check emoji for TakeTurnsRuleId, got %q", got)
	}
}

func TestSpillInvisibleInk(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	got := spillInvisibleInk(invisibleInkDescription, rng)

	origRunes := []rune(invisibleInkDescription)
	gotRunes := []rune(got)
	if len(gotRunes) != len(origRunes) {
		t.Fatalf("expected rune length %d, got %d", len(origRunes), len(gotRunes))
	}

	replaced := 0
	visibleNonSpace := 0
	for i, orig := range origRunes {
		g := gotRunes[i]
		if unicode.IsSpace(orig) {
			if g != orig {
				t.Fatalf("expected whitespace at %d to be preserved, got %q", i, g)
			}
			continue
		}
		if g == ' ' {
			replaced++
		} else if g == orig {
			visibleNonSpace++
		} else {
			t.Fatalf("unexpected character at %d: want %q or space, got %q", i, orig, g)
		}
	}

	if replaced == 0 {
		t.Fatalf("expected some characters to be replaced with spaces")
	}
	if visibleNonSpace == 0 {
		t.Fatalf("expected some characters to remain visible")
	}

	// Edge cases
	if got := spillInvisibleInk("", rng); got != "" {
		t.Fatalf("expected empty string unchanged, got %q", got)
	}
	if got := spillInvisibleInk("   \t\n ", rng); got != "   \t\n " {
		t.Fatalf("expected whitespace-only string unchanged, got %q", got)
	}
	if got := spillInvisibleInk("a", rng); got != " " {
		t.Fatalf("expected single char replaced with space, got %q", got)
	}
}

func TestInvisibleInkRule_DescriptionRandomizesEachCall(t *testing.T) {
	seen := make(map[string]struct{})
	for i := 0; i < 10; i++ {
		desc := InvisibleInk.Description()
		if len([]rune(desc)) != len([]rune(invisibleInkDescription)) {
			t.Fatalf("unexpected description length: %d", len([]rune(desc)))
		}
		if desc == invisibleInkDescription {
			t.Fatalf("expected description to have invisible ink spills")
		}
		seen[desc] = struct{}{}
	}
	if len(seen) < 2 {
		t.Fatalf("expected multiple distinct descriptions across calls, got %d", len(seen))
	}
}

func TestValidateRuleDefaultWeightsSumTo100(t *testing.T) {
	total := 0
	for _, r := range ValidateRules {
		total += r.Weight()
	}
	if total != 100 {
		t.Fatalf("expected ValidateRules default weights to sum to 100, got %d", total)
	}
}
