package match

import (
	"math"
	"testing"
)

func cosineSimilarity(a, b []float32) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func TestComputeUpdatedInterestVectorPositiveAndNegative(t *testing.T) {
	current := []float32{1, 0, 0}
	offer := []float32{0, 1, 0}

	baseSim := cosineSimilarity(current, offer)

	savedVec, ok := ComputeUpdatedInterestVector(current, offer, ActionSave)
	if !ok {
		t.Fatal("esperaba vector actualizado en save")
	}
	if sim := cosineSimilarity(savedVec, offer); sim <= baseSim {
		t.Fatalf("save debería acercar el vector: antes=%.4f después=%.4f", baseSim, sim)
	}

	var norm float64
	for _, x := range savedVec {
		norm += float64(x) * float64(x)
	}
	if math.Abs(math.Sqrt(norm)-1.0) > 1e-5 {
		t.Fatalf("vector no normalizado L2: norma=%.6f", math.Sqrt(norm))
	}

	dismissedVec, ok := ComputeUpdatedInterestVector(current, offer, ActionDismiss)
	if !ok {
		t.Fatal("esperaba vector actualizado en dismiss")
	}
	if sim := cosineSimilarity(dismissedVec, offer); sim >= baseSim {
		t.Fatalf("dismiss debería alejar el vector: antes=%.4f después=%.4f", baseSim, sim)
	}
}

func TestComputeUpdatedInterestVectorColdStart(t *testing.T) {
	offer := []float32{3, 4, 0}

	vec, ok := ComputeUpdatedInterestVector(nil, offer, ActionApply)
	if !ok {
		t.Fatal("apply en cold start debería inicializar con el vector de la vacante")
	}
	if math.Abs(float64(vec[0])-0.6) > 1e-5 || math.Abs(float64(vec[1])-0.8) > 1e-5 {
		t.Fatalf("vector inicial inesperado: %v", vec)
	}

	if _, ok := ComputeUpdatedInterestVector(nil, offer, ActionDismiss); ok {
		t.Fatal("dismiss en cold start no debería inicializar vector")
	}
}
