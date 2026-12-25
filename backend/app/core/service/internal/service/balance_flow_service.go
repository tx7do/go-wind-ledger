package service

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-ledger/app/core/service/internal/data"
	"go-wind-ledger/app/core/service/internal/data/ent"

	ledgerV1 "go-wind-ledger/api/gen/go/ledger/service/v1"
)

type BalanceFlowService struct {
	ledgerV1.UnimplementedBalanceFlowServiceServer
	flowRepo     *data.BalanceFlowRepo
	flowFileRepo *data.FlowFileRepo
	log          *log.Helper
}

func NewBalanceFlowService(ctx *bootstrap.Context, flowRepo *data.BalanceFlowRepo, flowFileRepo *data.FlowFileRepo) *BalanceFlowService {
	return &BalanceFlowService{
		log:          ctx.NewLoggerHelper("balanceflow/service/core-service"),
		flowRepo:     flowRepo,
		flowFileRepo: flowFileRepo,
	}
}

func (s *BalanceFlowService) List(ctx context.Context, req *paginationV1.PagingRequest) (*ledgerV1.ListBalanceFlowResponse, error) {
	return s.flowRepo.List(ctx, req)
}

func (s *BalanceFlowService) Get(ctx context.Context, req *ledgerV1.GetBalanceFlowRequest) (*ledgerV1.BalanceFlow, error) {
	return s.flowRepo.Get(ctx, req.GetId())
}

// validateAndNormalizeFlow validates flow fields, amounts, and normalizes defaults.
func validateAndNormalizeFlow(d *ledgerV1.BalanceFlow) error {
	if d == nil {
		return ledgerV1.ErrorBadRequest("invalid request")
	}
	if d.GetType() == ledgerV1.FlowType_FLOW_TYPE_UNSPECIFIED {
		return ledgerV1.ErrorBadRequest("flow type is required")
	}

	switch d.GetType() {
	case ledgerV1.FlowType_FLOW_TYPE_EXPENSE, ledgerV1.FlowType_FLOW_TYPE_INCOME:
		if len(d.Categories) == 0 {
			return ledgerV1.ErrorBadRequest("categories are required for expense/income")
		}
		if len(d.Categories) > 10 {
			return ledgerV1.ErrorBadRequest("max 10 categories per flow")
		}
		// Check for duplicate category IDs and validate positive finite amounts
		seen := make(map[int64]bool)
		var total float64
		var totalConverted float64
		hasConverted := false
		for _, cat := range d.Categories {
			if seen[cat.GetCategoryId()] {
				return ledgerV1.ErrorBadRequest("duplicate category in flow")
			}
			seen[cat.GetCategoryId()] = true
			amt, err := parsePositiveFinite(cat.GetAmount())
			if err != nil {
				return ledgerV1.ErrorBadRequest("category amount must be a positive number")
			}
			total += amt
			if cat.ConvertedAmount != nil && *cat.ConvertedAmount != "" && *cat.ConvertedAmount != "0" {
				conv, err := parsePositiveFinite(cat.GetConvertedAmount())
				if err != nil {
					return ledgerV1.ErrorBadRequest("category converted amount must be a positive number")
				}
				totalConverted += conv
				hasConverted = true
			} else {
				totalConverted += amt
			}
		}
		if d.Amount == nil || *d.Amount == "" || *d.Amount == "0" {
			totalStr := data.FloatToStr(total)
			d.Amount = &totalStr
		} else if _, err := parsePositiveFinite(*d.Amount); err != nil {
			return ledgerV1.ErrorBadRequest("amount must be a positive number")
		}
		if d.ConvertedAmount == nil || *d.ConvertedAmount == "" || *d.ConvertedAmount == "0" {
			if hasConverted {
				convStr := data.FloatToStr(totalConverted)
				d.ConvertedAmount = &convStr
			} else {
				amtStr := *d.Amount
				d.ConvertedAmount = &amtStr
			}
		} else if _, err := parsePositiveFinite(*d.ConvertedAmount); err != nil {
			return ledgerV1.ErrorBadRequest("converted amount must be a positive number")
		}
	case ledgerV1.FlowType_FLOW_TYPE_TRANSFER:
		if d.GetAccountId() == 0 || d.GetToAccountId() == 0 {
			return ledgerV1.ErrorBadRequest("source and target accounts required for transfer")
		}
		if d.GetAccountId() == d.GetToAccountId() {
			return ledgerV1.ErrorBadRequest("source and target account cannot be the same")
		}
		amt, err := parsePositiveFinite(d.GetAmount())
		if err != nil {
			return ledgerV1.ErrorBadRequest("transfer amount must be a positive number")
		}
		if d.ConvertedAmount == nil || *d.ConvertedAmount == "" || *d.ConvertedAmount == "0" {
			convStr := data.FloatToStr(amt)
			d.ConvertedAmount = &convStr
		} else if _, err := parsePositiveFinite(*d.ConvertedAmount); err != nil {
			return ledgerV1.ErrorBadRequest("converted amount must be a positive number")
		}
	case ledgerV1.FlowType_FLOW_TYPE_ADJUST:
		return ledgerV1.ErrorBadRequest("adjust flow must be created via account balance adjustment")
	}

	if d.CreateTime == nil || *d.CreateTime == 0 {
		now := time.Now().UnixMilli()
		d.CreateTime = &now
	}
	return nil
}

func parsePositiveFinite(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, ledgerV1.ErrorBadRequest("invalid positive number")
	}
	return v, nil
}

// Create handles the full flow creation logic atomically inside a DB transaction.
func (s *BalanceFlowService) Create(ctx context.Context, req *ledgerV1.CreateBalanceFlowRequest) (*ledgerV1.BalanceFlow, error) {
	if req == nil || req.Data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid request")
	}
	if err := validateAndNormalizeFlow(req.Data); err != nil {
		return nil, err
	}
	return s.flowRepo.CreateAtomic(ctx, req.Data)
}

// Update implements the atomic copy-then-delete pattern inside a single DB transaction.
// Locks book/type/confirm from old flow, refunds old balance, creates new, migrates files, deletes old.
func (s *BalanceFlowService) Update(ctx context.Context, req *ledgerV1.UpdateBalanceFlowRequest) (*ledgerV1.BalanceFlow, error) {
	if req == nil || req.Data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid request")
	}
	oldFlow, err := s.flowRepo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	// Lock book, type, confirm from old flow
	req.Data.BookId = oldFlow.BookId
	req.Data.Type = oldFlow.Type
	req.Data.Confirm = oldFlow.Confirm

	if err := validateAndNormalizeFlow(req.Data); err != nil {
		return nil, err
	}
	return s.flowRepo.UpdateAtomic(ctx, req.GetId(), req.Data)
}

func (s *BalanceFlowService) Delete(ctx context.Context, req *ledgerV1.DeleteBalanceFlowRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, ledgerV1.ErrorBadRequest("invalid id")
	}
	if err := s.flowRepo.DeleteAtomic(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// Confirm atomically sets confirm=true and updates account balances.
func (s *BalanceFlowService) Confirm(ctx context.Context, req *ledgerV1.ConfirmBalanceFlowRequest) (*ledgerV1.BalanceFlow, error) {
	if req == nil || req.GetId() == 0 {
		return nil, ledgerV1.ErrorBadRequest("invalid id")
	}
	return s.flowRepo.ConfirmAtomic(ctx, req.GetId())
}

func (s *BalanceFlowService) Statistics(ctx context.Context, req *ledgerV1.StatisticsRequest) (*ledgerV1.StatisticsResponse, error) {
	expense, income, net, err := s.flowRepo.Statistics(ctx, req.GetBookId(), req.GetConfirm())
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("statistics failed")
	}
	expenseStr := formatMoney(expense)
	incomeStr := formatMoney(income)
	netStr := formatMoney(net)
	return &ledgerV1.StatisticsResponse{
		Expense: expenseStr,
		Income:  incomeStr,
		Net:     netStr,
	}, nil
}

// oGetEntity gets raw ent entity (for refundBalance)
func (s *BalanceFlowService) oGetEntity(ctx context.Context, id int64) (*ent.BalanceFlow, error) {
	return s.flowRepo.GetRawEntity(ctx, id)
}

func formatMoney(v float64) string {
	return fmt.Sprintf("%.2f", v)
}
