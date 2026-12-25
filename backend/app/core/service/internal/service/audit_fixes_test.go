package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	ledgerV1 "go-wind-ledger/api/gen/go/ledger/service/v1"
)

func TestValidateAndNormalizeFlow_RejectsDirectAdjust(t *testing.T) {
	err := validateAndNormalizeFlow(&ledgerV1.BalanceFlow{
		Type:      ledgerV1.FlowType_FLOW_TYPE_ADJUST.Enum(),
		AccountId: i64Ptr(1),
		Amount:    strPtr("100"),
	})
	assert.Error(t, err)
}

func TestValidateAndNormalizeFlow_RejectsNegativeOrZeroExpense(t *testing.T) {
	for _, amt := range []string{"0", "-10", "NaN", "Inf", "abc"} {
		err := validateAndNormalizeFlow(&ledgerV1.BalanceFlow{
			Type:      ledgerV1.FlowType_FLOW_TYPE_EXPENSE.Enum(),
			AccountId: i64Ptr(1),
			Categories: []*ledgerV1.CategoryRelation{
				{CategoryId: 1, Amount: amt},
			},
		})
		assert.Error(t, err, "expected error for amount=%s", amt)
	}
}

func TestValidateAndNormalizeFlow_DefaultsConvertedAmount(t *testing.T) {
	d := &ledgerV1.BalanceFlow{
		Type:      ledgerV1.FlowType_FLOW_TYPE_EXPENSE.Enum(),
		AccountId: i64Ptr(1),
		Categories: []*ledgerV1.CategoryRelation{
			{CategoryId: 1, Amount: "25.50"},
			{CategoryId: 2, Amount: "14.50"},
		},
	}
	err := validateAndNormalizeFlow(d)
	assert.NoError(t, err)
	assert.Equal(t, "40.00", d.GetAmount())
	assert.Equal(t, "40.00", d.GetConvertedAmount())
	assert.NotZero(t, d.GetCreateTime())
}

func TestValidateAndNormalizeFlow_TransferChecks(t *testing.T) {
	// Same source and target account
	err := validateAndNormalizeFlow(&ledgerV1.BalanceFlow{
		Type:        ledgerV1.FlowType_FLOW_TYPE_TRANSFER.Enum(),
		AccountId:   i64Ptr(1),
		ToAccountId: i64Ptr(1),
		Amount:      strPtr("50"),
	})
	assert.Error(t, err)

	// Valid transfer defaults converted_amount to amount
	d := &ledgerV1.BalanceFlow{
		Type:        ledgerV1.FlowType_FLOW_TYPE_TRANSFER.Enum(),
		AccountId:   i64Ptr(1),
		ToAccountId: i64Ptr(2),
		Amount:      strPtr("50"),
	}
	err = validateAndNormalizeFlow(d)
	assert.NoError(t, err)
	assert.Equal(t, "50.00", d.GetConvertedAmount())
}

func TestShiftNoteDayDate(t *testing.T) {
	base := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC).UnixMilli()
	// Once keeps date
	assert.Equal(t, base, shiftNoteDayDate(base, 0, 1, 1))
	assert.Equal(t, base, shiftNoteDayDate(base, 0, 1, -1))
	// Monthly forward/backward uses calendar month
	nextMonth := shiftNoteDayDate(base, 2, 1, 1)
	assert.Equal(t, time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC).UnixMilli(), nextMonth)
	assert.Equal(t, base, shiftNoteDayDate(nextMonth, 2, 1, -1))
}

func TestCurrencyService_ChangeRate_RejectsNegativeAndInvalid(t *testing.T) {
	svc := newTestCurrencyService()
	for _, r := range []string{"-1.5", "0", "NaN", "Inf"} {
		_, err := svc.ChangeRate(context.Background(), &ledgerV1.ChangeRateRequest{
			Id:   1,
			Rate: r,
		})
		assert.Error(t, err, "expected error for rate=%s", r)
	}
}

func TestCurrencyService_List_ZeroPageNoPanic(t *testing.T) {
	svc := newTestCurrencyService()
	resp, err := svc.List(context.Background(), &paginationV1.PagingRequest{
		Page:     uint32Ptr(0),
		PageSize: uint32Ptr(0),
	})
	assert.NoError(t, err)
	assert.Len(t, resp.Items, 10)
}
