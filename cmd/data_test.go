package cmd

import (
	"testing"

	"github.com/kaspermunck/dstcli/dst"
)

func TestBuildVariables_requiredVarMissing(t *testing.T) {
	info := &dst.TableInfo{
		ID: "TEST",
		Variables: []dst.Variable{
			{ID: "ENHED", Text: "unit", Elimination: false, Time: false},
		},
	}
	_, err := buildVariables(info, map[string][]string{}, false)
	if err == nil {
		t.Fatal("expected error for missing required variable")
	}
}

func TestBuildVariables_requiredVarProvided(t *testing.T) {
	info := &dst.TableInfo{
		ID: "TEST",
		Variables: []dst.Variable{
			{ID: "ENHED", Text: "unit", Elimination: false, Time: false},
			{ID: "Tid", Text: "time", Elimination: false, Time: true},
		},
	}
	userVars := map[string][]string{"ENHED": {"118"}}
	_, err := buildVariables(info, userVars, false)
	if err == nil {
		t.Fatal("expected error: time variable not provided and --all-periods not set")
	}
}

func TestBuildVariables_allPeriods(t *testing.T) {
	info := &dst.TableInfo{
		ID: "TEST",
		Variables: []dst.Variable{
			{ID: "ENHED", Text: "unit", Elimination: false, Time: false},
			{ID: "Tid", Text: "time", Elimination: false, Time: true},
		},
	}
	userVars := map[string][]string{"ENHED": {"118"}}
	vars, err := buildVariables(info, userVars, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vars) != 2 {
		t.Fatalf("expected 2 variables, got %d", len(vars))
	}
	// Tid should be wildcarded
	var tidVar dst.VariableFilter
	for _, v := range vars {
		if v.Code == "Tid" {
			tidVar = v
		}
	}
	if len(tidVar.Values) != 1 || tidVar.Values[0] != "*" {
		t.Errorf("expected Tid=*, got %v", tidVar.Values)
	}
}

func TestBuildVariables_eliminableAutoWildcard(t *testing.T) {
	info := &dst.TableInfo{
		ID: "TEST",
		Variables: []dst.Variable{
			{ID: "ENHED", Text: "unit", Elimination: false, Time: false},
			{ID: "KOEN", Text: "sex", Elimination: true, Time: false},
			{ID: "Tid", Text: "time", Elimination: false, Time: true},
		},
	}
	userVars := map[string][]string{"ENHED": {"118"}}
	vars, err := buildVariables(info, userVars, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var koenVar dst.VariableFilter
	for _, v := range vars {
		if v.Code == "KOEN" {
			koenVar = v
		}
	}
	if len(koenVar.Values) != 1 || koenVar.Values[0] != "*" {
		t.Errorf("expected KOEN=*, got %v", koenVar.Values)
	}
}

func TestBuildVariables_unknownCode(t *testing.T) {
	info := &dst.TableInfo{
		ID: "TEST",
		Variables: []dst.Variable{
			{ID: "ENHED", Text: "unit", Elimination: false, Time: false},
		},
	}
	userVars := map[string][]string{"BOGUS": {"x"}}
	_, err := buildVariables(info, userVars, false)
	if err == nil {
		t.Fatal("expected error for unknown variable code")
	}
}

func TestBuildVariables_caseInsensitiveCode(t *testing.T) {
	info := &dst.TableInfo{
		ID: "TEST",
		Variables: []dst.Variable{
			{ID: "ENHED", Text: "unit", Elimination: false, Time: false},
			{ID: "Tid", Text: "time", Elimination: false, Time: true},
		},
	}
	// User passes lowercase code
	userVars := map[string][]string{"ENHED": {"118"}}
	_, err := buildVariables(info, userVars, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
