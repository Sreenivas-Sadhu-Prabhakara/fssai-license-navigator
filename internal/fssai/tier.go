package fssai

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// LicenceTier is one of the three levels of FSSAI authorisation a food
// business can hold.
type LicenceTier int

// The three tiers, in ascending order of scale.
const (
	TierBasicRegistration LicenceTier = iota
	TierStateLicence
	TierCentralLicence
)

// Name returns the display name of the tier as the regulations write it.
func (t LicenceTier) Name() string {
	switch t {
	case TierBasicRegistration:
		return "Basic Registration"
	case TierStateLicence:
		return "State Licence"
	case TierCentralLicence:
		return "Central Licence"
	}
	return "unknown"
}

func (t LicenceTier) String() string { return t.Name() }

// Slug returns a stable machine-readable key for the tier.
func (t LicenceTier) Slug() string {
	switch t {
	case TierBasicRegistration:
		return "basic"
	case TierStateLicence:
		return "state"
	case TierCentralLicence:
		return "central"
	}
	return "unknown"
}

// Form returns the application form prescribed for the tier.
func (t LicenceTier) Form() string {
	if t == TierBasicRegistration {
		return "Form A"
	}
	return "Form B"
}

// Authority returns the office that issues the tier.
func (t LicenceTier) Authority() string {
	switch t {
	case TierBasicRegistration:
		return "Registering Authority of the State or UT food safety department"
	case TierStateLicence:
		return "State or UT Licensing Authority (Food Safety Commissionerate)"
	case TierCentralLicence:
		return "Central Licensing Authority (FSSAI regional office)"
	}
	return ""
}

// ErrUnknownTier reports a tier slug that does not name one of the three
// tiers.
var ErrUnknownTier = errors.New("unknown licence tier")

// ParseTier reads a tier from its slug or display name.
func ParseTier(s string) (LicenceTier, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "basic", "basic registration", "registration":
		return TierBasicRegistration, nil
	case "state", "state licence", "state license":
		return TierStateLicence, nil
	case "central", "central licence", "central license":
		return TierCentralLicence, nil
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownTier, s)
}

// MarshalJSON writes the tier as its slug so stored data stays readable.
func (t LicenceTier) MarshalJSON() ([]byte, error) { return json.Marshal(t.Slug()) }

// UnmarshalJSON reads a tier written as a slug or display name.
func (t *LicenceTier) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	parsed, err := ParseTier(s)
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

// Activity is the kind of food business being run. It decides the tier together
// with turnover, and shapes the document checklist.
type Activity string

// The food business activities the questionnaire offers. The grouping follows
// the FoSCoS list of kinds of business (SourceKindOfBusiness).
const (
	ActivityManufacturer Activity = "manufacturer"
	ActivityProcessor    Activity = "processor"
	ActivityMill         Activity = "mill"
	ActivityTrader       Activity = "trader"
	ActivityRetailer     Activity = "retailer"
	ActivityRestaurant   Activity = "restaurant"
	ActivityCaterer      Activity = "caterer"
	ActivityCanteen      Activity = "canteen"
	ActivityHotel        Activity = "hotel"
	ActivityHotelStar    Activity = "hotel-star"
	ActivityHotelFive    Activity = "hotel-five-star"
	ActivityHawker       Activity = "hawker"
	ActivityStreetVendor Activity = "street-vendor"
	ActivityTransporter  Activity = "transporter"
	ActivityStorage      Activity = "storage"
	ActivityEcommerce    Activity = "ecommerce"
	ActivityImporter     Activity = "importer"
	ActivityExporter     Activity = "exporter"
)

// activityLabels names every activity in questionnaire order.
var activityLabels = []struct {
	a     Activity
	label string
}{
	{ActivityManufacturer, "Manufacturer, repacker or relabeller"},
	{ActivityProcessor, "Processor (dairy, meat, fish, oil, slaughtering)"},
	{ActivityMill, "Grain, cereal or pulse mill"},
	{ActivityTrader, "Trader, wholesaler or distributor"},
	{ActivityRetailer, "Retailer"},
	{ActivityRestaurant, "Restaurant or cloud kitchen"},
	{ActivityCaterer, "Caterer, or mid-day meal caterer"},
	{ActivityCanteen, "Canteen, club, dhaba, tea or food stall, food truck, tiffin service, boarding house or banquet hall"},
	{ActivityHotel, "Hotel without a star rating"},
	{ActivityHotelStar, "Hotel, one to four star"},
	{ActivityHotelFive, "Hotel, five star or above"},
	{ActivityHawker, "Hawker or mobile cart, not registered under the Street Vendors Act"},
	{ActivityStreetVendor, "Street vendor, cart or food truck registered under the Street Vendors Act 2014"},
	{ActivityTransporter, "Transporter"},
	{ActivityStorage, "Storage, warehouse or cold store"},
	{ActivityEcommerce, "Online food selling: own platform, website or app"},
	{ActivityImporter, "Importer"},
	{ActivityExporter, "Trader or merchant exporter"},
}

// Activities lists every activity in questionnaire order.
func Activities() []Activity {
	out := make([]Activity, 0, len(activityLabels))
	for _, l := range activityLabels {
		out = append(out, l.a)
	}
	return out
}

// Label returns the display name of the activity.
func (a Activity) Label() string {
	for _, l := range activityLabels {
		if l.a == a {
			return l.label
		}
	}
	return string(a)
}

// Makes reports whether the activity physically manufactures or processes
// food.
func (a Activity) Makes() bool {
	return a == ActivityManufacturer || a == ActivityProcessor || a == ActivityMill
}

// Serves reports whether the activity is food service.
func (a Activity) Serves() bool {
	switch a {
	case ActivityRestaurant, ActivityCaterer, ActivityCanteen, ActivityHotel,
		ActivityHotelStar, ActivityHotelFive, ActivityHawker, ActivityStreetVendor:
		return true
	}
	return false
}

// noCentralBand reports whether the FoSCoS list shows no Central Licence for
// size for this kind of business.
func (a Activity) noCentralBand() bool {
	switch a {
	case ActivityMill, ActivityCanteen, ActivityHotel, ActivityHotelStar, ActivityHawker, ActivityStreetVendor:
		return true
	}
	return false
}

// ErrUnknownActivity reports an activity outside the published list.
var ErrUnknownActivity = errors.New("unknown food business activity")

// ParseActivity reads an activity from its key.
func ParseActivity(s string) (Activity, error) {
	key := Activity(strings.ToLower(strings.TrimSpace(s)))
	for _, a := range Activities() {
		if a == key {
			return a, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownActivity, s)
}

// Input is the questionnaire answer set for one food business.
type Input struct {
	AnnualTurnoverINR float64  `json:"annualTurnoverINR"`
	Activity          Activity `json:"activity"`

	StatesOfOperation int `json:"statesOfOperation"`

	IsImporter bool `json:"isImporter"`
	IsExporter bool `json:"isExporter"`
	// IsEcommerce is selling food through the business's own website, app or
	// platform. A seller only listed on somebody else's is not an e-commerce
	// operator (SourceLicensingFAQ, questions 80 and 117).
	IsEcommerce bool `json:"isEcommerce"`
	// ExportsOffStandard is a maker's exported product that meets the importing
	// country's rules but not the FSSAI standards.
	ExportsOffStandard     bool `json:"exportsOffStandard"`
	Is100PctExportOriented bool `json:"is100PctExportOriented"`
	// MakesSpecialFood is proprietary food, health supplements and
	// nutraceuticals, non-specified food, Ayurveda Aahara or irradiation.
	MakesSpecialFood           bool `json:"makesSpecialFood"`
	OperatesAtAirportOrSeaport bool `json:"operatesAtAirportOrSeaport"`
	AtCentralGovtPremises      bool `json:"atCentralGovtPremises"`
	AtRailwayStation           bool `json:"atRailwayStation"`

	// centralByTurnover is set by TierWith when turnover itself is a reason for
	// the Central Licence, which is when proof of turnover is asked for.
	centralByTurnover bool
}

// ErrInvalidInput reports a questionnaire answer that cannot be used.
var ErrInvalidInput = errors.New("invalid questionnaire answer")

// Validate reports answers a caller should fix rather than have silently
// corrected: an unknown activity, or a negative quantity.
func (in Input) Validate() error {
	if _, err := ParseActivity(string(in.Activity)); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	if in.AnnualTurnoverINR < 0 {
		return fmt.Errorf("%w: annual turnover cannot be negative", ErrInvalidInput)
	}
	if in.StatesOfOperation < 0 {
		return fmt.Errorf("%w: states of operation cannot be negative", ErrInvalidInput)
	}
	return nil
}

// normalize clamps the answers into a usable range and folds the three
// activities that are themselves Central triggers into the matching flags, so
// that picking "Importer" as the activity cannot disagree with the importer
// checkbox. It returns the notes those corrections deserve.
func (in Input) normalize() (Input, []string) {
	var notes []string
	out := in

	if out.Activity == "" {
		out.Activity = ActivityManufacturer
		notes = append(notes, "No activity was given, so the questionnaire assumed a manufacturer.")
	}
	if out.AnnualTurnoverINR < 0 {
		out.AnnualTurnoverINR = 0
	}
	if out.StatesOfOperation < 1 {
		out.StatesOfOperation = 1
	}

	switch out.Activity {
	case ActivityImporter:
		if !out.IsImporter {
			out.IsImporter = true
			notes = append(notes, "The activity is importing, so the importer trigger was applied.")
		}
	case ActivityExporter:
		if !out.IsExporter {
			out.IsExporter = true
			notes = append(notes, "The activity is exporting, so the exporter trigger was applied.")
		}
	case ActivityEcommerce:
		if !out.IsEcommerce {
			out.IsEcommerce = true
			notes = append(notes, "The activity is e-commerce, so the e-commerce trigger was applied.")
		}
	}
	return out, notes
}

// centralPremises reports whether the business is food service in a Central
// Government establishment, or one of the kinds FoSCoS lists for railway
// stations. Those are Central at every turnover, but as a Registration in the
// lower band and at a lower licence fee above it.
func (in Input) centralPremises() bool {
	return (in.AtCentralGovtPremises && in.Activity.Serves()) ||
		(in.AtRailwayStation && (in.Activity.Serves() || in.Activity == ActivityRetailer))
}

// FeeOption is the total fee for paying a number of years at once.
type FeeOption struct {
	Years    int `json:"years"`
	TotalINR int `json:"totalINR"`
}

// Decision is the full answer: the tier, why, what to file and what it costs.
type Decision struct {
	Tier      LicenceTier `json:"tier"`
	TierName  string      `json:"tierName"`
	Form      string      `json:"form"`
	Authority string      `json:"authority"`
	// Deemed is true for a street vendor who counts as registered already and
	// files nothing with FSSAI.
	Deemed bool `json:"deemed"`
	// CentralRegistration is true for a registration given by the Central
	// authority: small food service at railway stations and in Central
	// Government establishments.
	CentralRegistration bool `json:"centralRegistration"`

	// Warnings are the reasons not to act on this answer before checking:
	// a point the official list leaves open, or an out-of-date saved figure.
	Warnings []string `json:"warnings"`

	// Reasons is the reasoning chain, in the order the rules were applied.
	Reasons []string `json:"reasons"`
	// CentralTriggers lists only the Central Licence triggers that fired.
	CentralTriggers []string `json:"centralTriggers"`

	Checklist []ChecklistItem `json:"checklist"`

	FeePerYearINR int         `json:"feePerYearINR"`
	FeeBasis      string      `json:"feeBasis"`
	FeeByYears    []FeeOption `json:"feeByYears"`

	// Notes carries the honesty caveats and any correction made to the input.
	Notes []string `json:"notes"`
}

// Tier decides the licence tier using the figures FSSAI publishes now.
func Tier(in Input) Decision { return TierWith(DefaultParams(), in) }

// TierWith decides the licence tier against a caller-supplied figure set, for
// when the authority revises a threshold or a fee.
//
// The rules, in the order they are applied:
//
//  1. A street vendor registered under the Street Vendors Act is deemed
//     registered, except on railway land, which that Act does not cover.
//  2. Any one Central Licence trigger means a Central Licence.
//  3. Food service in Central Government establishments and at railway
//     stations is Central too, as a Registration in the lower turnover band.
//  4. Otherwise the kind of business and its turnover decide.
func TierWith(p Params, in Input) Decision {
	norm, notes := in.normalize()
	norm.centralByTurnover = turnoverIsCentral(p, norm)
	d := Decision{CentralTriggers: centralTriggers(p, norm), Warnings: OutdatedBands(p)}
	small := norm.AnnualTurnoverINR <= p.PettyFBOTurnoverCeilingINR
	turnover := FormatINR(norm.AnnualTurnoverINR)
	lower := FormatINR(p.PettyFBOTurnoverCeilingINR)
	upper := FormatINR(p.StateLicenceTurnoverCeilingINR)
	fee := p.FeeCentralLicencePerYearINR
	onTop := false // the Central Licence comes on top of one for each premises

	switch {
	case len(d.CentralTriggers) > 0:
		d.Tier = TierCentralLicence
		d.Reasons = append(d.Reasons,
			"Step 1 — the Central Licence triggers are checked first, because any single one of them decides the tier.")
		d.Reasons = append(d.Reasons, d.CentralTriggers...)
		d.Reasons = append(d.Reasons,
			"Each trigger above is on its own enough, so the turnover test for the two lower tiers is not reached.")
		premises := norm
		if norm.StatesOfOperation >= p.CentralMinStatesOfOperation {
			onTop, premises.StatesOfOperation = true, 1
			notes = append(notes, fmt.Sprintf(
				"The Central Licence for working in %d states is for the head office or registered office.", norm.StatesOfOperation))
		}
		if norm.IsEcommerce && norm.Activity != ActivityEcommerce {
			onTop, premises.IsEcommerce = true, false
			notes = append(notes, "The Central Licence for selling through your own website, app or platform is taken in the e-commerce category.")
		}
		if onTop {
			own := TierWith(p, premises)
			notes = append(notes, fmt.Sprintf(
				"That licence comes on top. Each kitchen, shop, unit or store also needs its own registration or licence, judged on its kind of business and its own turnover. For one with the whole turnover above, that is: %s.",
				own.TierName))
			for _, w := range own.Warnings {
				if !slices.Contains(d.Warnings, w) {
					d.Warnings = append(d.Warnings, w)
				}
			}
		}

	case norm.Activity == ActivityStreetVendor && !norm.AtRailwayStation:
		d.Tier, d.Deemed = TierBasicRegistration, true
		d.Reasons = append(d.Reasons,
			"Street food vendors, hawkers, carts and food trucks registered under the Street Vendors Act, 2014 have counted as registered with FSSAI since 10 March 2026 (regulation 2.1.1(7)).",
			"No separate FSSAI application or fee is needed.",
			"The hygiene rules in Schedule 4 still apply.")

	case norm.centralPremises():
		d.Reasons = append(d.Reasons,
			"Step 1 — none of the triggers that mean a Central Licence at any turnover apply.",
			"Step 2 — food service in Central Government establishments, and caterers, restaurants, canteens, hawkers and petty retailers at railway stations, are handled by the Central authority.")
		if norm.Activity == ActivityStreetVendor {
			d.Reasons = append(d.Reasons,
				"The Street Vendors Act does not apply on railway land (section 1(4)), so a registration under it does not cover this place.")
		}
		if small {
			d.Tier, d.CentralRegistration = TierBasicRegistration, true
			d.Reasons = append(d.Reasons, fmt.Sprintf(
				"Annual turnover %s is up to %s, so this is a Central Registration.", turnover, lower))
		} else {
			d.Tier = TierCentralLicence
			fee = p.FeeCentralCateringPerYearINR
			d.Reasons = append(d.Reasons, fmt.Sprintf(
				"Annual turnover %s is above %s, so this is a Central Licence, at a lower fee.", turnover, lower))
		}

	default:
		d.Reasons = append(d.Reasons, "Step 1 — none of the Central Licence triggers apply.")
		d.Reasons = append(d.Reasons, centralCleared(p, norm)...)
		d.Reasons = append(d.Reasons, "Step 2 — the kind of business and its turnover decide between the two lower tiers.")
		switch {
		case norm.Activity == ActivityCaterer:
			d.Tier = TierStateLicence
			d.Reasons = append(d.Reasons, fmt.Sprintf(
				"A caterer needs a State Licence at any turnover up to %s. Registration is not open to caterers, however small.", upper))
		case norm.Activity == ActivityMill:
			d.Tier = TierStateLicence
			d.Reasons = append(d.Reasons,
				"A grain, cereal or pulse mill takes a State Licence, with no upper turnover limit.")
			if small {
				d.Warnings = append(d.Warnings, fmt.Sprintf(
					"Confirm this on FoSCoS. The official list gives mills a State Licence \"without any limit on turnover\", but its Registration row for turnover up to %s has no exception for mills. It can be read either way.", lower))
			}
		case norm.Activity == ActivityHotelStar:
			d.Tier = TierStateLicence
			d.Reasons = append(d.Reasons, "A hotel of up to four stars takes a State Licence.")
			if small {
				d.Warnings = append(d.Warnings, fmt.Sprintf(
					"Confirm this on FoSCoS. The official list gives hotels up to four stars a State Licence, and hotels with turnover up to %s a Registration. It does not say which applies to a star hotel that small.", lower))
			}
		case small:
			d.Tier = TierBasicRegistration
			d.Reasons = append(d.Reasons, fmt.Sprintf(
				"Annual turnover %s is within the %s limit, so a Registration is enough.", turnover, lower))
		default:
			d.Tier = TierStateLicence
			d.Reasons = append(d.Reasons, fmt.Sprintf(
				"Annual turnover %s is above the %s Registration limit, so a State Licence applies.", turnover, lower))
		}
		if norm.Activity == ActivityHawker && !small {
			d.Warnings = append(d.Warnings, fmt.Sprintf(
				"Confirm this on FoSCoS. For hawkers the official list shows only a Registration, for turnover up to %s.", lower))
		}
		if norm.Activity.noCentralBand() && norm.Activity != ActivityMill && norm.AnnualTurnoverINR > p.StateLicenceTurnoverCeilingINR {
			d.Warnings = append(d.Warnings, fmt.Sprintf(
				"Confirm this on FoSCoS. The order of 13 March 2026 puts turnover above %s under a Central Licence, but the official list shows no Central Licence for size for this kind of business.", upper))
		}
	}

	d.TierName, d.Form, d.Authority = d.Tier.Name(), d.Tier.Form(), d.Tier.Authority()
	switch {
	case d.Deemed:
		d.TierName, d.Form, d.Authority = "Deemed registered", "No FSSAI application", "local body that registered you as a street vendor"
	case d.CentralRegistration:
		d.TierName, d.Authority = "Central Registration", "Central authority (FSSAI)"
	}
	d.FeePerYearINR, d.FeeBasis = feePerYear(p, d, norm, fee)
	if onTop {
		d.FeeBasis += " That is for the Central Licence alone. Each kitchen, shop, unit or store pays for its own as well."
	}
	d.FeeByYears = feeByYears(d.FeePerYearINR)
	d.Checklist = checklistFor(d, norm)
	d.Notes = append(notes, tierNotes(d, norm)...)
	return d
}

// centralTriggers collects every trigger that means a Central Licence whatever
// the kind of business is. All of them are collected rather than the first,
// because the explanation is the point of the tool.
func centralTriggers(p Params, in Input) []string {
	var t []string
	if in.centralByTurnover {
		t = append(t, fmt.Sprintf(
			"Annual turnover %s is above the %s ceiling for a State Licence.",
			FormatINR(in.AnnualTurnoverINR), FormatINR(p.StateLicenceTurnoverCeilingINR)))
	}
	if in.IsImporter {
		t = append(t, "The business imports food articles, and every importer is centrally licensed.")
	}
	if !in.Activity.Makes() && (in.IsExporter || in.ExportsOffStandard) {
		t = append(t, "The business exports food articles made by others, and trader or merchant exporters are centrally licensed.")
	}
	if in.Activity.Makes() && in.ExportsOffStandard {
		t = append(t, "A manufacturer whose exported product meets the importing country's rules but not the FSSAI standards is centrally licensed for it.")
	}
	if in.Is100PctExportOriented {
		t = append(t, "A 100% export oriented unit is centrally licensed whatever its turnover.")
	}
	if in.IsEcommerce {
		t = append(t, "The business sells food through its own website, app or online platform. That makes it an e-commerce food business operator, which is centrally licensed.")
	}
	if in.MakesSpecialFood {
		t = append(t, "Proprietary food, health supplements and nutraceuticals, non-specified food, Ayurveda Aahara and food irradiation are centrally licensed whatever the turnover.")
	}
	if in.Activity == ActivityHotelFive {
		t = append(t, "A hotel of five stars or above is centrally licensed.")
	}
	if in.StatesOfOperation >= p.CentralMinStatesOfOperation {
		t = append(t, fmt.Sprintf(
			"The business operates in %d states, and from %d states upward the head office needs a Central Licence.",
			in.StatesOfOperation, p.CentralMinStatesOfOperation))
	}
	if in.OperatesAtAirportOrSeaport {
		t = append(t, "The premises are inside an airport or seaport, which is centrally licensed.")
	}
	if in.AtCentralGovtPremises && !in.Activity.Serves() {
		t = append(t, "Storage, wholesale, retail, distribution and similar food business on the premises of a Central Government agency is centrally licensed.")
	}
	return t
}

// turnoverIsCentral reports whether turnover on its own means a Central
// Licence: above the State limit, in a kind of business that has a Central
// band.
func turnoverIsCentral(p Params, in Input) bool {
	return in.AnnualTurnoverINR > p.StateLicenceTurnoverCeilingINR &&
		!in.Activity.noCentralBand() && !in.centralPremises()
}

// centralCleared explains, trigger by trigger, why no Central Licence is
// needed. It is the other half of the reasoning chain.
func centralCleared(p Params, in Input) []string {
	turnover := fmt.Sprintf("Annual turnover %s is at or below the %s Central Licence threshold.",
		FormatINR(in.AnnualTurnoverINR), FormatINR(p.StateLicenceTurnoverCeilingINR))
	if in.Activity.noCentralBand() {
		turnover = "The official list shows no Central Licence for size for this kind of business."
	}
	exports := "Not an importer, not an exporter and not a 100% export oriented unit."
	if in.IsExporter {
		exports = "Exports what it makes. That is a Central Licence only for a product that does not meet the FSSAI standards; a product that does is placed by turnover."
	}
	c := []string{
		turnover,
		exports,
		"Does not sell through its own website, app or platform (being listed on somebody else's does not count), and makes no proprietary food, supplement or other food that is always centrally licensed.",
		fmt.Sprintf("Operating in %s, below the %d-state trigger.",
			plural(in.StatesOfOperation, "state"), p.CentralMinStatesOfOperation),
		"The premises are not inside an airport or seaport or with a Central Government agency.",
	}
	if in.AtRailwayStation {
		c = append(c, "At a railway station the Central rule names only caterers, restaurants, canteens, hawkers and petty retailers, so this business is placed like any other.")
	}
	return c
}

// feePerYear returns the government fee for one year and the sentence that
// explains which fee was used. central is the Central Licence fee that applies.
func feePerYear(p Params, d Decision, in Input, central int) (int, string) {
	switch {
	case d.Deemed:
		return 0, "No FSSAI fee: a vendor registered under the Street Vendors Act counts as registered."
	case d.Tier == TierBasicRegistration && in.Activity == ActivityHawker && !d.CentralRegistration:
		return FeeHawkerPerYearINR, "Registration as a hawker: the fee has been waived since 28 September 2024."
	case d.Tier == TierBasicRegistration:
		return p.FeeBasicRegistrationPerYearINR, fmt.Sprintf(
			"%s, %s a year.", d.TierName, FormatINR(float64(p.FeeBasicRegistrationPerYearINR)))
	case d.Tier == TierStateLicence:
		return p.FeeStateLicencePerYearINR, fmt.Sprintf(
			"State Licence, %s a year: one fee for every kind of business.", FormatINR(float64(p.FeeStateLicencePerYearINR)))
	}
	return central, fmt.Sprintf("Central Licence, %s a year.", FormatINR(float64(central)))
}

// feeByYears works out the total for paying one or more years at once.
func feeByYears(perYear int) []FeeOption {
	var out []FeeOption
	for y := 1; y <= FeeTableYears; y++ {
		out = append(out, FeeOption{Years: y, TotalINR: perYear * y})
	}
	return out
}

// tierNotes returns the honesty caveats that belong with every answer, plus
// the ones specific to this tier and activity.
func tierNotes(d Decision, in Input) []string {
	notes := []string{
		"These are the rules for applications made on or after 1 April 2026. FSSAI revises fees and turnover limits from time to time: confirm the current figures and your eligibility on the FoSCoS portal before you apply.",
		"This tool works out which tier to apply for and what to carry. It does not file anything on your behalf.",
	}
	if d.Deemed {
		return notes
	}
	notes = append(notes,
		"There is no expiry date and no renewal. What can stop you is a missed annual fee: the registration or licence then counts as suspended, and no food business may be done until it is paid.")
	if d.Tier != TierBasicRegistration {
		if in.Activity.Makes() || in.IsImporter {
			notes = append(notes, "Licence holders who make, repack, relabel or import food also file an annual return by 31 May. Missing it suspends the licence in the same way.")
		} else {
			notes = append(notes, "Licence holders who make, repack, relabel or import food also file an annual return by 31 May. If you do any of that beside your main business, check on FoSCoS whether you must file.")
		}
	}
	notes = append(notes,
		"Already hold an older State or Central Licence and now fall in a lower tier? You can move on FoSCoS by a self-declaration: no fee, no approval, the same number, and fees already paid are adjusted. FSSAI has not named a last date.")
	switch {
	case d.Tier == TierBasicRegistration:
		notes = append(notes, "A Registration stops being enough once turnover crosses the limit; at that point you must move up to a licence.")
	case d.Tier == TierStateLicence:
		notes = append(notes, "A second state, importing, or exporting as a trader brings in a Central Licence.")
	}
	if in.Activity == ActivityTrader || in.Activity == ActivityRetailer {
		notes = append(notes, "If you relabel or repack goods made by someone else, you are treated as a manufacturer for licensing and need that manufacturer's no-objection certificate.")
	}
	if in.Is100PctExportOriented {
		notes = append(notes, "The official list describes the 100% export oriented unit as one that makes food only for export, that does not meet the FSSAI standards. If your product meets them, ask on FoSCoS which kind of business to pick.")
	}
	return notes
}
