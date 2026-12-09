package invoice

import "testing"

func TestValidateReport_ExemptCategoryRequiresReason(t *testing.T) {
	totals := Totals{VatBreakdown: []VatBreakdown{{TaxableAmount: 100, CategoryCode: "E"}}}
	r := &Report{}
	validateTotalsReport(&Invoice{Totals: totals}, r)
	if !hasIssue(r, "totals.vat_breakdown[0].exemption_reason") {
		t.Error("category E without exemption reason should be an error")
	}

	totals.VatBreakdown[0].ExemptionReasonCode = "VATEX-FR-FRANCHISE"
	r = &Report{}
	validateTotalsReport(&Invoice{Totals: totals}, r)
	if hasIssue(r, "totals.vat_breakdown[0].exemption_reason") {
		t.Error("an exemption reason code should be enough")
	}
}

func TestValidateReport_UnknownLineCategory(t *testing.T) {
	inv := &Invoice{Lines: []Line{{ID: "1", Description: "x", Quantity: 1, VatCategoryCode: "X"}}}
	r := &Report{}
	validateLinesReport(inv, r)
	if !hasIssue(r, "lines[0].vat_category_code") {
		t.Error("unknown line VAT category should be an error")
	}
}

func hasIssue(r *Report, field string) bool {
	for _, i := range r.Errors() {
		if i.Field == field {
			return true
		}
	}
	return false
}
