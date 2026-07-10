package cli

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/net/html"
)

type reportResult struct {
	Source  string     `json:"source"`
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

func newAnalyticsCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "analytics", Short: "Answer report-backed business questions"}
	cmd.AddCommand(newCoverageCmd(flags))
	cmd.AddCommand(newAuthorizationCmd(flags))
	cmd.AddCommand(newCuratedReportCmd(flags, "billing", "services", "Show billing-service status and amounts", "/reports/billingservices/", []string{"client", "date", "service", "payer", "invoice", "hours", "amount", "status"}))
	cmd.AddCommand(newReceivablesCmd(flags))
	cmd.AddCommand(newProfitabilityCmd(flags))
	care := newCuratedReportCmd(flags, "care", "logs", "Show care-log operational status without note text", "/reports/carelogs/", []string{"client", "caregiver", "date", "status", "service", "hours"})
	unsigned := newCuratedReportCmd(flags, "care", "unsigned-logs", "Show unsigned-log exceptions without care-note text", "/reports/unsignedcarelogs/", []string{"client", "caregiver", "date", "status", "service", "hours"})
	care.AddCommand(unsigned.Commands()[0])
	cmd.AddCommand(care)
	return cmd
}

type coverageHours struct {
	Client string  `json:"client"`
	Hours  float64 `json:"scheduled_hours"`
}

func newCoverageCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "coverage", Short: "Future schedule coverage questions"}
	var period string
	future := &cobra.Command{Use: "future", Short: "Scheduled hours by client without contact details"}
	future.RunE = func(cmd *cobra.Command, _ []string) error {
		if flags.dryRun {
			return printDryRunReport(cmd, flags, "/reports/schedules/", period)
		}
		c, err := flags.newClient()
		if err != nil {
			return err
		}
		body, err := c.RunStandardReport(cmd.Context(), "/reports/schedules/", url.Values{"period": {period}, "status": {"3"}, "select_all": {"on"}})
		if err != nil {
			return classifyAPIError(err, flags)
		}
		rows := parseCoverageHours(body)
		out := make([][]string, 0, len(rows))
		var total float64
		for _, row := range rows {
			total += row.Hours
			out = append(out, []string{row.Client, fmt.Sprintf("%.2f", row.Hours)})
		}
		return printWellSkyValue(cmd, flags, map[string]any{"source": "schedules_future_report", "period": period, "total_scheduled_hours": total, "rows": rows}, []string{"CLIENT", "SCHEDULED HOURS"}, out)
	}
	future.Flags().StringVar(&period, "period", "next_week", "WellSky report period value")
	cmd.AddCommand(future)
	return cmd
}

func parseCoverageHours(body []byte) []coverageHours {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	all := [][]string{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			if cells := rowCells(n); len(cells) > 0 {
				all = append(all, cells)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	byClient := map[string]float64{}
	current := ""
	for i, cells := range all {
		if len(cells) == 1 && i+1 < len(all) && len(all[i+1]) == 1 && strings.HasPrefix(all[i+1][0], "Address:") {
			current = cells[0]
			continue
		}
		if len(cells) >= 3 && strings.Contains(cells[0], "/") && current != "" {
			byClient[current] += hoursNumber(cells[2])
		}
	}
	rows := make([]coverageHours, 0, len(byClient))
	for client, hours := range byClient {
		rows = append(rows, coverageHours{Client: client, Hours: hours})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Hours > rows[j].Hours })
	return rows
}

type authorizationUtilization struct {
	Client     string  `json:"client"`
	Period     string  `json:"period"`
	Authorized float64 `json:"authorized_hours"`
	Completed  float64 `json:"completed_hours"`
	Scheduled  float64 `json:"scheduled_in_progress_hours"`
	Cancelled  float64 `json:"cancelled_hours"`
	Remaining  float64 `json:"remaining_hours"`
	Utilized   string  `json:"utilized"`
}

func newAuthorizationCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "authorizations", Short: "Authorization utilization questions"}
	var period string
	utilization := &cobra.Command{Use: "utilization", Short: "Authorized, completed, scheduled, and remaining client hours"}
	utilization.RunE = func(cmd *cobra.Command, _ []string) error {
		if flags.dryRun {
			return printDryRunReport(cmd, flags, "/reports/clientauthorizations/", period)
		}
		c, err := flags.newClient()
		if err != nil {
			return err
		}
		body, err := c.RunStandardReport(cmd.Context(), "/reports/clientauthorizations/", url.Values{"period": {period}, "status": {"3"}, "select_all": {"on"}})
		if err != nil {
			return classifyAPIError(err, flags)
		}
		rows := parseAuthorizationUtilization(body)
		var authorized, completed, scheduled, remaining float64
		out := make([][]string, 0, len(rows))
		for _, row := range rows {
			authorized += row.Authorized
			completed += row.Completed
			scheduled += row.Scheduled
			remaining += row.Remaining
			out = append(out, []string{row.Client, row.Period, fmt.Sprintf("%.2f", row.Authorized), fmt.Sprintf("%.2f", row.Completed), fmt.Sprintf("%.2f", row.Scheduled), fmt.Sprintf("%.2f", row.Remaining), row.Utilized})
		}
		result := map[string]any{"source": "client_authorizations_report", "totals": map[string]float64{"authorized_hours": authorized, "completed_hours": completed, "scheduled_in_progress_hours": scheduled, "remaining_hours": remaining}, "rows": rows}
		return printWellSkyValue(cmd, flags, result, []string{"CLIENT", "PERIOD", "AUTHORIZED", "COMPLETED", "SCHEDULED", "REMAINING", "UTILIZED"}, out)
	}
	utilization.Flags().StringVar(&period, "period", "current_week", "WellSky report period value")
	cmd.AddCommand(utilization)
	return cmd
}

func parseAuthorizationUtilization(body []byte) []authorizationUtilization {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	var client string
	rows := []authorizationUtilization{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			cells := rowCells(n)
			if len(cells) == 1 && cells[0] != "" {
				client = cells[0]
			}
			if len(cells) >= 8 && strings.Contains(cells[0], " - ") {
				rows = append(rows, authorizationUtilization{Client: client, Period: cells[0], Authorized: hoursNumber(cells[1]), Completed: hoursNumber(cells[2]), Scheduled: hoursNumber(cells[3]), Cancelled: hoursNumber(cells[4]), Remaining: hoursNumber(cells[6]), Utilized: cells[7]})
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return rows
}

func newCuratedReportCmd(flags *rootFlags, group, name, short, path string, allowed []string) *cobra.Command {
	parent := &cobra.Command{Use: group, Short: strings.Title(group) + " questions"}
	var period string
	child := &cobra.Command{Use: name, Short: short}
	child.RunE = func(cmd *cobra.Command, _ []string) error {
		if flags.dryRun {
			return printDryRunReport(cmd, flags, path, period)
		}
		c, err := flags.newClient()
		if err != nil {
			return err
		}
		fields := url.Values{"period": {period}, "status": {"3"}, "select_all": {"on"}}
		body, err := c.RunStandardReport(cmd.Context(), path, fields)
		if err != nil {
			return classifyAPIError(err, flags)
		}
		headers, rows := parseCuratedReport(body, allowed)
		result := reportResult{Source: path, Headers: headers, Rows: rows}
		return printWellSkyValue(cmd, flags, result, headers, rows)
	}
	child.Flags().StringVar(&period, "period", "current_week", "WellSky report period value")
	parent.AddCommand(child)
	return parent
}

type clientAmount struct {
	Client string  `json:"client"`
	Amount float64 `json:"amount"`
}

func newReceivablesCmd(flags *rootFlags) *cobra.Command {
	parent := &cobra.Command{Use: "receivables", Short: "Receivables questions"}
	var period string
	child := &cobra.Command{Use: "by-client", Short: "Outstanding receivables summed by client"}
	child.RunE = func(cmd *cobra.Command, _ []string) error {
		if flags.dryRun {
			return printDryRunReport(cmd, flags, "/reports/receivablesbyclient/", period)
		}
		c, err := flags.newClient()
		if err != nil {
			return err
		}
		body, err := c.RunStandardReport(cmd.Context(), "/reports/receivablesbyclient/", url.Values{"period": {period}, "status": {"3"}, "select_all": {"on"}})
		if err != nil {
			return classifyAPIError(err, flags)
		}
		rows := parseReceivablesByClient(body)
		var total float64
		out := make([][]string, 0, len(rows))
		for _, row := range rows {
			total += row.Amount
			out = append(out, []string{row.Client, fmt.Sprintf("%.2f", row.Amount)})
		}
		return printWellSkyValue(cmd, flags, map[string]any{"source": "receivables_by_client_report", "period": period, "total_receivables": total, "rows": rows}, []string{"CLIENT", "RECEIVABLES"}, out)
	}
	child.Flags().StringVar(&period, "period", "current_week", "WellSky report period value")
	parent.AddCommand(child)
	return parent
}

type clientProfitability struct {
	Client string  `json:"client"`
	Bill   float64 `json:"bill"`
	Pay    float64 `json:"pay"`
	Profit float64 `json:"profit"`
}

func newProfitabilityCmd(flags *rootFlags) *cobra.Command {
	parent := &cobra.Command{Use: "profitability", Short: "Client profitability questions"}
	var period string
	child := &cobra.Command{Use: "clients", Short: "Bill, pay, and profit summed by client"}
	child.RunE = func(cmd *cobra.Command, _ []string) error {
		if flags.dryRun {
			return printDryRunReport(cmd, flags, "/reports/grossprofit/", period)
		}
		c, err := flags.newClient()
		if err != nil {
			return err
		}
		body, err := c.RunStandardReport(cmd.Context(), "/reports/grossprofit/", url.Values{"period": {period}, "status": {"3"}, "select_all": {"on"}})
		if err != nil {
			return classifyAPIError(err, flags)
		}
		rows := parseClientProfitability(body)
		var bill, pay, profit float64
		out := make([][]string, 0, len(rows))
		for _, row := range rows {
			bill += row.Bill
			pay += row.Pay
			profit += row.Profit
			out = append(out, []string{row.Client, fmt.Sprintf("%.2f", row.Bill), fmt.Sprintf("%.2f", row.Pay), fmt.Sprintf("%.2f", row.Profit)})
		}
		return printWellSkyValue(cmd, flags, map[string]any{"source": "gross_profit_report", "period": period, "totals": map[string]float64{"bill": bill, "pay": pay, "profit": profit}, "rows": rows}, []string{"CLIENT", "BILL", "PAY", "PROFIT"}, out)
	}
	child.Flags().StringVar(&period, "period", "current_week", "WellSky report period value")
	parent.AddCommand(child)
	return parent
}

func printDryRunReport(cmd *cobra.Command, flags *rootFlags, path, period string) error {
	return printWellSkyValue(cmd, flags, map[string]any{"dry_run": true, "report": path, "period": period}, nil, nil)
}

// parseCuratedReport keeps only operational fields that are useful for the
// named business question. In particular, it intentionally excludes address,
// phone, email, task, and free-form care-note columns from report output.
func parseCuratedReport(body []byte, allowed []string) ([]string, [][]string) {
	rows := allReportRows(body)
	var headers []string
	for _, row := range rows {
		if row.header {
			headers = row.cells
			break
		}
	}
	if len(headers) == 0 {
		return nil, nil
	}
	selected := matchingColumns(headers, allowed)
	if len(selected) == 0 {
		return nil, nil
	}
	outHeaders := make([]string, 0, len(selected))
	for _, i := range selected {
		outHeaders = append(outHeaders, headers[i])
	}
	var out [][]string
	for _, row := range rows {
		if row.header || len(row.cells) < len(headers) || looksLikeReportMessage(row.cells) {
			continue
		}
		values := make([]string, 0, len(selected))
		for _, i := range selected {
			values = append(values, row.cells[i])
		}
		out = append(out, values)
	}
	return outHeaders, out
}

func parseReceivablesByClient(body []byte) []clientAmount {
	return parseClientAmounts(body, "amount", func(cells []string, indexes map[string]int) (float64, bool) {
		amount, ok := reportMoney(cells, indexes["amount"])
		return amount, ok
	})
}

func parseClientProfitability(body []byte) []clientProfitability {
	rows := allReportRows(body)
	indexes := reportHeaderIndexes(rows, []string{"client", "bill", "pay", "profit"})
	if indexes["bill"] < 0 || indexes["pay"] < 0 || indexes["profit"] < 0 {
		return nil
	}
	byClient := map[string]clientProfitability{}
	current := ""
	for i, row := range rows {
		if reportClientHeading(rows, i) != "" {
			current = reportClientHeading(rows, i)
			continue
		}
		if row.header || looksLikeReportMessage(row.cells) {
			continue
		}
		clientName := reportClientName(row.cells, indexes["client"], current)
		if clientName == "" {
			continue
		}
		bill, billOK := reportMoney(row.cells, indexes["bill"])
		pay, payOK := reportMoney(row.cells, indexes["pay"])
		profit, profitOK := reportMoney(row.cells, indexes["profit"])
		if !billOK && !payOK && !profitOK {
			continue
		}
		value := byClient[clientName]
		value.Client = clientName
		value.Bill += bill
		value.Pay += pay
		value.Profit += profit
		byClient[clientName] = value
	}
	return sortedProfitability(byClient)
}

type reportRow struct {
	cells  []string
	header bool
}

func allReportRows(body []byte) []reportRow {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	var rows []reportRow
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			if cells := rowCells(n); len(cells) > 0 {
				rows = append(rows, reportRow{cells: cells, header: hasHeaderCell(n)})
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return rows
}

func matchingColumns(headers, allowed []string) []int {
	indexes := []int{}
	for i, header := range headers {
		for _, want := range allowed {
			if strings.Contains(normalizeReportHeader(header), normalizeReportHeader(want)) {
				indexes = append(indexes, i)
				break
			}
		}
	}
	return indexes
}

func normalizeReportHeader(value string) string {
	value = strings.ToLower(value)
	value = strings.NewReplacer("/", " ", "-", " ", "_", " ").Replace(value)
	return strings.Join(strings.Fields(value), " ")
}

func looksLikeReportMessage(cells []string) bool {
	if len(cells) != 1 {
		return false
	}
	value := strings.ToLower(cells[0])
	return strings.Contains(value, "no care logs match") || strings.Contains(value, "no results") || strings.HasPrefix(value, "total")
}

func reportHeaderIndexes(rows []reportRow, names []string) map[string]int {
	indexes := make(map[string]int, len(names))
	for _, name := range names {
		indexes[name] = -1
	}
	for _, row := range rows {
		if !row.header {
			continue
		}
		for _, name := range names {
			for i, header := range row.cells {
				if strings.Contains(normalizeReportHeader(header), name) {
					indexes[name] = i
					break
				}
			}
		}
		return indexes
	}
	return indexes
}

func reportClientHeading(rows []reportRow, i int) string {
	if i+1 >= len(rows) || len(rows[i].cells) != 1 || rows[i].header {
		return ""
	}
	if strings.HasPrefix(rows[i+1].cells[0], "Address:") {
		return rows[i].cells[0]
	}
	return ""
}

func reportClientName(cells []string, index int, fallback string) string {
	if index >= 0 && index < len(cells) && cells[index] != "" {
		return cells[index]
	}
	return fallback
}

func reportMoney(cells []string, index int) (float64, bool) {
	if index < 0 || index >= len(cells) {
		return 0, false
	}
	value := strings.TrimSpace(cells[index])
	if value == "" || value == "-" {
		return 0, false
	}
	negative := strings.HasPrefix(value, "(") && strings.HasSuffix(value, ")")
	value = strings.NewReplacer("$", "", ",", "", "(", "", ")", "").Replace(value)
	amount := hoursNumber(value)
	if negative {
		amount = -amount
	}
	return amount, true
}

func parseClientAmounts(body []byte, amountName string, value func([]string, map[string]int) (float64, bool)) []clientAmount {
	rows := allReportRows(body)
	indexes := reportHeaderIndexes(rows, []string{"client", amountName})
	if indexes[amountName] < 0 {
		return nil
	}
	byClient := map[string]float64{}
	current := ""
	for i, row := range rows {
		if heading := reportClientHeading(rows, i); heading != "" {
			current = heading
			continue
		}
		if row.header || looksLikeReportMessage(row.cells) {
			continue
		}
		clientName := reportClientName(row.cells, indexes["client"], current)
		if clientName == "" {
			continue
		}
		amount, ok := value(row.cells, indexes)
		if ok {
			byClient[clientName] += amount
		}
	}
	result := make([]clientAmount, 0, len(byClient))
	for clientName, amount := range byClient {
		result = append(result, clientAmount{Client: clientName, Amount: amount})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Amount > result[j].Amount })
	return result
}

func sortedProfitability(values map[string]clientProfitability) []clientProfitability {
	result := make([]clientProfitability, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Profit > result[j].Profit })
	return result
}

func parseFirstReportTable(body []byte) ([]string, [][]string) {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, nil
	}
	var table *html.Node
	var find func(*html.Node)
	find = func(n *html.Node) {
		if table != nil {
			return
		}
		if n.Type == html.ElementNode && n.Data == "table" {
			table = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			find(c)
		}
	}
	find(doc)
	if table == nil {
		return nil, nil
	}
	var headers []string
	rows := [][]string{}
	for tr := table.FirstChild; tr != nil; tr = tr.NextSibling {
		if tr.Type != html.ElementNode {
			continue
		}
		var walk func(*html.Node)
		walk = func(n *html.Node) {
			if n.Type == html.ElementNode && n.Data == "tr" {
				cells := rowCells(n)
				if len(cells) > 0 {
					if len(headers) == 0 && hasHeaderCell(n) {
						headers = cells
					} else {
						rows = append(rows, cells)
					}
				}
				return
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(tr)
	}
	if len(headers) == 0 && len(rows) > 0 {
		headers = make([]string, len(rows[0]))
		for i := range headers {
			headers[i] = fmt.Sprintf("column_%d", i+1)
		}
	}
	return headers, rows
}

func hasHeaderCell(n *html.Node) bool {
	var found bool
	var walk func(*html.Node)
	walk = func(x *html.Node) {
		if x.Type == html.ElementNode && x.Data == "th" {
			found = true
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return found
}
