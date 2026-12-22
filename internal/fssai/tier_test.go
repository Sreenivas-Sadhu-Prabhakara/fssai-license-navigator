package fssai

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// base is a small single-state trader, the least demanding answer set. Each
// test copies it and changes only the field under test.
func base() Input {
	return Input{
		AnnualTurnoverINR: 500_000,
		Activity:          ActivityTrader,
		StatesOfOperation: 1,
	}
}

func withInput(f func(in *Input)) Input {
	in := base()
	f(&in)
	return in
}

func TestTierThresholds(t *testing.T) {
	tests := []struct {
		name string
		in   Input
		want LicenceTier
	}{
		{"small trader", base(), TierBasicRegistration},
		{"zero turnover", withInput(func(in *Input) { in.AnnualTurnoverINR = 0 }), TierBasicRegistration},
		{"above the old twelve lakh limit", withInput(func(in *Input) { in.AnnualTurnoverINR = 3_000_000 }), TierBasicRegistration},
		{"exactly 1.5 crore", withInput(func(in *Input) { in.AnnualTurnoverINR = 15_000_000 }), TierBasicRegistration},
		{"one rupee over 1.5 crore", withInput(func(in *Input) { in.AnnualTurnoverINR = 15_000_001 }), TierStateLicence},
		{"above the old twenty crore limit", withInput(func(in *Input) { in.AnnualTurnoverINR = 300_000_000 }), TierStateLicence},
		{"exactly 50 crore", withInput(func(in *Input) { in.AnnualTurnoverINR = 500_000_000 }), TierStateLicence},
		{"one rupee over 50 crore", withInput(func(in *Input) { in.AnnualTurnoverINR = 500_000_001 }), TierCentralLicence},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Tier(tt.in).Tier; got != tt.want {
				t.Errorf("Tier() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestTierByKindOfBusiness checks the FoSCoS list of 1 April 2026 kind by kind,
// in the lower, middle and upper turnover band.
func TestTierByKindOfBusiness(t *testing.T) {
	const R, S, C = TierBasicRegistration, TierStateLicence, TierCentralLicence
	tests := []struct {
		name string
		set  func(in *Input)
		want [3]LicenceTier
		warn [3]bool
		fee  [3]int
	}{
		{"manufacturer", func(in *Input) { in.Activity = ActivityManufacturer }, [3]LicenceTier{R, S, C}, [3]bool{}, [3]int{100, 5000, 7500}},
		{"dairy or meat processor", func(in *Input) { in.Activity = ActivityProcessor }, [3]LicenceTier{R, S, C}, [3]bool{}, [3]int{100, 5000, 7500}},
		{"mill", func(in *Input) { in.Activity = ActivityMill }, [3]LicenceTier{S, S, S}, [3]bool{true, false, false}, [3]int{5000, 5000, 5000}},
		{"restaurant", func(in *Input) { in.Activity = ActivityRestaurant }, [3]LicenceTier{R, S, C}, [3]bool{}, [3]int{100, 5000, 7500}},
		{"caterer", func(in *Input) { in.Activity = ActivityCaterer }, [3]LicenceTier{S, S, C}, [3]bool{}, [3]int{5000, 5000, 7500}},
		{"canteen", func(in *Input) { in.Activity = ActivityCanteen }, [3]LicenceTier{R, S, S}, [3]bool{false, false, true}, [3]int{100, 5000, 5000}},
		{"hotel without stars", func(in *Input) { in.Activity = ActivityHotel }, [3]LicenceTier{R, S, S}, [3]bool{false, false, true}, [3]int{100, 5000, 5000}},
		{"star hotel", func(in *Input) { in.Activity = ActivityHotelStar }, [3]LicenceTier{S, S, S}, [3]bool{true, false, true}, [3]int{5000, 5000, 5000}},
		{"five star hotel", func(in *Input) { in.Activity = ActivityHotelFive }, [3]LicenceTier{C, C, C}, [3]bool{}, [3]int{7500, 7500, 7500}},
		{"hawker", func(in *Input) { in.Activity = ActivityHawker }, [3]LicenceTier{R, S, S}, [3]bool{false, true, true}, [3]int{0, 5000, 5000}},
		{"storage", func(in *Input) { in.Activity = ActivityStorage }, [3]LicenceTier{R, S, C}, [3]bool{}, [3]int{100, 5000, 7500}},
		{"supplement maker", func(in *Input) { in.Activity = ActivityManufacturer; in.MakesSpecialFood = true }, [3]LicenceTier{C, C, C}, [3]bool{}, [3]int{7500, 7500, 7500}},
		{"maker exporting to FSSAI standards", func(in *Input) { in.Activity = ActivityManufacturer; in.IsExporter = true }, [3]LicenceTier{R, S, C}, [3]bool{}, [3]int{100, 5000, 7500}},
		{"maker exporting off standard", func(in *Input) { in.Activity = ActivityManufacturer; in.ExportsOffStandard = true }, [3]LicenceTier{C, C, C}, [3]bool{}, [3]int{7500, 7500, 7500}},
		{"trader exporting", func(in *Input) { in.IsExporter = true }, [3]LicenceTier{C, C, C}, [3]bool{}, [3]int{7500, 7500, 7500}},
		{"caterer at a railway station", func(in *Input) { in.Activity = ActivityCaterer; in.AtRailwayStation = true }, [3]LicenceTier{R, C, C}, [3]bool{}, [3]int{100, 2000, 2000}},
		{"canteen on Central Government premises", func(in *Input) { in.Activity = ActivityCanteen; in.AtCentralGovtPremises = true }, [3]LicenceTier{R, C, C}, [3]bool{}, [3]int{100, 2000, 2000}},
		{"store on Central Government premises", func(in *Input) { in.Activity = ActivityStorage; in.AtCentralGovtPremises = true }, [3]LicenceTier{C, C, C}, [3]bool{}, [3]int{7500, 7500, 7500}},
		{"store at a railway station", func(in *Input) { in.Activity = ActivityStorage; in.AtRailwayStation = true }, [3]LicenceTier{R, S, C}, [3]bool{}, [3]int{100, 5000, 7500}},
	}
	for _, tt := range tests {
		for i, turnover := range []float64{15_000_000, 500_000_000, 500_000_001} {
			d := Tier(withInput(func(in *Input) { in.AnnualTurnoverINR = turnover; tt.set(in) }))
			if d.Tier != tt.want[i] || (len(d.Warnings) > 0) != tt.warn[i] || d.FeePerYearINR != tt.fee[i] {
				t.Errorf("%s at %s = %v, fee %d, warnings %v; want %v, fee %d, warned %v",
					tt.name, FormatINR(turnover), d.Tier, d.FeePerYearINR, d.Warnings, tt.want[i], tt.fee[i], tt.warn[i])
			}
			if len(d.Warnings) > 0 && !strings.Contains(d.Checklist[0].Note, d.Warnings[0]) {
				t.Errorf("%s: the warning does not reach the exported checklist", tt.name)
			}
		}
	}
}

func TestCentralRegistrationIsNamed(t *testing.T) {
	d := Tier(withInput(func(in *Input) { in.Activity = ActivityCanteen; in.AtRailwayStation = true }))
	if d.TierName != "Central Registration" || d.Form != "Form A" || !strings.Contains(d.Authority, "Central") {
		t.Errorf("got %q, %q, %q", d.TierName, d.Form, d.Authority)
	}
	if !strings.Contains(d.Checklist[0].Document, "Central Registration") {
		t.Errorf("checklist starts with %q", d.Checklist[0].Document)
	}
}

func TestRegisteredStreetVendorIsDeemedRegistered(t *testing.T) {
	d := Tier(withInput(func(in *Input) { in.Activity = ActivityStreetVendor }))
	if !d.Deemed || d.TierName != "Deemed registered" || d.FeePerYearINR != 0 || len(d.Checklist) != 1 {
		t.Errorf("got %+v", d)
	}
	if !containsSubstring(d.Reasons, "Schedule 4") {
		t.Error("the hygiene rules still apply and should be named")
	}
}

func TestSecondStateSaysWhatEachPremisesNeeds(t *testing.T) {
	d := Tier(withInput(func(in *Input) { in.Activity = ActivityCaterer; in.StatesOfOperation = 2 }))
	if d.Tier != TierCentralLicence || !containsSubstring(d.Notes, "that is: State Licence.") {
		t.Errorf("tier %v, notes %v", d.Tier, d.Notes)
	}
	if !strings.Contains(d.FeeBasis, "Central Licence alone") {
		t.Errorf("fee basis %q reads as the whole cost", d.FeeBasis)
	}
	// An open point about the premises is not lost behind the head office.
	mill := Tier(withInput(func(in *Input) { in.Activity = ActivityMill; in.StatesOfOperation = 2 }))
	if len(mill.Warnings) != 1 {
		t.Errorf("warnings = %v, want the mill's", mill.Warnings)
	}
}

// FSSAI's FAQ, questions 80 and 117: selling on your own site needs the
// e-commerce licence as well as the kitchen's own; being listed does not.
func TestOwnWebsiteComesOnTopOfTheKitchen(t *testing.T) {
	d := Tier(withInput(func(in *Input) { in.Activity = ActivityRestaurant; in.IsEcommerce = true }))
	if d.Tier != TierCentralLicence || !containsSubstring(d.Notes, "that is: Basic Registration.") || !strings.Contains(d.FeeBasis, "Central Licence alone") {
		t.Errorf("tier %v, fee basis %q, notes %v", d.Tier, d.FeeBasis, d.Notes)
	}
	platform := Tier(withInput(func(in *Input) { in.Activity = ActivityEcommerce }))
	if containsSubstring(platform.Notes, "comes on top") {
		t.Errorf("a platform has no kitchen of its own: %v", platform.Notes)
	}
}

// Section 1(4) of the Street Vendors Act leaves out railway land, and FoSCoS
// lists hawkers at railway stations under the Central authority.
func TestStreetVendorAtARailwayStationIsNotDeemedRegistered(t *testing.T) {
	d := Tier(withInput(func(in *Input) { in.Activity = ActivityStreetVendor; in.AtRailwayStation = true }))
	if d.Deemed || !d.CentralRegistration || d.FeePerYearINR != 100 || !containsSubstring(d.Reasons, "railway land") {
		t.Errorf("got %+v", d)
	}
}

func TestAnswerSaysWhenASavedLimitIsOutOfDate(t *testing.T) {
	p := DefaultParams()
	p.PettyFBOTurnoverCeilingINR = OldPettyFBOTurnoverCeilingINR
	d := TierWith(p, withInput(func(in *Input) { in.AnnualTurnoverINR = 3_000_000 }))
	if d.Tier != TierStateLicence || !containsSubstring(d.Warnings, "₹12,00,000 is out of date") {
		t.Errorf("tier %v, warnings %v", d.Tier, d.Warnings)
	}
}

func TestTierCentralTriggers(t *testing.T) {
	tests := []struct {
		name        string
		in          Input
		wantTrigger string
	}{
		{"importer", withInput(func(in *Input) { in.IsImporter = true }), "imports food articles"},
		{"exporter", withInput(func(in *Input) { in.IsExporter = true }), "exports food articles"},
		{"export oriented unit", withInput(func(in *Input) { in.Is100PctExportOriented = true }), "100% export oriented unit"},
		{"e-commerce operator", withInput(func(in *Input) { in.IsEcommerce = true }), "e-commerce food business operator"},
		{"two states", withInput(func(in *Input) { in.StatesOfOperation = 2 }), "operates in 2 states"},
		{"many states", withInput(func(in *Input) { in.StatesOfOperation = 9 }), "operates in 9 states"},
		{"airport or seaport premises", withInput(func(in *Input) { in.OperatesAtAirportOrSeaport = true }), "inside an airport or seaport"},
		{"turnover over fifty crore", withInput(func(in *Input) { in.AnnualTurnoverINR = 600_000_000 }), "above the ₹50,00,00,000 ceiling"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Tier(tt.in)
			if d.Tier != TierCentralLicence {
				t.Fatalf("Tier() = %v, want Central Licence", d.Tier)
			}
			if len(d.CentralTriggers) != 1 {
				t.Fatalf("CentralTriggers = %v, want exactly one", d.CentralTriggers)
			}
			if !strings.Contains(d.CentralTriggers[0], tt.wantTrigger) {
				t.Errorf("trigger %q does not mention %q", d.CentralTriggers[0], tt.wantTrigger)
			}
			if !containsSubstring(d.Reasons, tt.wantTrigger) {
				t.Errorf("reasons %v do not mention %q", d.Reasons, tt.wantTrigger)
			}
		})
	}
}

func TestTierReportsEveryTriggerThatFires(t *testing.T) {
	in := withInput(func(in *Input) {
		in.AnnualTurnoverINR = 600_000_000
		in.IsImporter = true
		in.IsExporter = true
		in.StatesOfOperation = 4
		in.OperatesAtAirportOrSeaport = true
	})
	d := Tier(in)
	if d.Tier != TierCentralLicence {
		t.Fatalf("Tier() = %v, want Central Licence", d.Tier)
	}
	if len(d.CentralTriggers) != 5 {
		t.Errorf("CentralTriggers = %d, want 5: %v", len(d.CentralTriggers), d.CentralTriggers)
	}
}

func TestTierSingleStateDoesNotTriggerCentral(t *testing.T) {
	for _, states := range []int{-3, 0, 1} {
		in := withInput(func(in *Input) { in.StatesOfOperation = states })
		d := Tier(in)
		if d.Tier != TierBasicRegistration {
			t.Errorf("StatesOfOperation=%d: Tier() = %v, want Basic Registration (triggers %v)",
				states, d.Tier, d.CentralTriggers)
		}
	}
}

func TestTierFoldsActivityIntoTriggers(t *testing.T) {
	tests := []struct {
		activity Activity
		wantNote string
	}{
		{ActivityImporter, "importer trigger"},
		{ActivityExporter, "exporter trigger"},
		{ActivityEcommerce, "e-commerce trigger"},
	}
	for _, tt := range tests {
		t.Run(string(tt.activity), func(t *testing.T) {
			in := withInput(func(in *Input) { in.Activity = tt.activity })
			d := Tier(in)
			if d.Tier != TierCentralLicence {
				t.Errorf("activity %s: Tier() = %v, want Central Licence", tt.activity, d.Tier)
			}
			if !containsSubstring(d.Notes, tt.wantNote) {
				t.Errorf("notes %v do not mention %q", d.Notes, tt.wantNote)
			}
		})
	}
}

func TestTierClampsNegativeAnswers(t *testing.T) {
	in := Input{
		AnnualTurnoverINR: -900_000,
		Activity:          ActivityRetailer,
		StatesOfOperation: -2,
	}
	d := Tier(in)
	if d.Tier != TierBasicRegistration {
		t.Fatalf("Tier() = %v, want Basic Registration", d.Tier)
	}
	for _, r := range d.Reasons {
		if strings.Contains(r, "-") && strings.Contains(r, "₹-") {
			t.Errorf("a negative amount leaked into a reason: %q", r)
		}
	}
	if !containsSubstring(d.Reasons, "₹0") {
		t.Errorf("reasons %v should report the clamped turnover as ₹0", d.Reasons)
	}
}

func TestTierDefaultsMissingActivity(t *testing.T) {
	d := Tier(Input{AnnualTurnoverINR: 100_000})
	if d.Tier != TierBasicRegistration {
		t.Errorf("Tier() = %v, want Basic Registration", d.Tier)
	}
	if !containsSubstring(d.Notes, "assumed a manufacturer") {
		t.Errorf("notes %v should say the activity was assumed", d.Notes)
	}
}

func TestTierReasoningChainIsUsable(t *testing.T) {
	cases := map[string]Input{
		"basic":   base(),
		"state":   withInput(func(in *Input) { in.AnnualTurnoverINR = 50_000_000 }),
		"central": withInput(func(in *Input) { in.IsImporter = true }),
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			d := Tier(in)
			if len(d.Reasons) < 3 {
				t.Errorf("Reasons = %v, want at least 3 steps", d.Reasons)
			}
			for i, r := range d.Reasons {
				if strings.TrimSpace(r) == "" {
					t.Errorf("Reasons[%d] is empty", i)
				}
				if !strings.HasSuffix(r, ".") {
					t.Errorf("Reasons[%d] = %q, want a full sentence", i, r)
				}
			}
			if len(d.Notes) < 2 {
				t.Errorf("Notes = %v, want the honesty caveats", d.Notes)
			}
			if !containsSubstring(d.Notes, "FoSCoS") {
				t.Errorf("Notes = %v, want the caveat pointing at FoSCoS", d.Notes)
			}
			if !containsSubstring(d.Notes, "does not file anything") {
				t.Errorf("Notes = %v, want the caveat that nothing is filed", d.Notes)
			}
		})
	}
}

func TestTierStateReasonQuotesTheLimit(t *testing.T) {
	d := Tier(withInput(func(in *Input) { in.AnnualTurnoverINR = 50_000_000 }))
	if !containsSubstring(d.Reasons, "Annual turnover ₹5,00,00,000 is above the ₹1,50,00,000 Registration limit") {
		t.Errorf("reasons = %v", d.Reasons)
	}
}

func TestAnnualReturnIsNamedOnlyForLicences(t *testing.T) {
	small := Tier(withInput(func(in *Input) { in.Activity = ActivityManufacturer }))
	if containsSubstring(small.Notes, "annual return") {
		t.Error("a Registration holder does not file the annual return")
	}
	big := Tier(withInput(func(in *Input) { in.Activity = ActivityManufacturer; in.AnnualTurnoverINR = 50_000_000 }))
	if !containsSubstring(big.Notes, "31 May") {
		t.Error("a licensed manufacturer should be told about the annual return")
	}
}

func TestTierFeeByYears(t *testing.T) {
	d := Tier(base())
	if len(d.FeeByYears) != FeeTableYears {
		t.Fatalf("FeeByYears has %d options, want %d", len(d.FeeByYears), FeeTableYears)
	}
	for i, opt := range d.FeeByYears {
		if opt.Years != i+1 || opt.TotalINR != d.FeePerYearINR*(i+1) {
			t.Errorf("FeeByYears[%d] = %+v", i, opt)
		}
	}
}

func TestTierFormAndAuthorityMatchTheTier(t *testing.T) {
	tests := []struct {
		in            Input
		wantForm      string
		wantAuthority string
	}{
		{base(), "Form A", "Registering Authority"},
		{withInput(func(in *Input) { in.AnnualTurnoverINR = 40_000_000 }), "Form B", "State or UT Licensing Authority"},
		{withInput(func(in *Input) { in.IsImporter = true }), "Form B", "Central Licensing Authority"},
	}
	for _, tt := range tests {
		d := Tier(tt.in)
		if d.Form != tt.wantForm {
			t.Errorf("%v: Form = %q, want %q", d.TierName, d.Form, tt.wantForm)
		}
		if !strings.Contains(d.Authority, tt.wantAuthority) {
			t.Errorf("%v: Authority = %q, want it to mention %q", d.TierName, d.Authority, tt.wantAuthority)
		}
		if d.TierName != d.Tier.Name() {
			t.Errorf("TierName = %q, want %q", d.TierName, d.Tier.Name())
		}
	}
}

func TestTierWithOverriddenThresholds(t *testing.T) {
	in := withInput(func(in *Input) { in.AnnualTurnoverINR = 18_000_000 })

	if got := Tier(in).Tier; got != TierStateLicence {
		t.Fatalf("with the published ceiling: Tier() = %v, want State Licence", got)
	}

	p := DefaultParams()
	p.PettyFBOTurnoverCeilingINR = 20_000_000
	raised := TierWith(p, in)
	if raised.Tier != TierBasicRegistration {
		t.Errorf("with the petty ceiling raised to ₹2,00,00,000: Tier() = %v, want Basic Registration", raised.Tier)
	}
	if !containsSubstring(raised.Reasons, "₹2,00,00,000") {
		t.Errorf("reasons %v should quote the overridden ceiling", raised.Reasons)
	}

	p = DefaultParams()
	p.FeeCentralLicencePerYearINR = 9_000
	central := TierWith(p, withInput(func(in *Input) { in.IsImporter = true }))
	if central.FeePerYearINR != 9_000 {
		t.Errorf("FeePerYearINR = %d, want the overridden 9000", central.FeePerYearINR)
	}
	if central.FeeByYears[0].TotalINR != 9_000 {
		t.Errorf("FeeByYears[0] = %d, want 9000", central.FeeByYears[0].TotalINR)
	}
}

func TestTierWithOverriddenStatesTrigger(t *testing.T) {
	p := DefaultParams()
	p.CentralMinStatesOfOperation = 3
	in := withInput(func(in *Input) { in.StatesOfOperation = 2 })
	if got := TierWith(p, in).Tier; got != TierBasicRegistration {
		t.Errorf("with a three-state trigger: Tier() = %v, want Basic Registration", got)
	}
	if got := TierWith(p, withInput(func(in *Input) { in.StatesOfOperation = 3 })).Tier; got != TierCentralLicence {
		t.Errorf("at three states: Tier() = %v, want Central Licence", got)
	}
}

func TestInputValidate(t *testing.T) {
	tests := []struct {
		name    string
		in      Input
		wantErr bool
	}{
		{"a complete answer set", base(), false},
		{"unknown activity", withInput(func(in *Input) { in.Activity = "bakery" }), true},
		{"empty activity", withInput(func(in *Input) { in.Activity = "" }), true},
		{"negative turnover", withInput(func(in *Input) { in.AnnualTurnoverINR = -1 }), true},
		{"negative states", withInput(func(in *Input) { in.StatesOfOperation = -1 }), true},
		{"zero states is allowed and read as one", withInput(func(in *Input) { in.StatesOfOperation = 0 }), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Validate()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Validate() = nil, want an error")
				}
				if !errors.Is(err, ErrInvalidInput) {
					t.Errorf("Validate() = %v, want it to wrap ErrInvalidInput", err)
				}
				return
			}
			if err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestParseActivity(t *testing.T) {
	for _, a := range Activities() {
		got, err := ParseActivity(strings.ToUpper(string(a)))
		if err != nil {
			t.Errorf("ParseActivity(%q) = %v", a, err)
			continue
		}
		if got != a {
			t.Errorf("ParseActivity(%q) = %q", a, got)
		}
		if a.Label() == "" {
			t.Errorf("activity %q has no label", a)
		}
	}
	if _, err := ParseActivity("sweet shop"); !errors.Is(err, ErrUnknownActivity) {
		t.Errorf("ParseActivity(\"sweet shop\") = %v, want ErrUnknownActivity", err)
	}
	if n := len(Activities()); n != 18 {
		t.Errorf("Activities() has %d entries, want 18", n)
	}
}

func TestActivityMakes(t *testing.T) {
	makes := map[Activity]bool{ActivityManufacturer: true, ActivityProcessor: true, ActivityMill: true}
	for _, a := range Activities() {
		if got := a.Makes(); got != makes[a] {
			t.Errorf("%q.Makes() = %v, want %v", a, got, makes[a])
		}
	}
}

func TestParseTierAndNames(t *testing.T) {
	tests := []struct {
		in   string
		want LicenceTier
	}{
		{"basic", TierBasicRegistration},
		{"Basic Registration", TierBasicRegistration},
		{"state", TierStateLicence},
		{"State Licence", TierStateLicence},
		{"state license", TierStateLicence},
		{"central", TierCentralLicence},
		{" CENTRAL LICENCE ", TierCentralLicence},
	}
	for _, tt := range tests {
		got, err := ParseTier(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("ParseTier(%q) = (%v, %v), want (%v, nil)", tt.in, got, err, tt.want)
		}
	}
	if _, err := ParseTier("provisional"); !errors.Is(err, ErrUnknownTier) {
		t.Errorf("ParseTier(\"provisional\") = %v, want ErrUnknownTier", err)
	}

	wantNames := map[LicenceTier]string{
		TierBasicRegistration: "Basic Registration",
		TierStateLicence:      "State Licence",
		TierCentralLicence:    "Central Licence",
	}
	for tier, name := range wantNames {
		if tier.Name() != name || tier.String() != name {
			t.Errorf("tier %d names itself %q/%q, want %q", tier, tier.Name(), tier.String(), name)
		}
		if tier.Slug() == "" || tier.Authority() == "" {
			t.Errorf("tier %q is missing a slug or an authority", name)
		}
	}
	if TierBasicRegistration.Form() != "Form A" {
		t.Errorf("Basic Registration uses %q, want Form A", TierBasicRegistration.Form())
	}
	for _, tier := range []LicenceTier{TierStateLicence, TierCentralLicence} {
		if tier.Form() != "Form B" {
			t.Errorf("%v uses %q, want Form B", tier, tier.Form())
		}
	}
}

func TestTierJSONRoundTrip(t *testing.T) {
	for _, tier := range []LicenceTier{TierBasicRegistration, TierStateLicence, TierCentralLicence} {
		b, err := json.Marshal(tier)
		if err != nil {
			t.Fatalf("Marshal(%v) = %v", tier, err)
		}
		if want := `"` + tier.Slug() + `"`; string(b) != want {
			t.Errorf("Marshal(%v) = %s, want %s", tier, b, want)
		}
		var back LicenceTier
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatalf("Unmarshal(%s) = %v", b, err)
		}
		if back != tier {
			t.Errorf("round trip of %v gave %v", tier, back)
		}
	}
	var bad LicenceTier
	if err := json.Unmarshal([]byte(`"provisional"`), &bad); err == nil {
		t.Error("Unmarshal of an unknown tier slug should fail")
	}
	if err := json.Unmarshal([]byte(`7`), &bad); err == nil {
		t.Error("Unmarshal of a number should fail")
	}
}

func TestParamsValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(p *Params)
		wantErr bool
	}{
		{"the published figures", func(*Params) {}, false},
		{"a raised petty ceiling", func(p *Params) { p.PettyFBOTurnoverCeilingINR = 2_500_000 }, false},
		{"zero petty turnover ceiling", func(p *Params) { p.PettyFBOTurnoverCeilingINR = 0 }, true},
		{"petty ceiling above the state ceiling", func(p *Params) { p.PettyFBOTurnoverCeilingINR = 600_000_000 }, true},
		{"a one-state central trigger", func(p *Params) { p.CentralMinStatesOfOperation = 1 }, true},
		{"negative fee", func(p *Params) { p.FeeCentralLicencePerYearINR = -1 }, true},
		{"warning further out than notice", func(p *Params) { p.AlertWarningDays = 120 }, true},
		{"critical further out than warning", func(p *Params) { p.AlertCriticalDays = 60 }, true},
		{"negative critical threshold", func(p *Params) { p.AlertCriticalDays = -1 }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := DefaultParams()
			tt.mutate(&p)
			err := p.Validate()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Validate() = nil, want an error")
				}
				if !errors.Is(err, ErrInvalidParams) {
					t.Errorf("Validate() = %v, want it to wrap ErrInvalidParams", err)
				}
				return
			}
			if err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestDefaultParamsMirrorTheConstants(t *testing.T) {
	p := DefaultParams()
	if p.PettyFBOTurnoverCeilingINR != PettyFBOTurnoverCeilingINR {
		t.Errorf("petty turnover ceiling = %v, want %v", p.PettyFBOTurnoverCeilingINR, PettyFBOTurnoverCeilingINR)
	}
	if p.StateLicenceTurnoverCeilingINR != StateLicenceTurnoverCeilingINR {
		t.Errorf("state turnover ceiling = %v, want %v", p.StateLicenceTurnoverCeilingINR, StateLicenceTurnoverCeilingINR)
	}
	if p.FeeBasicRegistrationPerYearINR != 100 || p.FeeCentralLicencePerYearINR != 7_500 {
		t.Errorf("fees = %d / %d, want 100 / 7500", p.FeeBasicRegistrationPerYearINR, p.FeeCentralLicencePerYearINR)
	}
	if p.FeeStateLicencePerYearINR != 5_000 || p.FeeCentralCateringPerYearINR != 2_000 {
		t.Errorf("fees = %d / %d, want 5000 / 2000", p.FeeStateLicencePerYearINR, p.FeeCentralCateringPerYearINR)
	}
	if err := p.Validate(); err != nil {
		t.Errorf("the published figures do not validate: %v", err)
	}
}

func containsSubstring(hay []string, needle string) bool {
	for _, s := range hay {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}
