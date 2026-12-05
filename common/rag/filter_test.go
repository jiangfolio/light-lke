package rag

import "testing"

func TestDefaultMinScoreFiltersNoise(t *testing.T) {
	// 与线上抽样一致：相关 ≥0.62，噪声 ≤0.48
	if 0.4735 >= DefaultMinScore {
		t.Fatalf("noise score should be below threshold")
	}
	if 0.7794 < DefaultMinScore {
		t.Fatalf("relevant score should pass threshold")
	}
}
