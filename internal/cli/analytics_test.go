package cli

import "testing"

func TestParseCoverageHoursExcludesContactDetails(t *testing.T) {
	body := []byte(`<div id="report_container"><table>
<tr><td>Example Client</td></tr><tr><td>Address: 1 Example Street</td></tr>
<tr><td>Date/Time</td><td>Activity</td><td>Hours</td></tr>
<tr><td>07/12/2026</td><td>Care</td><td>2.5</td></tr>
<tr><td>07/13/2026</td><td>Care</td><td>1.5</td></tr></table></div>`)
	rows := parseCoverageHours(body)
	if len(rows) != 1 || rows[0].Client != "Example Client" || rows[0].Hours != 4 {
		t.Fatalf("coverage = %#v", rows)
	}
}

func TestParseAuthorizationUtilization(t *testing.T) {
	body := []byte(`<table><tr><td>Example Client</td></tr><tr><td>Jul 5 - Jul 11</td><td>20</td><td>12</td><td>3</td><td>1</td><td>15</td><td>5</td><td>75%</td></tr></table>`)
	rows := parseAuthorizationUtilization(body)
	if len(rows) != 1 || rows[0].Client != "Example Client" || rows[0].Remaining != 5 || rows[0].Utilized != "75%" {
		t.Fatalf("authorizations = %#v", rows)
	}
}

func TestParseCuratedReportDropsCareNotesAndContactDetails(t *testing.T) {
	body := []byte(`<table><tr><th>Client</th><th>Caregiver</th><th>Date</th><th>Status</th><th>Care Notes</th><th>Phone</th></tr>
<tr><td>Example Client</td><td>Example Caregiver</td><td>07/12/2026</td><td>Complete</td><td>Private note</td><td>555-0100</td></tr></table>`)
	headers, rows := parseCuratedReport(body, []string{"client", "caregiver", "date", "status", "hours"})
	if got, want := len(headers), 4; got != want {
		t.Fatalf("headers = %#v", headers)
	}
	if len(rows) != 1 || len(rows[0]) != 4 || rows[0][0] != "Example Client" || rows[0][3] != "Complete" {
		t.Fatalf("rows = %#v", rows)
	}
}

func TestParseReceivablesByClient(t *testing.T) {
	body := []byte(`<table>
<tr><td>Example Client</td></tr><tr><td>Address: 1 Example Street</td></tr>
<tr><th>Date</th><th>Item/Type</th><th>Payer</th><th>Invoices Applied</th><th>Amount</th></tr>
<tr><td>07/12/2026</td><td>Service</td><td>Private Pay</td><td>Invoice</td><td>$125.50</td></tr>
<tr><td>07/13/2026</td><td>Service</td><td>Private Pay</td><td>Invoice</td><td>$25.00</td></tr></table>`)
	rows := parseReceivablesByClient(body)
	if len(rows) != 1 || rows[0].Client != "Example Client" || rows[0].Amount != 150.5 {
		t.Fatalf("receivables = %#v", rows)
	}
}

func TestParseClientProfitability(t *testing.T) {
	body := []byte(`<table>
<tr><td>Example Client</td></tr><tr><td>Address: 1 Example Street</td></tr>
<tr><th>Date</th><th>Bill</th><th>Pay</th><th>Margin</th><th>Profit</th></tr>
<tr><td>07/12/2026</td><td>$250</td><td>$100</td><td>60%</td><td>$150</td></tr>
<tr><td>07/13/2026</td><td>$125</td><td>$50</td><td>60%</td><td>$75</td></tr></table>`)
	rows := parseClientProfitability(body)
	if len(rows) != 1 || rows[0].Client != "Example Client" || rows[0].Bill != 375 || rows[0].Pay != 150 || rows[0].Profit != 225 {
		t.Fatalf("profitability = %#v", rows)
	}
}
