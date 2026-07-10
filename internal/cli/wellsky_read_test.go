package cli

import "testing"

func TestParseDashboard(t *testing.T) {
	got := parseDashboard([]byte(`
		<p>Take a vacation. You have nothing to do right now.</p>
		<a href="/scheduling/edit-shift/22/33/">Example, Jane (4d)</a>`))
	if got.TaskStatus != "Take a vacation. You have nothing to do right now." {
		t.Fatalf("task status = %q", got.TaskStatus)
	}
	if len(got.OpenShifts) != 1 || got.OpenShifts[0].Client != "Example, Jane" || got.OpenShifts[0].Age != "4d" {
		t.Fatalf("open shifts = %#v", got.OpenShifts)
	}
}

func TestParseAlerts(t *testing.T) {
	got := parseAlerts([]byte(`<table><tr><th>Date/Time</th><th>Alert</th></tr><tr><td>Jul 10</td><td>Late clock-in</td></tr></table>`))
	if len(got) != 1 || got[0].At != "Jul 10" || got[0].Message != "Late clock-in" {
		t.Fatalf("alerts = %#v", got)
	}
}

func TestParsePeople(t *testing.T) {
	got := parsePeople([]byte(`<a href="/clients/101/">John Example</a><a href="/caregivers/202/">John Example</a><a href="/clients/101/">Duplicate</a>`))
	if len(got) != 2 {
		t.Fatalf("matches = %#v", got)
	}
	if got[0].ID != "101" || got[0].Type != "client" || got[1].ID != "202" || got[1].Type != "caregiver" {
		t.Fatalf("matches = %#v", got)
	}
}
