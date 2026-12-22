// Package fssai decides which tier of food business licence an Indian food
// business operator needs under the Food Safety and Standards Act, 2006 and
// the Food Safety and Standards (Licensing and Registration of Food
// Businesses) Regulations, 2011 as amended in March 2026, and watches the dates
// that can suspend a licence.
//
// Every statutory threshold, fee and date lives in this file as a named
// constant with its source, and the figures are mirrored into [Params] so a
// caller can override them when the authority revises them. Confirm the current
// ones on the FoSCoS portal before you apply.
package fssai

import (
	"errors"
	"fmt"
	"strings"
)

// Where the rules below come from.
const (
	// SourceOrder is the FSSAI order of 13 March 2026: the turnover bands, in
	// force from 1 April 2026, replacing every earlier threshold or criterion.
	SourceOrder = "https://www.fssai.gov.in/upload/advisories/2026/03/69b4054bb6cd6Order%20dated%2013thMarch2026_Revised%20Turnover%20threshold.pdf"
	// SourceFAQ is the FSSAI FAQ of 27 March 2026: perpetual validity, fee for
	// any number of years, migration of older licences.
	SourceFAQ = "https://www.fssai.gov.in/upload/advisories/2026/03/69c6a23234827order_27032026.pdf"
	// SourceKindOfBusiness is the FoSCoS list updated on 1 April 2026: the tier
	// and the annual fee for each kind of business.
	SourceKindOfBusiness = "https://foscos.fssai.gov.in/assets/docs/Revised_2ndApril2026KindofBusinessEligibility.pdf"
	// SourceLicensingFAQ is FSSAI's general licensing FAQ of 21 July 2022: who is
	// an e-commerce operator (78 to 80, 117) and who files the annual return (47,
	// 95, 96). Its turnover and validity answers are older than the 2026 changes.
	SourceLicensingFAQ = "https://www.fssai.gov.in/upload/uploadfiles/files/FAQs_Licensing_Registration_26_07_2022.pdf"
	// SourceStreetVendorsAct is the 2014 Act; section 1(4) leaves out railway land.
	SourceStreetVendorsAct = "https://prsindia.org/files/bills_acts/bills_parliament/2012/Street_Vendors__Act,_2014.pdf"
	// SourceAmendment is the gazette text of 10 March 2026: regulation 2.1.7
	// (validity, deemed suspension, surrender) and 2.1.1(7) (street vendors).
	SourceAmendment = "https://taxguru.in/?p=1031206"
)

// Dates on which the rules changed.
const (
	// PerpetualRuleFrom is the day the new regulation 2.1.7 came into force.
	// Until the day before, a licence ran out on its printed date.
	PerpetualRuleFrom = "2026-03-10"
	// NoExpiryIssuedFrom is the first issue date from which FSSAI says every
	// licence and registration has no expiry date (FAQ, question 12). The
	// turnover bands and fees below apply from the same day.
	NoExpiryIssuedFrom = "2026-04-01"
)

// Turnover bands, in rupees per financial year, for applications made on or
// after 1 April 2026 (SourceOrder).
const (
	// PettyFBOTurnoverCeilingINR is the turnover up to and including which a
	// Registration is enough. One and a half crore rupees.
	PettyFBOTurnoverCeilingINR = 15_000_000.0

	// StateLicenceTurnoverCeilingINR is the turnover above which a Central
	// Licence is required instead of a State Licence. Fifty crore rupees.
	StateLicenceTurnoverCeilingINR = 500_000_000.0
)

// The bands before 1 April 2026: twelve lakh and twenty crore rupees. They are
// kept only to recognise a figure saved by an earlier version of this tool.
const (
	OldPettyFBOTurnoverCeilingINR     = 1_200_000.0
	OldStateLicenceTurnoverCeilingINR = 200_000_000.0
)

// CentralMinStatesOfOperation is the number of states of operation at which
// the head office needs a Central Licence. Operating in two or more states
// triggers it (SourceKindOfBusiness).
const CentralMinStatesOfOperation = 2

// Government fees, in rupees per year (SourceKindOfBusiness).
const (
	// FeeBasicRegistrationPerYearINR is the fee for a Registration.
	FeeBasicRegistrationPerYearINR = 100

	// FeeHawkerPerYearINR is the registration fee for a hawker, waived since
	// 28 September 2024.
	FeeHawkerPerYearINR = 0

	// FeeStateLicencePerYearINR is the State Licence fee for every kind of
	// business.
	FeeStateLicencePerYearINR = 5_000

	// FeeCentralLicencePerYearINR is the fee for a Central Licence.
	FeeCentralLicencePerYearINR = 7_500

	// FeeCentralCateringPerYearINR is the lower Central Licence fee for food
	// service in Central Government establishments and at railway stations.
	FeeCentralCateringPerYearINR = 2_000
)

// FeeTableYears is how many years the fee table is worked out for. It is not a
// limit: the fee can be paid for any number of years at once (SourceFAQ).
const FeeTableYears = 5

// Alert thresholds, in days remaining before a due date.
const (
	AlertNoticeDays   = 90
	AlertWarningDays  = 30
	AlertCriticalDays = 7
)

// LicenceNumberDigits is the length of an FSSAI registration or licence
// number.
const LicenceNumberDigits = 14

// Params holds every figure the tier decision depends on. [DefaultParams]
// fills it from the named constants above; a caller may change any field and
// pass it to [TierWith] when the authority revises a figure.
type Params struct {
	PettyFBOTurnoverCeilingINR     float64 `json:"pettyFBOTurnoverCeilingINR"`
	StateLicenceTurnoverCeilingINR float64 `json:"stateLicenceTurnoverCeilingINR"`

	CentralMinStatesOfOperation int `json:"centralMinStatesOfOperation"`

	FeeBasicRegistrationPerYearINR int `json:"feeBasicRegistrationPerYearINR"`
	FeeStateLicencePerYearINR      int `json:"feeStateLicencePerYearINR"`
	FeeCentralLicencePerYearINR    int `json:"feeCentralLicencePerYearINR"`
	FeeCentralCateringPerYearINR   int `json:"feeCentralCateringPerYearINR"`

	AlertNoticeDays   int `json:"alertNoticeDays"`
	AlertWarningDays  int `json:"alertWarningDays"`
	AlertCriticalDays int `json:"alertCriticalDays"`
}

// DefaultParams returns the figures FSSAI publishes for the licensing tiers
// since 1 April 2026. Confirm them on the FoSCoS portal before applying.
func DefaultParams() Params {
	return Params{
		PettyFBOTurnoverCeilingINR:     PettyFBOTurnoverCeilingINR,
		StateLicenceTurnoverCeilingINR: StateLicenceTurnoverCeilingINR,

		CentralMinStatesOfOperation: CentralMinStatesOfOperation,

		FeeBasicRegistrationPerYearINR: FeeBasicRegistrationPerYearINR,
		FeeStateLicencePerYearINR:      FeeStateLicencePerYearINR,
		FeeCentralLicencePerYearINR:    FeeCentralLicencePerYearINR,
		FeeCentralCateringPerYearINR:   FeeCentralCateringPerYearINR,

		AlertNoticeDays:   AlertNoticeDays,
		AlertWarningDays:  AlertWarningDays,
		AlertCriticalDays: AlertCriticalDays,
	}
}

// ErrInvalidParams reports an overridden figure set that cannot be used.
var ErrInvalidParams = errors.New("invalid thresholds")

// Validate rejects an override set that is internally inconsistent, so a typo
// in a revised figure cannot silently produce a wrong tier.
func (p Params) Validate() error {
	type check struct {
		ok  bool
		msg string
	}
	checks := []check{
		{p.PettyFBOTurnoverCeilingINR > 0, "Registration turnover limit must be above zero"},
		{p.StateLicenceTurnoverCeilingINR > p.PettyFBOTurnoverCeilingINR, "State Licence turnover limit must be above the Registration limit"},
		{p.CentralMinStatesOfOperation >= 2, "the multi-state trigger must be two states or more"},
		{p.AlertNoticeDays > p.AlertWarningDays, "the notice threshold must be further out than the warning threshold"},
		{p.AlertWarningDays > p.AlertCriticalDays, "the warning threshold must be further out than the critical threshold"},
		{p.AlertCriticalDays >= 0, "the critical threshold cannot be negative"},
	}
	for _, c := range checks {
		if !c.ok {
			return fmt.Errorf("%w: %s", ErrInvalidParams, c.msg)
		}
	}
	for _, f := range []struct {
		v    int
		name string
	}{
		{p.FeeBasicRegistrationPerYearINR, "Registration fee"},
		{p.FeeStateLicencePerYearINR, "State Licence fee"},
		{p.FeeCentralLicencePerYearINR, "Central Licence fee"},
		{p.FeeCentralCateringPerYearINR, "Central Licence fee for Central Government and railway catering"},
	} {
		if f.v < 0 {
			return fmt.Errorf("%w: %s cannot be negative", ErrInvalidParams, f.name)
		}
	}
	return nil
}

// retiredKeys are the figures an earlier version of this tool saved that no
// rule uses any more, grouped by the sentence that explains why. A data file
// that holds any of them was saved before the March 2026 changes.
var retiredKeys = []struct {
	keys []string
	why  string
}{
	{
		[]string{"feeStateFoodServicePerYearINR", "feeStateOtherFBOPerYearINR", "feeStateManufacturerSmallPerYearINR", "feeStateManufacturerLargePerYearINR"},
		"State Licence fees by kind of business (you had %s saved) are not used any more: since 1 April 2026 there is one State Licence fee of ₹5,000 a year for every kind.",
	},
	{
		[]string{"pettyFBOCapacityKgPerDay", "stateCeilingFoodMTPerDay", "dairyBasicCeilingLitresPerDay", "stateCeilingDairyLitresPerDay", "stateCeilingMilkSolidsMTPerYear", "stateFeeManufacturerBandMTPerDay", "stateFeeDairyBandLitresPerDay"},
		"Daily food, milk and milk-solids limits (you had %s saved) are not used any more: since 1 April 2026 they decide neither the tier nor the fee.",
	},
	{
		[]string{"validityMinYears", "validityMaxYears", "lateRenewalPenaltyPerDayINR"},
		"Validity in years and the late renewal fee per day (you had %s saved) are not used any more: since 10 March 2026 a licence stays valid until it is suspended, cancelled or surrendered.",
	},
}

// RetiredFigures picks out of a saved figure set the ones no rule uses any
// more. It returns nil when there are none.
func RetiredFigures(saved map[string]float64) map[string]float64 {
	var out map[string]float64
	for _, group := range retiredKeys {
		for _, k := range group.keys {
			if v, ok := saved[k]; ok {
				if out == nil {
					out = map[string]float64{}
				}
				out[k] = v
			}
		}
	}
	return out
}

// OutdatedBands names each saved turnover limit that is the published one from
// before 1 April 2026. A saved figure stays in force until the user replaces
// it, so the decision has to say that it rests on an old one.
func OutdatedBands(p Params) []string {
	return outdatedBands(p, false)
}

// outdatedBands also names any other saved limit that differs from the current
// one when the file is known to have been saved before the change.
func outdatedBands(p Params, savedBefore bool) []string {
	var out []string
	for _, b := range []struct {
		name            string
		saved, old, now float64
	}{
		{"Registration", p.PettyFBOTurnoverCeilingINR, OldPettyFBOTurnoverCeilingINR, PettyFBOTurnoverCeilingINR},
		{"State Licence", p.StateLicenceTurnoverCeilingINR, OldStateLicenceTurnoverCeilingINR, StateLicenceTurnoverCeilingINR},
	} {
		if b.saved == b.old || (savedBefore && b.saved != b.now) {
			out = append(out, fmt.Sprintf(
				"Your saved %s turnover limit of %s is out of date: since 1 April 2026 the limit is %s. The tool still uses your saved figure.",
				b.name, FormatINR(b.saved), FormatINR(b.now)))
		}
	}
	return out
}

// OutdatedNotice lists, one sentence each, the saved figures the March 2026
// changes overtook: the turnover limits still in use and the retired figures.
func OutdatedNotice(p Params, retired map[string]float64) []string {
	out := outdatedBands(p, len(retired) > 0)
	for _, group := range retiredKeys {
		var had []string
		for _, k := range group.keys {
			if v, ok := retired[k]; ok {
				had = append(had, FormatNumber(v))
			}
		}
		if len(had) > 0 {
			out = append(out, fmt.Sprintf(group.why, strings.Join(had, " / ")))
		}
	}
	return out
}

// WithCurrentBands returns the figure set with the turnover limits FSSAI
// publishes now and every other figure as it was.
func (p Params) WithCurrentBands() Params {
	p.PettyFBOTurnoverCeilingINR = PettyFBOTurnoverCeilingINR
	p.StateLicenceTurnoverCeilingINR = StateLicenceTurnoverCeilingINR
	return p
}
