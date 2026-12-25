package premortem

import (
	"strings"
	"testing"
)

func sample() Plan {
	risk := func(title, angle string, p, i int) Risk {
		return Risk{Title: title, Angle: angle, Probability: p, Impact: i,
			Story: "story", Assumption: "assumption", EarlySignal: "signal",
			Prevention: "prevention", Contingency: "contingency", Owner: "owner"}
	}
	return Plan{
		Title: "Launch", Audience: "Coffee growers", Success: "100 users in 6 months",
		HiddenAssumption: "Growers trust the numbers", CheapTest: "Interview 10 growers in 7 days",
		KillCriteria: []string{"<10 users by June", "churn >50%"},
		Risks: []Risk{
			risk("No demand", "demand", 3, 5),
			risk("No distribution", "distribution", 4, 4),
			risk("Money runs out", "money", 2, 5),
			risk("Ships late", "execution", 3, 3),
			risk("Rule changes", "competition", 1, 5),
		},
	}
}

func TestValidateAcceptsSampleAndDefaultsHorizon(t *testing.T) {
	p := sample()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if p.Horizon() != 6 {
		t.Fatalf("horizon = %d, want 6", p.Horizon())
	}
}

func TestValidateRejectsVagueAndOutOfRange(t *testing.T) {
	p := sample()
	p.Audience = ""
	p.Risks = p.Risks[:3]
	p.Risks[0].Probability = 9
	err := p.Validate()
	if err == nil {
		t.Fatal("want error")
	}
	for _, want := range []string{"audience", "5 to 7", "probability"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q missing %q", err, want)
		}
	}
}

func TestRankedAndSilentKiller(t *testing.T) {
	ranked := sample().Ranked()
	if ranked[0].Title != "No distribution" || ranked[0].Score() != 16 {
		t.Fatalf("top = %+v", ranked[0])
	}
	found := false
	for _, r := range ranked {
		if r.Title == "Rule changes" && r.SilentKiller() {
			found = true
		}
	}
	if !found {
		t.Fatal("silent killer not flagged")
	}
}

func TestGateAndVerdict(t *testing.T) {
	p := sample()
	if gaps := p.Gate(5); len(gaps) != 0 {
		t.Fatalf("gaps = %v", gaps)
	}
	if p.Verdict() != "proceed" {
		t.Fatalf("verdict = %q", p.Verdict())
	}
	p.Risks[0].Owner = ""
	p.HiddenAssumption = ""
	if gaps := p.Gate(5); len(gaps) != 2 {
		t.Fatalf("gaps = %v, want 2", gaps)
	}
	if p.Verdict() != "proceed with changes" {
		t.Fatalf("verdict = %q", p.Verdict())
	}
}

func TestRenderMarkdown(t *testing.T) {
	out := sample().RenderMarkdown()
	for _, want := range []string{"# Premortem: Launch", "6 months from now", "silent killer", "## Kill criteria"} {
		if !strings.Contains(out, want) {
			t.Fatalf("report missing %q\n%s", want, out)
		}
	}
}
