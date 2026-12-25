package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	"go-wind-ledger/app/core/service/internal/data/ent"
	"go-wind-ledger/app/core/service/internal/data/ent/account"
)

func TestComputeAccountOverview_PreservesSignedBalances(t *testing.T) {
	checking := account.TypeAccountTypeChecking
	credit := account.TypeAccountTypeCredit

	resp := computeAccountOverview([]*ent.Account{
		{Name: trans.Ptr("Cash"), Type: &checking, Balance: trans.Ptr(1000.0), CurrencyCode: trans.Ptr("CNY")},
		{Name: trans.Ptr("Overdrawn"), Type: &checking, Balance: trans.Ptr(-200.0), CurrencyCode: trans.Ptr("CNY")},
		{Name: trans.Ptr("Card"), Type: &credit, Balance: trans.Ptr(-300.0), CurrencyCode: trans.Ptr("CNY")},
		{Name: trans.Ptr("Overpaid Card"), Type: &credit, Balance: trans.Ptr(50.0), CurrencyCode: trans.Ptr("CNY")},
	})

	// totalAssets = 1000 + (-200) = 800
	assert.Equal(t, "800.00", resp.GetTotalAssets())
	// totalDebts = 300 + (-50) = 250
	assert.Equal(t, "250.00", resp.GetTotalDebts())
	// netWorth = 800 - 250 = 550 (exact signed sum: 1000 - 200 - 300 + 50)
	assert.Equal(t, "550.00", resp.GetNetWorth())
	assert.Len(t, resp.GetAssets(), 2)
	assert.Len(t, resp.GetDebts(), 2)
}
