package cii

import (
	"strings"
	"testing"
	"time"

	"github.com/solarpush/fx/pkg/invoice"
)

// franchiseInvoice : autofacture (389) d'un vendeur français en franchise en
// base de TVA (art. 293 B du CGI), sans n° de TVA intracommunautaire.
func franchiseInvoice() *invoice.Invoice {
	return &invoice.Invoice{
		Version: "1.0",
		Profile: "EN16931",
		Invoice: invoice.Details{
			Number:    "AF-0001",
			Type:      "389",
			IssueDate: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
			Currency:  "EUR",
		},
		Seller: invoice.Party{
			Name:            "Camille Exemple EI",
			Registration:    "987654324",
			TaxRegistration: "987654324",
			Address:         invoice.Address{Street: "3 rue du Test", PostalCode: "69001", City: "Lyon", Country: "FR"},
		},
		Buyer: invoice.Party{
			Name:    "Acheteur SAS",
			VatID:   "FR11123456782",
			Address: invoice.Address{Street: "10 rue de l'Exemple", PostalCode: "75011", City: "Paris", Country: "FR"},
		},
		BillingPeriod: &invoice.BillingPeriod{
			StartDate: time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
		},
		Lines: []invoice.Line{{
			ID: "1", Description: "Prestations", Quantity: 1, Unit: "C62",
			UnitPrice: 200, TotalExclVat: 200, TotalInclVat: 200, VatCategoryCode: "E",
		}},
		Totals: invoice.Totals{
			SubtotalExclVat: 200, TotalInclVat: 200, AmountDue: 200,
			VatBreakdown: []invoice.VatBreakdown{{
				TaxableAmount: 200, CategoryCode: "E",
				ExemptionReason:     "TVA non applicable, art. 293 B du CGI",
				ExemptionReasonCode: "VATEX-FR-FRANCHISE",
			}},
		},
	}
}

func TestGenerate_ExemptVATCategory(t *testing.T) {
	xmlData, err := Generate(franchiseInvoice())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	x := string(xmlData)
	for _, want := range []string{
		"<ram:TypeCode>389</ram:TypeCode>",
		"<ram:ExemptionReason>TVA non applicable, art. 293 B du CGI</ram:ExemptionReason>",
		"<ram:ExemptionReasonCode>VATEX-FR-FRANCHISE</ram:ExemptionReasonCode>",
		`<ram:ID schemeID="FC">987654324</ram:ID>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("XML should contain %s", want)
		}
	}
	if strings.Contains(x, "<ram:CategoryCode>S</ram:CategoryCode>") {
		t.Error("an exempt invoice must not carry category S")
	}
	// CII order inside the header tax: ExemptionReason before BasisAmount,
	// ExemptionReasonCode after CategoryCode.
	hdr := x[strings.LastIndex(x, "<ram:ApplicableTradeTax>"):]
	if !(strings.Index(hdr, "ExemptionReason>") < strings.Index(hdr, "BasisAmount") &&
		strings.Index(hdr, "CategoryCode") < strings.Index(hdr, "ExemptionReasonCode")) {
		t.Error("ExemptionReason/ExemptionReasonCode are not in CII order")
	}
}

func TestGenerate_DefaultCategoryStaysStandard(t *testing.T) {
	inv := franchiseInvoice()
	inv.Lines[0].VatCategoryCode = ""
	inv.Totals.VatBreakdown[0] = invoice.VatBreakdown{Rate: 20, TaxableAmount: 200, VatAmount: 40}
	xmlData, err := Generate(inv)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if strings.Count(string(xmlData), "<ram:CategoryCode>S</ram:CategoryCode>") != 2 {
		t.Error("without vat_category_code, line and breakdown should default to S")
	}
}

func mustGenerate(t *testing.T, inv *invoice.Invoice) []byte {
	t.Helper()
	b, err := Generate(inv)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return b
}
