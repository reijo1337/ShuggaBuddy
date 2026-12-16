package check

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gmtantsevov/shuggabuddy/tools/specctl/internal/spec"
)

const (
	ruleDrift    = "drift"
	ruleCoverage = "coverage"
)

// DriftInput — всё, что нужно, чтобы решить, разошлись ли код и спеки.
type DriftInput struct {
	Deltas map[string][]string
	// Changed — файлы, изменённые относительно базы.
	Changed []string
	// SkipPaths — пути, изменение которых не считается изменением поведения.
	SkipPaths []string
	// SkipReasons — причины обхода гейта из тел коммитов.
	SkipReasons []string
}

// Drift ищет изменения кода capability без дельты в активном change или обновления living spec.
func Drift(caps []spec.Capability, in DriftInput) []Finding {
	skips, out := parseSkips(in.SkipReasons)
	var owned []string
	for _, c := range caps {
		owned = append(owned, c.Owns...)
	}
	for _, f := range in.Changed {
		if isTestFile(f) || Covers(in.SkipPaths, f) || Covers(owned, f) {
			continue
		}
		if strings.HasSuffix(f, ".go") || strings.HasPrefix(f, "migrations/") || strings.HasPrefix(f, "locales/") {
			out = append(out, Finding{
				Severity: SeverityFail, Rule: ruleDrift, Location: f,
				Message: "нет владельца, добавьте путь в owns соответствующей capability",
			})
		}
	}
	for _, c := range caps {
		files := touchedFiles(c, in)
		if len(files) == 0 {
			continue
		}

		if slices.ContainsFunc(in.Deltas[c.Name], func(path string) bool { return slices.Contains(in.Changed, path) }) {
			continue
		}

		if slices.Contains(in.Changed, "openspec/specs/"+c.Name+"/spec.md") {
			continue
		}

		severity := SeverityFail
		if skips[c.Name] != "" {
			severity = SeverityWarn
		}
		out = append(out, Finding{
			Severity: severity,
			Rule:     ruleDrift,
			Location: c.Name,
			Message: fmt.Sprintf(
				"изменены файлы capability (%s), но нет ни дельты в активном change, ни обновлённой living spec",
				joinLimit(files, maxListedFiles),
			),
		})
	}

	return out
}

const (
	maxListedFiles = 3
	testSuffix     = "_test.go"
)

// isTestFile отделяет доказательства от поведения: тест сам по себе ничего не меняет
// для пользователя, поэтому его правка не требует дельты.
func isTestFile(path string) bool {
	return strings.HasSuffix(path, testSuffix)
}

// touchedFiles отбирает изменённые файлы, принадлежащие capability.
func touchedFiles(c spec.Capability, in DriftInput) []string {
	var out []string

	for _, f := range in.Changed {
		if Covers(in.SkipPaths, f) || isTestFile(f) {
			continue
		}

		if Covers(c.Owns, f) {
			out = append(out, f)
		}
	}

	return out
}

// Исключение для рефакторинга одной capability не должно отключать проверку всей ветки.
func parseSkips(reasons []string) (map[string]string, []Finding) {
	skips := make(map[string]string)
	var out []Finding
	for _, r := range reasons {
		name, reason, _ := strings.Cut(r, ":")
		name, reason = strings.TrimSpace(name), strings.TrimSpace(reason)
		if name == "" || reason == "" {
			out = append(out, Finding{
				Severity: SeverityFail, Rule: ruleDrift,
				Message: "исключение без причины или capability. Формат [skip-spec: <capability>: <причина>]",
			})
			continue
		}
		skips[name] = reason
	}
	return skips, out
}

// Coverage сравнивает статусы по ID, чтобы закрытие одного долга не скрыло другой.
func Coverage(current, base []spec.Capability) []Finding {
	was := make(map[string]spec.Capability, len(base))
	for _, c := range base {
		was[c.Name] = c
	}
	var out []Finding
	for _, c := range current {
		prev := was[c.Name]
		var lost []string
		for _, id := range sortedIDs(c.Scenarios) {
			old, now := prev.Scenarios[id], c.Scenarios[id]
			if (now == spec.CoverageTodo && old != now) || (old == spec.CoverageCovered && now != old) {
				lost = append(lost, id)
			}
		}
		if len(lost) > 0 {
			out = append(out, Finding{
				Severity: SeverityFail, Rule: ruleCoverage, Location: c.Name,
				Message: fmt.Sprintf("нет автопокрытия у %s. Долг todo: было %d, стало %d",
					strings.Join(lost, ", "), prev.DebtCount(), c.DebtCount()),
			})
		}
	}
	return out
}

func joinLimit(items []string, limit int) string {
	if len(items) <= limit {
		return strings.Join(items, ", ")
	}

	return fmt.Sprintf("%s и ещё %d", strings.Join(items[:limit], ", "), len(items)-limit)
}
