package cii

import (
	"strings"
	"testing"
	"time"

	"github.com/solarpush/fx/pkg/invoice"
)

func billingPeriodInvoice() *invoice.Invoice {
	return &invoice.Invoice{
		Version: "1.0",
		Profile: "EN16931",
		Invoice: invoice.Details{Number: "BP-001", Type: "380", Currency: "EUR",
			IssueDate: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)},
		Seller: invoice.Party{Name: "Seller", VatID: "FR11123456782",
			Address: invoice.Address{Street: "1 rue A", PostalCode: "75001", City: "Paris", Country: "FR"}},
		Buyer: invoice.Party{Name: "Buyer",
			Address: invoice.Address{Street: "2 rue B", PostalCode: "75002", City: "Paris", Country: "FR"}},
		BillingPeriod: &invoice.BillingPeriod{
			StartDate: time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
		},
		Lines: []invoice.Line{{ID: "1", Description: "Service", Quantity: 1, Unit: "C62",
			UnitPrice: 100, TotalExclVat: 100, VatRate: 20, VatAmount: 20, TotalInclVat: 120}},
		Totals: invoice.Totals{SubtotalExclVat: 100, TotalVat: 20, TotalInclVat: 120, AmountDue: 120,
			VatBreakdown: []invoice.VatBreakdown{{Rate: 20, TaxableAmount: 100, VatAmount: 20}}},
	}
}

// The CII schema only allows BillingSpecifiedPeriod in the header settlement:
// under ApplicableHeaderTradeDelivery the document fails XSD validation.
func TestGenerate_BillingPeriodInSettlement(t *testing.T) {
	xmlData, err := Generate(billingPeriodInvoice())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	x := string(xmlData)
	delivery := x[strings.Index(x, "<ram:ApplicableHeaderTradeDelivery>"):strings.Index(x, "</ram:ApplicableHeaderTradeDelivery>")]
	if strings.Contains(delivery, "BillingSpecifiedPeriod") {
		t.Error("BillingSpecifiedPeriod must not be under ApplicableHeaderTradeDelivery")
	}
	settlement := x[strings.Index(x, "<ram:ApplicableHeaderTradeSettlement>"):]
	if !strings.Contains(settlement, "<ram:BillingSpecifiedPeriod>") {
		t.Fatal("BillingSpecifiedPeriod missing from ApplicableHeaderTradeSettlement")
	}
	if strings.Index(settlement, "<ram:ApplicableTradeTax>") > strings.Index(settlement, "<ram:BillingSpecifiedPeriod>") {
		t.Error("BillingSpecifiedPeriod must follow ApplicableTradeTax")
	}

	parsed, err := Parse(xmlData)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.BillingPeriod == nil || parsed.BillingPeriod.EndDate.Day() != 28 {
		t.Error("billing period should round-trip through Parse")
	}
}
