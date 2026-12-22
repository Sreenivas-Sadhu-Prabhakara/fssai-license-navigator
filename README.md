# FSSAI License Navigator

A free, single-binary tool that works out which FSSAI tier a food business needs — **Registration**, **State Licence** or **Central Licence** — tells you exactly which rule put you there, lists the documents to carry, prices the government fee, and watches the dates that can suspend a licence. Part of [Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/).

It runs on your own machine, serves a small web interface from the binary itself, and stores everything in one local JSON file.

**Changed in December 2026.** The rules changed on 10 March and 1 April 2026: higher turnover limits, no more daily output limits, one State Licence fee, and no expiry date. Earlier versions of this tool used the old rules. See [If you used an earlier version](#if-you-used-an-earlier-version).

## What it does

Answer a short questionnaire — annual turnover, what the business does, how many states you operate in, and whether any special case applies (imports, exports, selling food on your own website or app, airport or seaport, railway station, Central Government premises, proprietary food or supplements). The tool returns:

- **the tier**, with the form to file it in (Form A for a registration, Form B for a licence) and the authority that issues it;
- **the reasoning chain** — every rule that applied and every one that did not, quoting the figure each answer was compared against, and a warning where the official list leaves a point open;
- **the document checklist** for that tier and that kind of business, exportable as CSV;
- **the government fee**, for one year and for paying several years at once;
- **a watchdog** over the licences you save: the annual fee date, the annual return date and, on older licences, the printed "valid up to" date, sorted by urgency, with alerts at 90, 30 and 7 days.

Being told "State Licence" is not useful on its own. Being told *"a caterer needs a State Licence at any turnover up to ₹50 crore"* is something you can check and act on. That explanation is the point of the tool.

## Who it's for

Food manufacturers, processors, traders, wholesalers, retailers, restaurants, caterers, transporters, cold stores, home kitchens and cloud kitchens in **India** — the small operators without a consultant on retainer, who most often apply for the wrong tier, or miss a fee because nobody was watching the date. It is just as useful if you already hold a licence: growing turnover, a second state or a first export can move you into a different tier underneath you.

## The regulation

The tiers come from the **Food Safety and Standards Act, 2006** and the **Food Safety and Standards (Licensing and Registration of Food Businesses) Regulations, 2011**, as amended on 10 March 2026. Applications are filed on **FoSCoS**, the Food Safety Compliance System operated by the Food Safety and Standards Authority of India.

The rules are applied in this order:

1. **Deemed registered** — a street vendor registered under the Street Vendors Act, 2014 files nothing with FSSAI. That Act does not cover railway land, so a vendor at a station follows rule 3.
2. **Central Licence at any turnover** — importers; trader or merchant exporters; makers whose exported product does not meet FSSAI standards; 100% export oriented units; selling food through your own website, app or platform (an extra licence on top of the kitchen's or shop's own; being listed on somebody else's platform does not count); proprietary food, health supplements and nutraceuticals, non-specified food, Ayurveda Aahara and irradiation; five-star hotels; premises in an airport or seaport; storage, wholesale, retail and distribution on Central Government premises; and one extra licence for the head office of a business in two or more states.
3. **Food service on Central Government premises, and caterers, restaurants, canteens, hawkers and petty retailers at railway stations** — Central Registration up to ₹1.5 crore, Central Licence above.
4. **Everyone else by kind and turnover** — Registration up to ₹1.5 crore, State Licence above that up to ₹50 crore, Central Licence above ₹50 crore. Caterers need at least a State Licence. Mills and hotels of one to four stars take a State Licence. Canteens, dhabas, stalls, hotels and mills have no Central Licence for size.

## Install and run

One binary, no dependencies outside the Go standard library. With Go 1.25 or later:

```sh
# build it once, then run the binary anywhere
go build -o fssai-license-navigator .
./fssai-license-navigator

# or run it straight from the source directory
go run .

# choose a different port or data file
./fssai-license-navigator -addr 127.0.0.1:8137 -data ~/licences.json
```

Then open <http://127.0.0.1:8080/>.

| Flag | Default | Meaning |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8080` | Address to listen on. Loopback only, so the tool is not reachable from your network. |
| `-data` | `./fssai-license-navigator-data.json` | Path to the local data file. |

Run the tests with `go test ./...`.

## Where your data is stored

In the single JSON file named by `-data`, holding the licences you saved and any limit or fee you corrected. The path is printed when the tool starts and shown in the interface. Back it up by copying that one file.

Nothing else leaves your machine. The interface is embedded in the binary, the tool binds to the loopback address, and it makes **no outbound network calls** — no account, no telemetry, no analytics, no third-party scripts or fonts. The data file is written to a temporary file and renamed into place, so an interrupted write cannot corrupt what you already had.

## If you used an earlier version

- **Saved licences open as they were.** The date you saved shows as the printed "valid up to" date. If it fell before 10 March 2026 the licence is shown as run out, as the rule then was. From that day on it is no longer called expired: the tool tells you to check it on FoSCoS. Use **Change** to add the annual fee due date. If you had to make up a "valid up to" date for a licence issued on or after 1 April 2026, use **Change** to save its issue date and clear that date.
- **The late fee is no longer added up.** ₹100 a day belonged to the old renewal rule.
- **Saved figures are not changed for you.** If you ever pressed "Use these figures", your file still holds the old turnover limits (₹12 lakh and ₹20 crore) and the tool keeps using them. It says so beside the answer, and **Use the current figures** replaces them in one step. The old State Licence fees and daily output limits have no place in the new rules, so they are listed there but not used.

## The rules it implements

Every figure is a named constant in one place (`internal/fssai/params.go`), and the limits, fees and alerts can be corrected inside the tool if the authority revises them.

| Rule | Value used | In force | Source |
| --- | --- | --- | --- |
| Registration | turnover up to ₹1.5 crore | applications from 1 April 2026 | [FSSAI order, 13 March 2026][order] |
| State Licence | above ₹1.5 crore, up to ₹50 crore | applications from 1 April 2026 | [FSSAI order, 13 March 2026][order] |
| Central Licence | above ₹50 crore | applications from 1 April 2026 | [FSSAI order, 13 March 2026][order] |
| Limits before that | ₹12 lakh and ₹20 crore, with daily output limits | until 31 March 2026 | replaced by the [same order][order], paragraph 4 |
| Kinds of business with their own rule | listed under "The regulation" above | list updated 1 April 2026 | [FoSCoS kind of business list][kob] |
| Registration fee | ₹100 a year; hawkers nil since 28 September 2024 | list updated 1 April 2026 | [FoSCoS kind of business list][kob] |
| State Licence fee | ₹5,000 a year for every kind | list updated 1 April 2026 | [FoSCoS kind of business list][kob] |
| Central Licence fee | ₹7,500 a year; ₹2,000 for food service on Central Government premises and at railway stations | list updated 1 April 2026 | [FoSCoS kind of business list][kob] |
| Paying the fee | any number of years at once, at any time of the year; no refund on surrender | 10 March 2026 | [FSSAI FAQ, 27 March 2026][faq]; [gazette text, regulation 2.1.7][gazette] |
| Validity | until suspended, cancelled or surrendered | regulation from 10 March 2026; every licence issued from 1 April 2026 | [gazette text][gazette]; [FSSAI FAQ][faq], questions 4 and 12 |
| Missed annual fee or return | licence or registration deemed suspended, no food business meanwhile | 10 March 2026 | [gazette text, regulation 2.1.7(2)][gazette] |
| Annual return | 31 May, for licence holders who make, repack, relabel or import; not for registrations, trade or food service | yearly | [FSSAI licensing FAQ, 21 July 2022][faq22], questions 47, 95 and 96 |
| E-commerce | whoever runs the platform, or sells on their own; not a seller listed on somebody else's | licence from the list updated 1 April 2026 | [FSSAI licensing FAQ, 21 July 2022][faq22], questions 78 to 80 and 117 |
| Extra licence for a head office | each premises still needs its own, judged on its own turnover | — | [FSSAI licensing FAQ, 21 July 2022][faq22], question 31 |
| Street vendors under the 2014 Act | deemed registered; Schedule 4 hygiene rules still apply | 10 March 2026 | [gazette text, regulation 2.1.1(7)][gazette]; railway land left out by [section 1(4) of the 2014 Act][svact] |
| Moving an older licence to a lower tier | self-declaration on FoSCoS, no fee, same number | no last date named | [FSSAI FAQ][faq], questions 2, 6, 7, 10 and 11 |
| Alerts | 90, 30 and 7 days before a due date | — | this tool's own choice |

[order]: https://www.fssai.gov.in/upload/advisories/2026/03/69b4054bb6cd6Order%20dated%2013thMarch2026_Revised%20Turnover%20threshold.pdf
[faq]: https://www.fssai.gov.in/upload/advisories/2026/03/69c6a23234827order_27032026.pdf
[kob]: https://foscos.fssai.gov.in/assets/docs/Revised_2ndApril2026KindofBusinessEligibility.pdf
[gazette]: https://taxguru.in/?p=1031206
[faq22]: https://www.fssai.gov.in/upload/uploadfiles/files/FAQs_Licensing_Registration_26_07_2022.pdf
[svact]: https://prsindia.org/files/bills_acts/bills_parliament/2012/Street_Vendors__Act,_2014.pdf

## Scope and accuracy

What the tool could not settle, and says so on screen:

- **An older licence that reaches its printed date.** FSSAI's FAQ says renewal is not required. One adviser writes that an older licence needs one last renewal first. No FSSAI text settling this was found, so the tool tells you to check on FoSCoS before that date.
- **The annual fee due date.** No official text giving it was found. You enter the date FoSCoS shows. The tool prints no late-fee amount for the annual fee.
- **Mills and star hotels with turnover up to ₹1.5 crore**, and hawkers above it. The official list can be read more than one way. The tool answers State Licence and asks you to confirm.
- **Canteens, dhabas, stalls and hotels above ₹50 crore.** The order says Central, the list shows only State. The tool answers State Licence and asks you to confirm.
- **The document checklist** was not checked against the current official one. It also varies by state, by food category and by the kind of entity you are.

Anganwadi centres are not covered. FSSAI revises fees and limits from time to time.

This is a planning aid. It is not legal advice, it is not a filing service, and it does not submit anything to FSSAI on your behalf. Confirm your eligibility, the current fee and the required documents on the official FoSCoS portal, or with your state's Food Safety Commissionerate, before you apply or pay.

MIT licensed.
