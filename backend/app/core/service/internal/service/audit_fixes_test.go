package service

import (
	"context"
	"testing"
	"time"

	kratosMD "github.com/go-kratos/kratos/v2/metadata"
	"github.com/stretchr/testify/assert"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	identityV1 "go-wind-ledger/api/gen/go/identity/service/v1"
	ledgerV1 "go-wind-ledger/api/gen/go/ledger/service/v1"
	"go-wind-ledger/pkg/metadata"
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

func TestValidateBudget(t *testing.T) {
	// Negative / zero / invalid amount
	for _, amt := range []string{"0", "-50", "NaN", "Inf", "bad"} {
		err := validateBudget(&ledgerV1.Budget{Amount: strPtr(amt)})
		assert.Error(t, err, "expected error for budget amount=%s", amt)
	}
	// End date before start date
	start := int64(2000)
	end := int64(1000)
	err := validateBudget(&ledgerV1.Budget{
		Amount:    strPtr("100"),
		StartDate: &start,
		EndDate:   &end,
	})
	assert.Error(t, err)
	// Valid budget
	end = 3000
	err = validateBudget(&ledgerV1.Budget{
		Amount:    strPtr("100.50"),
		StartDate: &start,
		EndDate:   &end,
	})
	assert.NoError(t, err)
}

func TestBalanceFlowService_NilAndZeroIDGuards(t *testing.T) {
	svc := &BalanceFlowService{}
	ctx := context.Background()
	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, &ledgerV1.CreateBalanceFlowRequest{})
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &ledgerV1.UpdateBalanceFlowRequest{})
	assert.Error(t, err)
	_, err = svc.Delete(ctx, &ledgerV1.DeleteBalanceFlowRequest{Id: 0})
	assert.Error(t, err)
	_, err = svc.Confirm(ctx, &ledgerV1.ConfirmBalanceFlowRequest{Id: 0})
	assert.Error(t, err)
}

func TestAccountService_AdjustBalance_Validation(t *testing.T) {
	svc := &AccountService{}
	ctx := context.Background()
	_, err := svc.AdjustBalance(ctx, nil)
	assert.Error(t, err)
	_, err = svc.AdjustBalance(ctx, &ledgerV1.AdjustBalanceRequest{Id: 0, Balance: "100"})
	assert.Error(t, err)
	for _, bal := range []string{"NaN", "Inf", "abc"} {
		_, err = svc.AdjustBalance(ctx, &ledgerV1.AdjustBalanceRequest{Id: 1, Balance: bal})
		assert.Error(t, err, "expected error for balance=%s", bal)
	}
}

func TestNoteDayService_ValidationGuards(t *testing.T) {
	svc := &NoteDayService{}
	ctx := context.Background()
	start := int64(2000)
	end := int64(1000)
	repeat := int32(1)
	interval := int32(1)
	_, err := svc.Create(ctx, &ledgerV1.CreateNoteDayRequest{
		Data: &ledgerV1.NoteDay{
			RepeatType: &repeat,
			Interval:   &interval,
			StartDate:  &start,
			EndDate:    &end,
		},
	})
	assert.Error(t, err)
	_, err = svc.Update(ctx, &ledgerV1.UpdateNoteDayRequest{Id: 1})
	assert.Error(t, err)
	_, err = svc.Run(ctx, &ledgerV1.RunNoteDayRequest{Id: 0})
	assert.Error(t, err)
	_, err = svc.Recall(ctx, &ledgerV1.RecallNoteDayRequest{Id: 0})
	assert.Error(t, err)
}

func makeServerOperatorCtx(userID int64) context.Context {
	encoded, _ := metadata.EncodeOperatorMetadata(metadata.NewUserOperator(userID, 1, 0, identityV1.DataScope_SELF))
	return kratosMD.NewServerContext(context.Background(), kratosMD.New(map[string][]string{
		"x-md-global-operator": {encoded},
	}))
}

func TestCheckNoteDayOwnership(t *testing.T) {
	ownerCtx := makeServerOperatorCtx(10)
	otherCtx := makeServerOperatorCtx(20)
	nd := &ledgerV1.NoteDay{UserId: i64Ptr(10)}

	assert.NoError(t, checkNoteDayOwnership(ownerCtx, nd))
	assert.Error(t, checkNoteDayOwnership(otherCtx, nd))
	assert.NoError(t, checkNoteDayOwnership(context.Background(), nd))
	assert.NoError(t, checkNoteDayOwnership(otherCtx, &ledgerV1.NoteDay{}))
}

func TestCsvTextField_NeutralizesFormulaInjection(t *testing.T) {
	assert.Equal(t, "'=SUM(A1:A2)", csvTextField("=SUM(A1:A2)"))
	assert.Equal(t, "'+1+1", csvTextField("+1+1"))
	assert.Equal(t, "'-cmd", csvTextField("-cmd"))
	assert.Equal(t, "'@evil", csvTextField("@evil"))
	assert.Equal(t, "normal", csvTextField("normal"))
	assert.Equal(t, "\"a,b\"", csvTextField("a,b"))
	// Numeric helper keeps negative amounts intact.
	assert.Equal(t, "-100.00", csvField("-100.00"))
}
