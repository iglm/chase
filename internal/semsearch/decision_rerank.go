package semsearch

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// RankedDoc holds a reranked document with transparent component scores.
type RankedDoc struct {
	Index      int     `json:"index"`
	Text       string  `json:"text"`
	Score      float64 `json:"score"`
	VectorSim  float64 `json:"vector_sim"`
	BM25Score  float64 `json:"bm25_score"`
	ExactBonus float64 `json:"exact_bonus"`
}

// RerankHybridMMR combines local hashing embeddings (cosine similarity),
// BM25 lexical scoring, and exact phrase/term coverage via Reciprocal Rank
// Fusion (RRF), then applies Maximal Marginal Relevance (MMR) for diversity.
// All computation runs locally in pure Go (0 tokens, no external calls).
func RerankHybridMMR(query string, docs []string, topK int, lambda float64) []RankedDoc {
	n := len(docs)
	if n == 0 {
		return nil
	}
	if topK <= 0 || topK > n {
		topK = n
	}
	if lambda <= 0 || lambda > 1 {
		lambda = 0.72
	}

	embedder := Hashing{Dimension: 384}
	allTexts := make([]string, n+1)
	allTexts[0] = query
	copy(allTexts[1:], docs)
	vecs, err := embedder.Embed(allTexts)
	if err != nil {
		return nil
	}
	qVec := vecs[0]
	dVecs := vecs[1:]

	qFold := strings.TrimSpace(Fold(query))
	qToks := Tokens(query)

	// BM25 statistics over the candidate pool.
	docToks := make([][]string, n)
	df := make(map[string]int, len(qToks))
	totalLen := 0
	for i, d := range docs {
		toks := Tokens(d)
		docToks[i] = toks
		totalLen += len(toks)
		seen := make(map[string]bool, len(toks))
		for _, t := range toks {
			if !seen[t] {
				seen[t] = true
				df[t]++
			}
		}
	}
	avgLen := float64(totalLen) / float64(n)
	if avgLen == 0 {
		avgLen = 1
	}

	vecScores := make([]float64, n)
	bm25Scores := make([]float64, n)
	exactScores := make([]float64, n)

	for i, d := range docs {
		vecScores[i] = float64(dot32(qVec, dVecs[i]))
		bm25Scores[i] = bm25Doc(qToks, docToks[i], df, n, avgLen)
		dFold := Fold(d)
		if qFold != "" && strings.Contains(dFold, qFold) {
			exactScores[i] += 1.0
		}
		if len(qToks) > 0 {
			hit := 0
			dSet := make(map[string]bool, len(docToks[i]))
			for _, t := range docToks[i] {
				dSet[t] = true
			}
			for _, qt := range qToks {
				if dSet[qt] {
					hit++
				}
			}
			exactScores[i] += float64(hit) / float64(len(qToks))
		}
	}

	// Reciprocal Rank Fusion (k=60) over the 3 rankings.
	const rrfK = 60.0
	rrf := make([]float64, n)
	addRank := func(scores []float64, weight float64) {
		idx := make([]int, n)
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(a, b int) bool {
			return scores[idx[a]] > scores[idx[b]]
		})
		for rank, docIdx := range idx {
			rrf[docIdx] += weight / (rrfK + float64(rank+1))
		}
	}
	addRank(vecScores, 1.0)
	addRank(bm25Scores, 1.0)
	addRank(exactScores, 0.8)

	// Normalize base relevance to [0, 1] for stable MMR balancing.
	maxRRF := 0.0
	for _, s := range rrf {
		if s > maxRRF {
			maxRRF = s
		}
	}
	rel := make([]float64, n)
	for i, s := range rrf {
		if maxRRF > 0 {
			rel[i] = s / maxRRF
		}
	}

	// Greedy MMR selection.
	selected := make([]int, 0, topK)
	used := make([]bool, n)
	for len(selected) < topK {
		bestIdx := -1
		bestVal := -1e9
		for i := 0; i < n; i++ {
			if used[i] {
				continue
			}
			maxSim := 0.0
			for _, j := range selected {
				if sim := float64(dot32(dVecs[i], dVecs[j])); sim > maxSim {
					maxSim = sim
				}
			}
			mmr := lambda*rel[i] - (1-lambda)*maxSim
			if mmr > bestVal || (mmr == bestVal && rel[i] > rel[bestIdx]) {
				bestVal = mmr
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			break
		}
		used[bestIdx] = true
		selected = append(selected, bestIdx)
	}

	out := make([]RankedDoc, 0, len(selected))
	for _, i := range selected {
		out = append(out, RankedDoc{
			Index:      i,
			Text:       docs[i],
			Score:      rel[i],
			VectorSim:  vecScores[i],
			BM25Score:  bm25Scores[i],
			ExactBonus: exactScores[i],
		})
	}
	return out
}

func dot32(a, b []float32) float32 {
	var sum float32
	for i := 0; i < len(a) && i < len(b); i++ {
		sum += a[i] * b[i]
	}
	return sum
}

func bm25Doc(qToks, dToks []string, df map[string]int, n int, avgLen float64) float64 {
	if len(qToks) == 0 || len(dToks) == 0 {
		return 0
	}
	const k1 = 1.2
	const b = 0.75
	tf := make(map[string]int, len(dToks))
	for _, t := range dToks {
		tf[t]++
	}
	dl := float64(len(dToks))
	score := 0.0
	for _, qt := range qToks {
		f := float64(tf[qt])
		if f == 0 {
			continue
		}
		nDF := float64(df[qt])
		idf := math.Log(1 + (float64(n)-nDF+0.5)/(nDF+0.5))
		denom := f + k1*(1-b+b*dl/avgLen)
		score += idf * (f * (k1 + 1)) / denom
	}
	return score
}

// DecisionCandidate is an option evaluated by the calibrated decision engine.
type DecisionCandidate struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	HasEvidence   bool   `json:"has_evidence"`
	FreshnessDays int    `json:"freshness_days"` // 0 means unknown/fresh if HasEvidence
	Risk          string `json:"risk"`           // bajo|medio|alto
}

// DecisionResult explains the chosen option, confidence margin, and formal verdict.
type DecisionResult struct {
	Verdict    string  `json:"verdict"` // elegir|confirmar|abstenerse
	Winner     string  `json:"winner"`
	Score      float64 `json:"score"`
	Margin     float64 `json:"margin"`
	Confidence float64 `json:"confidence"` // [0, 1]
	Reason     string  `json:"reason"`
	Ranking    []RankedDecision
}

// RankedDecision is one scored candidate in the decision output.
type RankedDecision struct {
	Name       string  `json:"name"`
	TotalScore float64 `json:"total_score"`
	Relevance  float64 `json:"relevance"`
	Evidence   float64 `json:"evidence"`
	RiskPen    float64 `json:"risk_penalty"`
}

// Decide scores candidates deterministically (0 tokens) combining hybrid
// relevance, evidence presence, freshness, and risk penalty.
func Decide(query string, candidates []DecisionCandidate) DecisionResult {
	if len(candidates) == 0 {
		return DecisionResult{
			Verdict: "abstenerse",
			Reason:  "No hay opciones para evaluar.",
		}
	}
	docs := make([]string, len(candidates))
	for i, c := range candidates {
		docs[i] = strings.TrimSpace(c.Name + " " + c.Description)
	}
	ranked := RerankHybridMMR(query, docs, len(docs), 1.0)
	relByIdx := make(map[int]float64, len(ranked))
	for _, r := range ranked {
		relByIdx[r.Index] = r.Score
	}

	scored := make([]RankedDecision, len(candidates))
	for i, c := range candidates {
		rel := relByIdx[i]
		ev := 0.0
		if c.HasEvidence {
			ev = 0.35
			if c.FreshnessDays > 90 {
				ev = 0.15
			}
		}
		riskPen := 0.0
		switch strings.ToLower(strings.TrimSpace(c.Risk)) {
		case "alto", "high":
			riskPen = 0.30
		case "medio", "medium":
			riskPen = 0.12
		}
		total := rel*0.65 + ev - riskPen
		scored[i] = RankedDecision{
			Name:       c.Name,
			TotalScore: total,
			Relevance:  rel,
			Evidence:   ev,
			RiskPen:    riskPen,
		}
	}
	sort.SliceStable(scored, func(i, j int) bool {
		return scored[i].TotalScore > scored[j].TotalScore
	})

	top := scored[0]
	margin := top.TotalScore
	if len(scored) > 1 {
		margin = top.TotalScore - scored[1].TotalScore
	}
	conf := clamp01(top.TotalScore*0.6 + margin*0.8)

	verdict := "elegir"
	reason := fmt.Sprintf("Opción «%s» lidera con score %.2f (margen %.2f, relevancia %.2f).", top.Name, top.TotalScore, margin, top.Relevance)
	if top.TotalScore < 0.25 {
		verdict = "abstenerse"
		reason = fmt.Sprintf("Evidencia insuficiente (mejor score %.2f < 0.25); prefiero abstenerme antes que adivinar.", top.TotalScore)
	} else if top.RiskPen >= 0.12 || margin < 0.08 {
		verdict = "confirmar"
		reason = fmt.Sprintf("Opción «%s» lidera (score %.2f, margen %.2f), pero requiere confirmación por riesgo o margen estrecho.", top.Name, top.TotalScore, margin)
	}

	return DecisionResult{
		Verdict:    verdict,
		Winner:     top.Name,
		Score:      top.TotalScore,
		Margin:     margin,
		Confidence: conf,
		Reason:     reason,
		Ranking:    scored,
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
