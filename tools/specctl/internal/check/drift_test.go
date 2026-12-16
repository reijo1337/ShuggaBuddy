package check

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gmtantsevov/shuggabuddy/tools/specctl/internal/spec"
)

func driftCaps() []spec.Capability {
	return []spec.Capability{{Name: photoCapNm, Owns: []string{photoPkg}}}
}

func TestDrift_CodeWithoutDelta(t *testing.T) {
	t.Parallel()

	got := Drift(driftCaps(), DriftInput{Changed: []string{photoPkg + "/on_photo.go"}})
	require.Len(t, got, 1)
	assert.Equal(t, SeverityFail, got[0].Severity)
	assert.Equal(t, photoCapNm, got[0].Location)
	assert.Contains(t, got[0].Message, "on_photo.go")
}

func TestDrift_DeltaPresent(t *testing.T) {
	t.Parallel()

	got := Drift(driftCaps(), DriftInput{
		Changed: []string{photoPkg + "/on_photo.go", "openspec/changes/fix-photo-loop/specs/" + photoCapNm + "/spec.md"},
		Deltas:  map[string][]string{photoCapNm: {"openspec/changes/fix-photo-loop/specs/" + photoCapNm + "/spec.md"}},
	})

	assert.Empty(t, got)
}

func TestDrift_ArchivedDelta(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		specFile    string
		wantFailure bool
	}{
		{
			name:     "living spec updated after archive",
			specFile: "openspec/specs/" + photoCapNm + "/spec.md",
		},
		{
			name:        "metadata alone does not confirm behavior",
			specFile:    "openspec/specs/" + photoCapNm + "/capability.yaml",
			wantFailure: true,
		},
		{
			name:        "another capability does not confirm behavior",
			specFile:    "openspec/specs/tagger/spec.md",
			wantFailure: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := Drift(driftCaps(), DriftInput{
				Changed: []string{photoPkg + "/on_photo.go", tt.specFile},
			})

			assert.Equal(t, tt.wantFailure, HasFailures(got))
		})
	}
}

func TestDrift_SkipPathsIgnored(t *testing.T) {
	t.Parallel()

	got := Drift(driftCaps(), DriftInput{
		Changed:   []string{"docs/SDD.md", "deploy/deploy.yaml"},
		SkipPaths: []string{"docs", "deploy"},
	})

	assert.Empty(t, got)
}

func TestDrift_SkipSpecDowngradesToWarn(t *testing.T) {
	t.Parallel()

	got := Drift(driftCaps(), DriftInput{
		Changed:     []string{photoPkg + "/on_photo.go"},
		SkipReasons: []string{photoCapNm + ": переименование"},
	})

	require.Len(t, got, 1)
	assert.Equal(t, SeverityWarn, got[0].Severity)
	assert.False(t, HasFailures(got))
}

func TestDrift_EmptySkipReasonFails(t *testing.T) {
	t.Parallel()

	got := Drift(driftCaps(), DriftInput{
		Changed:     []string{photoPkg + "/on_photo.go"},
		SkipReasons: []string{""},
	})

	require.Len(t, got, 2)
	assert.True(t, HasFailures(got))
	assert.Contains(t, got[0].Message, "без причины")
}

func TestDrift_RejectsUnownedSource(t *testing.T) {
	t.Parallel()

	got := Drift(driftCaps(), DriftInput{Changed: []string{"internal/config/config.go"}})
	assert.True(t, HasFailures(got))
}

func TestCoverage_Ratchet(t *testing.T) {
	t.Parallel()

	withTodo := func(n int) []spec.Capability {
		scen := make(map[string]spec.Coverage, n)
		for i := range n {
			scen[string(rune('A'+i))] = spec.CoverageTodo
		}

		return []spec.Capability{{Name: photoCapNm, Scenarios: scen}}
	}

	assert.Empty(t, Coverage(withTodo(2), withTodo(3)), "долг уменьшился")
	assert.Empty(t, Coverage(withTodo(3), withTodo(3)), "долг не изменился")

	got := Coverage(withTodo(4), withTodo(3))
	require.Len(t, got, 1)
	assert.Equal(t, SeverityFail, got[0].Severity)
	assert.Equal(t, photoCapNm, got[0].Location)
	assert.Contains(t, got[0].Message, "было 3, стало 4")
}

func TestCoverage_NewCapabilityCannotStartWithDebt(t *testing.T) {
	t.Parallel()

	fresh := []spec.Capability{
		{
			Name: "tagger",
			Scenarios: map[string]spec.Coverage{
				"TAG-001": spec.CoverageTodo,
				"TAG-002": spec.CoverageTodo,
			},
		},
	}

	assert.True(t, HasFailures(Coverage(fresh, nil)))
}

func TestCoverage_DebtCannotMoveBetweenCapabilities(t *testing.T) {
	t.Parallel()

	base := []spec.Capability{
		{Name: "a", Scenarios: map[string]spec.Coverage{"A-001": spec.CoverageTodo}},
		{Name: "b", Scenarios: map[string]spec.Coverage{"B-001": spec.CoverageCovered}},
	}
	current := []spec.Capability{
		{Name: "a", Scenarios: map[string]spec.Coverage{"A-001": spec.CoverageCovered}},
		{Name: "b", Scenarios: map[string]spec.Coverage{
			"B-001": spec.CoverageTodo,
			"B-002": spec.CoverageTodo,
		}},
	}

	got := Coverage(current, base)
	require.Len(t, got, 1, "суммарно долг тот же, но в b он вырос")
	assert.Equal(t, "b", got[0].Location)
}

func TestCoverage_NoDowngrade(t *testing.T) {
	t.Parallel()
	base := []spec.Capability{{Name: "food", Scenarios: map[string]spec.Coverage{
		"FOOD-001": spec.CoverageCovered, "FOOD-002": spec.CoverageTodo,
	}}}
	for _, status := range []spec.Coverage{spec.CoverageTodo, spec.CoverageManual} {
		current := []spec.Capability{{Name: "food", Scenarios: map[string]spec.Coverage{
			"FOOD-001": status, "FOOD-002": spec.CoverageCovered,
		}}}
		assert.True(t, HasFailures(Coverage(current, base)))
	}
}

func TestDrift_SkipOnlyNamedCapability(t *testing.T) {
	t.Parallel()
	caps := append(driftCaps(), spec.Capability{Name: "diary", Owns: []string{"internal/diary"}})
	got := Drift(caps, DriftInput{
		Changed:     []string{photoPkg + "/on_photo.go", "internal/diary/list.go"},
		SkipReasons: []string{photoCapNm + ": переименование"},
	})
	require.Len(t, got, 2)
	assert.Equal(t, SeverityWarn, got[0].Severity)
	assert.Equal(t, SeverityFail, got[1].Severity)
}

func TestDrift_ExistingUnchangedDeltaDoesNotCount(t *testing.T) {
	t.Parallel()
	got := Drift(driftCaps(), DriftInput{
		Changed: []string{photoPkg + "/on_photo.go"},
		Deltas:  map[string][]string{photoCapNm: {"openspec/changes/old/specs/" + photoCapNm + "/spec.md"}},
	})
	assert.True(t, HasFailures(got))
}
