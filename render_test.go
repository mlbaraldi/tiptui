package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const testTip = "Event sourcing stores every state change as an event instead of overwriting the current row."

func render(width, height int, lang string) string {
	now := time.Date(2026, 8, 1, 14, 16, 0, 0, time.UTC)
	m := model{
		width:  width,
		height: height,
		now:    now,
		tip:    testTip,
		footer: footerFor(now, lang),
		lang:   lang,
	}
	return m.View()
}

func containsStr(s []string, v string) bool {
	for _, e := range s {
		if e == v {
			return true
		}
	}
	return false
}

func show(t *testing.T, name string, v string) {
	t.Helper()
	fmt.Printf("--- %s ---\n", name)
	for i, line := range strings.Split(strings.TrimRight(v, "\n"), "\n") {
		fmt.Printf("L%d: %q\n", i, stripANSI(line))
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	esc := false
	for _, r := range s {
		if esc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				esc = false
			}
			continue
		}
		if r == 0x1b {
			esc = true
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func TestRenderCompact(t *testing.T) {
	show(t, "44x20", render(44, 20, "pt"))
	show(t, "44x12", render(44, 12, "pt"))
	show(t, "30x12", render(30, 12, "pt"))
	show(t, "24x8", render(24, 8, "pt"))
	show(t, "20x6", render(20, 6, "pt"))
	show(t, "44x20 en", render(44, 20, "en"))
	show(t, "20x6 en", render(20, 6, "en"))
}

func TestDropNeverRemovesClockAndTip(t *testing.T) {
	for h := 2; h <= 20; h++ {
		v := render(44, h, "pt")
		if !strings.Contains(stripANSI(v), "14:16:00") {
			t.Errorf("h=%d: clock missing", h)
		}
		if h >= 4 && !strings.Contains(stripANSI(v), "Event sourcing") {
			t.Errorf("h=%d: tip missing", h)
		}
	}
}

// TestRenderLanguageLabel exercises the lang -> "◆ dica"/"◆ tip" label logic
// in View(): "pt" and "" must render the Portuguese label, "en" the English
// one, and each rendering must not contain the other language's label.
func TestRenderLanguageLabel(t *testing.T) {
	pt := stripANSI(render(44, 12, "pt"))
	if !strings.Contains(pt, "◆ dica") {
		t.Errorf("lang=pt: label %q missing from view", "◆ dica")
	}
	if strings.Contains(pt, "◆ tip") {
		t.Errorf("lang=pt: English label %q unexpectedly present", "◆ tip")
	}

	en := stripANSI(render(44, 12, "en"))
	if !strings.Contains(en, "◆ tip") {
		t.Errorf("lang=en: label %q missing from view", "◆ tip")
	}
	if strings.Contains(en, "◆ dica") {
		t.Errorf("lang=en: Portuguese label %q unexpectedly present", "◆ dica")
	}

	empty := stripANSI(render(44, 12, ""))
	if !strings.Contains(empty, "◆ dica") {
		t.Errorf("lang=\"\": zero value must default to Portuguese label %q", "◆ dica")
	}
}

func TestRenderFooterLanguage(t *testing.T) {
	pt := stripANSI(render(44, 20, "pt"))
	if !strings.Contains(pt, "próxima dica em") {
		t.Errorf("lang=pt: Portuguese footer missing from view")
	}
	en := stripANSI(render(44, 20, "en"))
	if !strings.Contains(en, "next tip in") {
		t.Errorf("lang=en: English footer missing from view")
	}
	if strings.Contains(pt, "next tip in") {
		t.Errorf("lang=pt: English footer unexpectedly present")
	}
}

func TestFooterFor(t *testing.T) {
	now := time.Date(2026, 8, 1, 14, 16, 0, 0, time.UTC)
	if got, want := footerFor(now, "pt"), "próxima dica em 44m"; got != want {
		t.Errorf("footerFor(pt) = %q, want %q", got, want)
	}
	if got, want := footerFor(now, ""), "próxima dica em 44m"; got != want {
		t.Errorf("footerFor(\"\") = %q, want %q (zero value defaults to pt)", got, want)
	}
	if got, want := footerFor(now, "en"), "next tip in 44m"; got != want {
		t.Errorf("footerFor(en) = %q, want %q", got, want)
	}
}

func TestTipForHour(t *testing.T) {
	saved := tips
	defer func() { tips = saved }()
	t.Cleanup(func() { tips = saved })

	tips = []string{}
	if got := tipForHour("en", 42); got != "no tips available" {
		t.Errorf("tipForHour(en, empty) = %q, want %q", got, "no tips available")
	}
	if got := tipForHour("pt", 42); got != "nenhuma dica disponível" {
		t.Errorf("tipForHour(pt, empty) = %q, want %q", got, "nenhuma dica disponível")
	}

	tips = tipsEN
	enTip := tipForHour("en", 12345)
	if !containsStr(tipsEN, enTip) {
		t.Errorf("tipForHour(en) = %q, not a member of tipsEN", enTip)
	}
	if again := tipForHour("en", 12345); again != enTip {
		t.Errorf("tipForHour(en, same hourKey) = %q, want %q", again, enTip)
	}

	tips = tipsPT
	ptTip := tipForHour("pt", 12345)
	if !containsStr(tipsPT, ptTip) {
		t.Errorf("tipForHour(pt) = %q, not a member of tipsPT", ptTip)
	}
	if again := tipForHour("pt", 12345); again != ptTip {
		t.Errorf("tipForHour(pt, same hourKey) = %q, want %q", again, ptTip)
	}
}
