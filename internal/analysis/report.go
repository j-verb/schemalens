package analysis

import (
	"fmt"
	"strings"

	"github.com/j-verb/schemalens/internal/schema"
)

func Summary(r Report) string {
	return fmt.Sprintf("%d review · %d informational", r.ReviewCount, r.InfoCount)
}

func FindingText(f Finding) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[%s] %s\n%s\n\n%s\n%s", strings.ToUpper(f.Severity), schema.OneLine(f.Title), schema.OneLine(f.Table), schema.OneLine(f.Evidence), schema.OneLine(f.Recommendation))
	if f.CandidateSQL != "" {
		fmt.Fprintf(&b, "\n\nCandidate SQL (review only):\n%s", schema.OneLine(f.CandidateSQL))
	}
	return b.String()
}

func Text(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "SchemaLens analysis · %s (%s)\n%s\n\nMetadata-only checks; no application rows or workload statistics examined.\n", schema.OneLine(r.Database), schema.OneLine(r.Engine), Summary(r))
	if len(r.Findings) == 0 {
		b.WriteString("\nNo findings from the implemented checks. This is not a guarantee of good design.\n")
	}
	for _, f := range r.Findings {
		b.WriteString("\n" + FindingText(f) + "\n")
	}
	return b.String()
}
