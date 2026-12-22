# MSME 45-day payment clock and council case builder

A single-binary tool for a registered micro or small supplier in **India** who is waiting on money from a buyer. It puts every invoice on the statutory clock, works out the compound interest the buyer owes, and prints the paperwork — a polite reminder, a formal notice of demand, and a **working paper for a Facilitation Council case** — for you to issue and file yourself. It is part of Open MSME.

It runs on your own machine, serves a small web UI on `127.0.0.1`, keeps everything in one local JSON file, and makes no outbound connections of any kind.

## What it does

Enter each invoice once — number, date, the day the buyer accepted the goods or services, the amount, the buyer's name and GSTIN, the payment date agreed in writing if there is one, and anything received so far. The tool then shows:

- the **appointed day** for every invoice, from the day of acceptance and the forty-five day ceiling;
- a **live clock** per invoice, counting down to that day and then up past it;
- the **statutory interest** accrued per invoice and in total, as compound interest with monthly rests;
- **printable documents**: a reminder, a notice of demand citing s.15 and s.16, and a Facilitation Council working paper that assembles your Udyam number, the buyer's details, the invoice schedule, the principal and the interest onto one page, with a checklist of documents to attach.

It never sends an email, never sends a message and never files anything. It prepares documents; you issue them.

## Who it's for

Micro and small suppliers in India registered on the **Udyam** portal — job shops, fabricators, printers, consultancies, agencies, service contractors — and whoever keeps their books. Sections 15 and 16 protect micro and small enterprises only; a medium enterprise cannot rely on them.

## The regulation it implements

**The Micro, Small and Medium Enterprises Development Act 2006 — sections 15, 16 and 18.**

Under **s.15** a buyer must pay on or before the date agreed upon in writing, and *in no case shall the period agreed upon between the supplier and the buyer in writing exceed forty-five days* from the day of acceptance or deemed acceptance. With no agreement in writing the period is fifteen days.

```
appointed day = agreed date, if one was agreed in writing
              = day of acceptance + 15 days, if not
              = day of acceptance + 45 days, if the agreed date is later than that
```

Under **s.16**, once the appointed day has passed the buyer is liable to pay *compound interest with monthly rests to the supplier on that amount from the appointed day at three times of the bank rate notified by the Reserve Bank*. Those monthly rests are implemented literally:

```
annual rate       = 3 x RBI Bank Rate in force; in a month or part month where it
                    changed, the average weighted by the days at each rate
each whole month  : balance = balance x (1 + annual rate / 12)
trailing part     : balance = balance + balance x annual rate x days / 365
interest          = balance - principal
```

Monthly rests are measured from the appointed day itself, and short months are handled properly: a rest falling on 31 January lands on 28 or 29 February, never on 2 March. Section 2(b) of the Act defines the appointed day as the day immediately following the expiry of the statutory period, so interest runs from the day after the date the tool shows.

**s.18** lets a supplier refer the dispute to the Micro and Small Enterprises Facilitation Council. Since 15 October 2025 every new case is filed on the **MSME ODR portal**, <https://odr.msme.gov.in>. The older MSME Samadhaan portal only keeps the cases filed before that date. The MSMED (Amendment) Act 2026, in force since 15 October 2026, changed how councils handle a case. It did not change the 15 and 45 days or the interest rate. The tool does not track the new council steps and time limits: ask your council.

One line for buyers: a sum payable to a micro or small enterprise beyond the s.15 time limit is allowed as a deduction only in the year in which it is actually paid. For an expense of the year to 31 March 2026 that is **s.43B(h) of the Income-tax Act 1961**; from 1 April 2026 it is **s.37(2)(g) of the Income-tax Act 2025**. The notice picks the section from the invoice and acceptance dates, and names both when they fall on either side of 1 April 2026.

### The figures used

| Figure | Value | Where it comes from |
| --- | --- | --- |
| Period with no written agreement | 15 days | s.15, MSMED Act 2006 |
| Ceiling on an agreed period | 45 days | s.15, MSMED Act 2006 |
| Interest multiple | 3 × Bank Rate | s.16, MSMED Act 2006 |
| RBI Bank Rate | by date, table below | RBI press releases, `internal/clock/rates.go` |
| Part-month day basis | 365 days | day-count convention used here |
| Where a new case is filed | MSME ODR portal, from 15 October 2025 | Ministry of MSME letter of 3 October 2025, [copy](https://taxguru.in/?p=994192), and the notice on [samadhaan.msme.gov.in](https://samadhaan.msme.gov.in/MyMsme/MSEFC/MSEFC_Welcome.aspx) |
| Buyer's deduction, expense to 31 March 2026 | s.43B(h), Income-tax Act 1961 | in force for FY 2023-24 to FY 2025-26 |
| Buyer's deduction, expense from 1 April 2026 | s.37(2)(g), Income-tax Act 2025 | [gazette copy of the Act](https://egazette.gov.in/WriteReadData/2025/265620.pdf), section 37 |

| From | RBI Bank Rate | Interest (3 ×) | Source |
| --- | --- | --- | --- |
| 8 February 2023 | 6.75% | 20.25% | [RBI press release](https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid=55178) |
| 7 February 2025 | 6.50% | 19.50% | [RBI press release](https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid=59692) |
| 9 April 2025 | 6.25% | 18.75% | [RBI press release](https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid=60176) |
| 6 June 2025 | 5.75% | 17.25% | [RBI press release](https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid=60604) |
| 5 December 2025 | 5.50% | 16.50% | [RBI press release](https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid=61749) |
| 7 October 2026 | 5.75% | 17.25% | [RBI press release](https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid=63742) |
| 4 December 2026 | 6.25% | 18.75% | [RBI press release](https://www.rbi.org.in/Scripts/BS_PressReleaseDisplay.aspx?prid=64116) |

Checked on 22 December 2026. **The Bank Rate changes** whenever the Reserve Bank of India revises it. When it does, add the new rate and its first day in the tool, under *RBI Bank Rates by date*; you can also add a rate from before 8 February 2023. Days with no rate on record carry no interest, and the tool says how many there are. You can still set one Bank Rate for every delay instead.

### Records saved before the update of December 2026

Until then the tool used one Bank Rate for every delay, 6.50% unless you changed it, and stored it in your data file. That is too high for most of 2025 and 2026. Your file opens with the same figures as before. The tool shows since when your saved rate is out of date and what the interest would be at the RBI rate for each period, and one button switches to those rates. A notice you already issued does not change; compare it with a new one before you rely on it.

## Install and run

Go 1.25 or later. Standard library only — nothing to install.

```sh
git clone https://github.com/sreenivas-sadhu-prabhakara/msme-payment-clock-samadhaan.git
cd msme-payment-clock-samadhaan

# run it straight away
go run .

# or build the binary once and keep it
go build -o payment-clock .
./payment-clock

# options
./payment-clock -addr 127.0.0.1:8080 -data ./payment-clock-data.json
```

Then open <http://127.0.0.1:8080/>. Press Ctrl+C to stop.

| Flag | Default | What it does |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8080` | Address to listen on. Keep it on 127.0.0.1 so the tool stays on this machine. |
| `-data` | `./payment-clock-data.json` | Where your records are kept. |

## Where your data is stored

In the one JSON file named by `-data`, on your own machine. It holds your firm's details, any Bank Rate you entered and your invoices, written atomically (temporary file, then rename) so an interrupted save cannot truncate your records. You can read and edit it in any text editor, and backing it up means copying one file.

No account, no server, no telemetry, no analytics, no fonts or scripts from anywhere else. The only network traffic is your own browser talking to the binary on 127.0.0.1.

## Tests

```sh
gofmt -l .
go vet ./...
go test ./... -count=1
go build -o payment-clock .
```

The statutory rules live in `internal/clock` as pure functions over plain values, with table-driven tests covering both limbs of s.15 and the forty-five day cap, the monthly-rest interest (zero days, one month, several months, part months, leap years and long months), the Bank Rate on the last day of one rate and the first day of the next, rounding, Indian digit grouping, GSTIN and Udyam validation, and the content of every generated document.

## Scope and accuracy

The figures are a **working estimate from what you entered**. The appointed day can turn on whether and when a supply was accepted and on what was agreed in writing, both of which can be disputed. Interest for a part-paid invoice is computed on the principal still outstanding from the appointed day, which understates rather than overstates the claim. The Bank Rate changes; the tool charges each day at the rate it holds for that day. The Act does not say how to treat a month in which the rate changed: weighting by days is this tool's own method.

Confirm the current Bank Rate with the Reserve Bank of India, check every figure against your own books, and take professional advice before you rely on a notice of demand or make a reference to a Facilitation Council. The documents this tool prints are drafts for you to review, sign and issue; nothing is sent, emailed or filed for you.

MIT licensed.
