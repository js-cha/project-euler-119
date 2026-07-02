package main

import (
	"math/big"
	"testing"
)

func TestDigitSum(t *testing.T) {
	results := generateCandidates(200, 50)
	sortBigInts(results)
	unique := dedupeSorted(results)

	if unique[1].value.Cmp(big.NewInt(512)) != 0 {
		t.Errorf("got a_2 = %s, expected = %s", unique[1].value.String(), big.NewInt(512).String())
	}

	if unique[9].value.Cmp(big.NewInt(614656)) != 0 {
		t.Errorf("got a_10 = %s, expected = %s", unique[9].value.String(), big.NewInt(614656).String())
	}

	if unique[29].value.Cmp(big.NewInt(248155780267521)) != 0 {
		t.Errorf("got a_30 = %s, expected = %s", unique[29].value.String(), big.NewInt(248155780267521).String())
	}
}
