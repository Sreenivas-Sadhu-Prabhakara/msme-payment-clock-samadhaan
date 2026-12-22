package clock

import (
	"fmt"
	"sort"
)

// RateStep is the Reserve Bank of India Bank Rate from one date until the next
// step. A zero From means the rate holds for every date.
type RateStep struct {
	From Day     `json:"from"`
	Pct  float64 `json:"pct"`
	// Source is where a built-in rate was read; empty on a rate the user added.
	Source string `json:"source,omitempty"`
}

// Rates is a Bank Rate schedule, oldest step first.
type Rates []RateStep

// RBIBankRatesCheckedOn is the day the last step of RBIBankRates was still the
// current one. The next RBI policy decision can change it; the user adds that
// step in the tool.
var RBIBankRatesCheckedOn = NewDay(2026, 12, 22)

const rbiRelease = "https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid="

// RBIBankRates is the Bank Rate as the RBI set it, each step with the press
// release it was read from. This is the only place these figures are kept.
var RBIBankRates = Rates{
	{From: NewDay(2023, 2, 8), Pct: 6.75, Source: rbiRelease + "55178"},
	{From: NewDay(2025, 2, 7), Pct: 6.50, Source: rbiRelease + "59692"},
	{From: NewDay(2025, 4, 9), Pct: 6.25, Source: rbiRelease + "60176"},
	{From: NewDay(2025, 6, 6), Pct: 5.75, Source: rbiRelease + "60604"},
	{From: NewDay(2025, 12, 5), Pct: 5.50, Source: rbiRelease + "61749"},
	{From: NewDay(2026, 10, 7), Pct: 5.75, Source: rbiRelease + "63742"},
	{From: NewDay(2026, 12, 4), Pct: 6.25, Source: rbiRelease + "64116"},
}

// FlatRate is one Bank Rate for the whole of every delay. Data files written
// before the dated table existed hold such a single rate.
func FlatRate(pct float64) Rates { return Rates{{Pct: pct}} }

// WithOwn returns the built-in steps plus the user's own. A user's step on the
// same date as a built-in one replaces it.
func WithOwn(own Rates) Rates {
	taken := map[string]bool{}
	for _, s := range own {
		taken[s.From.String()] = true
	}
	out := append(Rates{}, own...)
	for _, s := range RBIBankRates {
		if !taken[s.From.String()] {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].From.Before(out[j].From) })
	return out
}

// On returns the Bank Rate in force on a day, and false when the schedule
// starts later than that.
func (r Rates) On(day Day) (float64, bool) {
	pct, ok := 0.0, false
	for _, s := range r {
		if !s.From.After(day) {
			pct, ok = s.Pct, true
		}
	}
	return pct, ok
}

// Stretch is a run of interest days charged at one Bank Rate, both ends
// included.
type Stretch struct {
	From          Day     `json:"from"`
	To            Day     `json:"to"`
	Days          int     `json:"days"`
	BankRatePct   float64 `json:"bankRatePct"`
	AnnualRatePct float64 `json:"annualRatePct"`
}

// Stretches splits the interest days between two dates at every change of the
// Bank Rate. The first interest day is the day after from, the last is to, so a
// new rate counts from its own first day. Days before the schedule starts are
// in no stretch.
func (r Rates) Stretches(from, to Day) []Stretch {
	var out []Stretch
	if from.IsZero() || to.IsZero() {
		return out
	}
	for i, s := range r {
		start, end := from.AddDays(1), to
		if s.From.After(start) {
			start = s.From
		}
		if i+1 < len(r) && !r[i+1].From.After(end) {
			end = r[i+1].From.AddDays(-1)
		}
		if end.Before(start) {
			continue
		}
		out = append(out, Stretch{From: start, To: end, Days: start.DaysUntil(end) + 1,
			BankRatePct: s.Pct, AnnualRatePct: AnnualRatePct(s.Pct)})
	}
	return out
}

// annualPct is the statutory rate for the days between two dates: each rate
// weighted by the days it was in force. Days with no rate on record count as
// nothing, and InterestPeriod.UnratedDays reports them.
func (r Rates) annualPct(from, to Day) float64 {
	total := from.DaysUntil(to)
	sum := 0.0
	for _, s := range r.Stretches(from, to) {
		if s.Days == total {
			return s.AnnualRatePct
		}
		sum += s.AnnualRatePct * float64(s.Days)
	}
	return sum / float64(total)
}

// FlatRateNote tells the user what is out of date about one saved Bank Rate
// used for whole delays, judged against the dated schedule on the given day.
func FlatRateNote(pct float64, dated Rates, today Day) string {
	note := fmt.Sprintf("Your saved Bank Rate of %.2f%% is used for the whole of every delay.", pct)
	for i := len(dated) - 1; i >= 0; i-- {
		if dated[i].From.After(today) || dated[i].Pct != pct {
			continue
		}
		if i+1 < len(dated) && !dated[i+1].From.After(today) {
			note += fmt.Sprintf(" It has been out of date since %s.", dated[i+1].From.Pretty())
		} else {
			note += fmt.Sprintf(" The RBI rate has been %.2f%% only since %s.", pct, dated[i].From.Pretty())
			return note
		}
		break
	}
	for i := len(dated) - 1; i >= 0; i-- {
		if !dated[i].From.After(today) {
			return note + fmt.Sprintf(" The RBI rate has been %.2f%% since %s.", dated[i].Pct, dated[i].From.Pretty())
		}
	}
	return note
}
