package clock

import (
	"math"
	"strings"
	"testing"
)

func TestBankRateOnTheLastAndFirstDayOfEachStep(t *testing.T) {
	tests := []struct {
		day  string
		want float64
	}{
		{"2023-02-08", 6.75},
		{"2025-02-06", 6.75}, {"2025-02-07", 6.50},
		{"2025-04-08", 6.50}, {"2025-04-09", 6.25},
		{"2025-06-05", 6.25}, {"2025-06-06", 5.75},
		{"2025-12-04", 5.75}, {"2025-12-05", 5.50},
		{"2026-10-06", 5.50}, {"2026-10-07", 5.75},
		{"2026-12-03", 5.75}, {"2026-12-04", 6.25},
		{"2026-12-22", 6.25},
	}
	for _, tt := range tests {
		if got, ok := RBIBankRates.On(mustDay(t, tt.day)); !ok || got != tt.want {
			t.Errorf("Bank Rate on %s = %.2f, %v; want %.2f", tt.day, got, ok, tt.want)
		}
	}
	if _, ok := RBIBankRates.On(mustDay(t, "2023-02-07")); ok {
		t.Error("a day before the first step should have no rate on record")
	}
}

func TestInterestAcrossABankRateChange(t *testing.T) {
	tests := []struct {
		name, from, to string
		want           float64
	}{
		// The day charged is the last one: 3 December at 17.25%, 4 December at 18.75%.
		{"last day of the old rate", "2026-12-02", "2026-12-03", 47.26027},
		{"first day of the new rate", "2026-12-03", "2026-12-04", 51.36986},
		// 21 November to 3 December is 13 days at 17.25%, then 17 days at 18.75%:
		// (13 x 17.25 + 17 x 18.75) / 30 = 18.10% for the month.
		{"a whole month across the change", "2026-11-20", "2026-12-20", 1508.33333},
		// A month before the change is untouched by it.
		{"a whole month before the change", "2026-11-03", "2026-12-03", 1437.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Interest(100000, mustDay(t, tt.from), mustDay(t, tt.to), RBIBankRates)
			if math.Abs(got-tt.want) > tol {
				t.Fatalf("interest = %.5f, want %.5f", got, tt.want)
			}
		})
	}
}

func TestStretchesCoverEveryInterestDayOnce(t *testing.T) {
	from, to := mustDay(t, "2025-01-15"), mustDay(t, "2026-12-22")
	p := Describe(100000, from, to, RBIBankRates)
	if len(p.Stretches) != 7 || p.UnratedDays != 0 {
		t.Fatalf("got %d stretches and %d unrated days, want 7 and 0", len(p.Stretches), p.UnratedDays)
	}
	next := from.AddDays(1)
	for _, s := range p.Stretches {
		if !s.From.Equal(next) {
			t.Fatalf("stretch starts %s, want %s", s.From, next)
		}
		next = s.To.AddDays(1)
	}
	if !next.Equal(to.AddDays(1)) {
		t.Fatalf("stretches end the day before %s, want them to reach %s", next, to)
	}
}

func TestDaysWithoutARateAreReportedNotGuessed(t *testing.T) {
	from, to := mustDay(t, "2023-01-31"), mustDay(t, "2023-02-10")
	p := Describe(100000, from, to, RBIBankRates)
	// 8, 9 and 10 February at 20.25%; 1 to 7 February have no rate on record.
	if p.UnratedDays != 7 || math.Abs(p.Interest-100000*0.2025*3/365) > tol {
		t.Fatalf("%d unrated days and interest %.2f, want 7 and %.2f", p.UnratedDays, p.Interest, 100000*0.2025*3/365)
	}
	own := WithOwn(Rates{{From: mustDay(t, "2022-12-07"), Pct: 6.50}})
	if p := Describe(100000, from, to, own); p.UnratedDays != 0 || own[0].Pct != 6.50 {
		t.Fatalf("after the user added the earlier rate %d days are still unrated", p.UnratedDays)
	}
}

func TestOwnRateReplacesABuiltInOneOnTheSameDate(t *testing.T) {
	r := WithOwn(Rates{{From: mustDay(t, "2026-12-04"), Pct: 6.00}})
	if got, _ := r.On(mustDay(t, "2026-12-22")); got != 6.00 || len(r) != len(RBIBankRates) {
		t.Fatalf("rate = %.2f over %d steps, want 6.00 over %d", got, len(r), len(RBIBankRates))
	}
}

func TestFlatRateNote(t *testing.T) {
	today := mustDay(t, "2026-12-22")
	tests := []struct {
		pct      float64
		contains string
	}{
		{6.50, "out of date since 09 April 2025. The RBI rate has been 6.25% since 04 December 2026."},
		{5.50, "out of date since 07 October 2026."},
		{5.75, "out of date since 04 December 2026."},
		{6.25, "The RBI rate has been 6.25% only since 04 December 2026."},
		{7.00, "whole of every delay. The RBI rate has been 6.25% since 04 December 2026."},
	}
	for _, tt := range tests {
		if got := FlatRateNote(tt.pct, RBIBankRates, today); !strings.Contains(got, tt.contains) {
			t.Errorf("note for %.2f = %q, want it to contain %q", tt.pct, got, tt.contains)
		}
	}
}

func TestNoticeListsEachRateAndPicksTheIncomeTaxAct(t *testing.T) {
	inv := Invoice{No: "A/1", BuyerName: "B", Amount: 100000}
	notice := func(date, accepted, asOf string) string {
		inv.Date, inv.AcceptanceDate = mustDay(t, date), mustDay(t, accepted)
		return FormalNotice(testSupplier(), inv, mustDay(t, asOf), RBIBankRates)
	}

	got := notice("2026-03-31", "2026-03-31", "2026-12-22")
	for _, want := range []string{
		"The Bank Rate changed during that time",
		"2026-04-16 to 2026-10-06, 3 x 5.50% = 16.50% per annum",
		"2026-10-07 to 2026-12-03, 3 x 5.75% = 17.25% per annum",
		"2026-12-04 to 2026-12-22, 3 x 6.25% = 18.75% per annum",
		"section 43B(h) of the Income-tax Act 1961",
	} {
		if !mentions(got, want) {
			t.Errorf("notice is missing %q\n---\n%s", want, got)
		}
	}
	if mentions(got, "Income-tax Act 2025") {
		t.Error("an expense of 31 March 2026 belongs to the 1961 Act only")
	}

	got = notice("2026-04-01", "2026-04-01", "2026-12-22")
	if !mentions(got, "section 37(2)(g) of the Income-tax Act 2025") || mentions(got, "43B(h)") {
		t.Errorf("an expense of 1 April 2026 belongs to the 2025 Act only\n---\n%s", got)
	}
	got = notice("2026-03-31", "2026-04-01", "2026-12-22")
	if !mentions(got, "section 37(2)(g) of the Income-tax Act 2025") || !mentions(got, "43B(h)") {
		t.Errorf("a bill of March accepted in April should name both Acts\n---\n%s", got)
	}
	if got = notice("2023-03-31", "2023-03-31", "2026-12-22"); mentions(got, "Income-tax Act") {
		t.Error("section 43B(h) did not exist for expenses to 31 March 2023")
	}
}
