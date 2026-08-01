package main

import (
	"strings"
	"testing"
)

func TestTipListsLength(t *testing.T) {
	if got := len(tipsEN); got != 100 {
		t.Errorf("len(tipsEN) = %d, want 100", got)
	}
	if got := len(tipsPT); got != 100 {
		t.Errorf("len(tipsPT) = %d, want 100", got)
	}
}

func TestTipListsNoEmptyStrings(t *testing.T) {
	for i, tip := range tipsEN {
		if strings.TrimSpace(tip) == "" {
			t.Errorf("tipsEN[%d] is empty", i)
		}
	}
	for i, tip := range tipsPT {
		if strings.TrimSpace(tip) == "" {
			t.Errorf("tipsPT[%d] is empty", i)
		}
	}
}

func TestTipListsWordCount(t *testing.T) {
	check := func(name string, tips []string) {
		t.Helper()
		for i, tip := range tips {
			if n := len(strings.Fields(tip)); n < 25 || n > 50 {
				t.Errorf("%s[%d] has %d words, want between 25 and 50", name, i, n)
			}
		}
	}
	check("tipsEN", tipsEN)
	check("tipsPT", tipsPT)
}

func TestTipListsParitySpotCheck(t *testing.T) {
	for _, i := range []int{0, 49, 99} {
		if tipsEN[i] == "" {
			t.Errorf("tipsEN[%d] is empty", i)
		}
		if tipsPT[i] == "" {
			t.Errorf("tipsPT[%d] is empty", i)
		}
		if tipsEN[i] == tipsPT[i] {
			t.Errorf("tipsEN[%d] equals tipsPT[%d], want different languages", i, i)
		}
	}
}
