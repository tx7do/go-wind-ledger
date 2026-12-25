package data

import (
	"context"
	"math"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	"go-wind-ledger/app/core/service/internal/data/ent"
	"go-wind-ledger/app/core/service/internal/data/ent/account"
	"go-wind-ledger/app/core/service/internal/data/ent/balanceflow"
	"go-wind-ledger/app/core/service/internal/data/ent/categoryrelation"
	"go-wind-ledger/app/core/service/internal/data/ent/flowfile"
	"go-wind-ledger/app/core/service/internal/data/ent/predicate"
	"go-wind-ledger/app/core/service/internal/data/ent/tagrelation"

	ledgerV1 "go-wind-ledger/api/gen/go/ledger/service/v1"
)

type BalanceFlowRepo struct {
	entClient     *entCrud.EntClient[*ent.Client]
	log           *log.Helper
	mapper        *mapper.CopierMapper[ledgerV1.BalanceFlow, ent.BalanceFlow]
	typeConverter *mapper.EnumTypeConverter[ledgerV1.FlowType, balanceflow.Type]
	repository    *entCrud.Repository[
		ent.BalanceFlowQuery, ent.BalanceFlowSelect,
		ent.BalanceFlowCreate, ent.BalanceFlowCreateBulk,
		ent.BalanceFlowUpdate, ent.BalanceFlowUpdateOne,
		ent.BalanceFlowDelete,
		predicate.BalanceFlow,
		ledgerV1.BalanceFlow, ent.BalanceFlow,
	]
}

func NewBalanceFlowRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *BalanceFlowRepo {
	repo := &BalanceFlowRepo{
		log:       ctx.NewLoggerHelper("balanceflow/repo/core-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[ledgerV1.BalanceFlow, ent.BalanceFlow](),
		typeConverter: mapper.NewEnumTypeConverter[ledgerV1.FlowType, balanceflow.Type](
			ledgerV1.FlowType_name, ledgerV1.FlowType_value,
		),
	}
	repo.init()
	return repo
}

func (r *BalanceFlowRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.BalanceFlowQuery, ent.BalanceFlowSelect,
		ent.BalanceFlowCreate, ent.BalanceFlowCreateBulk,
		ent.BalanceFlowUpdate, ent.BalanceFlowUpdateOne,
		ent.BalanceFlowDelete,
		predicate.BalanceFlow,
		ledgerV1.BalanceFlow, ent.BalanceFlow,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(float64StringConverters)
	r.mapper.AppendConverters(r.typeConverter.NewConverterPair())
}

func (r *BalanceFlowRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*ledgerV1.ListBalanceFlowResponse, error) {
	if req == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid parameter")
	}
	builder := r.entClient.Client().BalanceFlow.Query()
	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &ledgerV1.ListBalanceFlowResponse{Total: 0}, nil
	}
	return &ledgerV1.ListBalanceFlowResponse{Total: ret.Total, Items: ret.Items}, nil
}

func (r *BalanceFlowRepo) Get(ctx context.Context, id int64) (*ledgerV1.BalanceFlow, error) {
	entity, err := r.entClient.Client().BalanceFlow.Query().Where(balanceflow.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("balance flow not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get balance flow failed")
	}
	return r.mapper.ToDTO(entity), nil
}

// CreateFlow creates a balance flow.
func (r *BalanceFlowRepo) CreateFlow(ctx context.Context, data *ledgerV1.BalanceFlow) (*ledgerV1.BalanceFlow, error) {
	if data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid parameter")
	}
	now := time.Now().UnixMilli()
	builder := r.entClient.Client().BalanceFlow.Create().
		SetNillableBookID(data.BookId).
		SetNillableAmount(strPtrToFloatPtr(data.Amount)).
		SetNillableConvertedAmount(strPtrToFloatPtr(data.ConvertedAmount)).
		SetNillableAccountID(data.AccountId).
		SetNillableToAccountID(data.ToAccountId).
		SetNillablePayeeID(data.PayeeId).
		SetNillableCreatorID(data.CreatorId).
		SetNillableCreateTime(data.CreateTime).
		SetNillableTitle(data.Title).
		SetNillableNotes(data.Notes).
		SetNillableConfirm(data.Confirm).
		SetNillableInclude(data.Include).
		SetInsertAt(now).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Type != nil {
		builder = builder.SetType(balanceflow.Type(data.Type.String()))
	}

	saved, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("create balance flow failed: %s", err.Error())
		return nil, ledgerV1.ErrorInternalServerError("create balance flow failed")
	}
	return r.mapper.ToDTO(saved), nil
}

func (r *BalanceFlowRepo) Update(ctx context.Context, id int64, data *ledgerV1.BalanceFlow, mask *fieldmaskpb.FieldMask) (*ledgerV1.BalanceFlow, error) {
	if data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid parameter")
	}
	builder := r.entClient.Client().BalanceFlow.UpdateOneID(id).
		SetUpdatedAt(time.Now())

	// Apply field updates based on FieldMask (or all fields if no mask)
	if mask == nil || len(mask.Paths) == 0 {
		builder = builder.
			SetNillableTitle(data.Title).
			SetNillableNotes(data.Notes)
	} else {
		for _, path := range mask.Paths {
			switch path {
			case "confirm":
				builder = builder.SetNillableConfirm(data.Confirm)
			case "title":
				builder = builder.SetNillableTitle(data.Title)
			case "notes":
				builder = builder.SetNillableNotes(data.Notes)
			case "include":
				builder = builder.SetNillableInclude(data.Include)
			case "amount":
				builder = builder.SetNillableAmount(strPtrToFloatPtr(data.Amount))
			case "converted_amount":
				builder = builder.SetNillableConvertedAmount(strPtrToFloatPtr(data.ConvertedAmount))
			case "account_id":
				builder = builder.SetNillableAccountID(data.AccountId)
			case "to_account_id":
				builder = builder.SetNillableToAccountID(data.ToAccountId)
			case "payee_id":
				builder = builder.SetNillablePayeeID(data.PayeeId)
			case "create_time":
				builder = builder.SetNillableCreateTime(data.CreateTime)
			}
		}
	}

	updated, err := builder.Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("update balance flow failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *BalanceFlowRepo) Delete(ctx context.Context, id int64) error {
	return r.entClient.Client().BalanceFlow.DeleteOneID(id).Exec(ctx)
}

// === Core Accounting Logic ===

// isValidFinite checks that a float64 is neither NaN nor Inf.
func isValidFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func (r *BalanceFlowRepo) withTx(ctx context.Context, fn func(tx *ent.Tx) error) (err error) {
	tx, err := r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return ledgerV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				r.log.Errorf("rollback transaction failed: %s", rbErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("commit transaction failed: %s", commitErr.Error())
			err = ledgerV1.ErrorInternalServerError("commit transaction failed")
		}
	}()
	return fn(tx)
}

func (r *BalanceFlowRepo) createFlowTx(ctx context.Context, tx *ent.Tx, data *ledgerV1.BalanceFlow) (*ent.BalanceFlow, error) {
	now := time.Now().UnixMilli()
	builder := tx.BalanceFlow.Create().
		SetNillableBookID(data.BookId).
		SetNillableAmount(strPtrToFloatPtr(data.Amount)).
		SetNillableConvertedAmount(strPtrToFloatPtr(data.ConvertedAmount)).
		SetNillableAccountID(data.AccountId).
		SetNillableToAccountID(data.ToAccountId).
		SetNillablePayeeID(data.PayeeId).
		SetNillableCreatorID(data.CreatorId).
		SetNillableCreateTime(data.CreateTime).
		SetNillableTitle(data.Title).
		SetNillableNotes(data.Notes).
		SetNillableConfirm(data.Confirm).
		SetNillableInclude(data.Include).
		SetInsertAt(now).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Type != nil {
		builder = builder.SetType(balanceflow.Type(data.Type.String()))
	}

	return builder.Save(ctx)
}

func (r *BalanceFlowRepo) createRelationsTx(ctx context.Context, tx *ent.Tx, flowID int64, data *ledgerV1.BalanceFlow) error {
	if len(data.Categories) > 0 {
		bulk := make([]*ent.CategoryRelationCreate, 0, len(data.Categories))
		for _, c := range data.Categories {
			amt := StrToFloat(c.GetAmount())
			b := tx.CategoryRelation.Create().
				SetBalanceFlowID(flowID).
				SetCategoryID(c.GetCategoryId()).
				SetAmount(amt)
			if c.ConvertedAmount != nil && *c.ConvertedAmount != "" {
				b = b.SetConvertedAmount(StrToFloat(c.GetConvertedAmount()))
			} else {
				b = b.SetConvertedAmount(amt)
			}
			bulk = append(bulk, b)
		}
		if _, err := tx.CategoryRelation.CreateBulk(bulk...).Save(ctx); err != nil {
			return err
		}
	}
	if len(data.Tags) > 0 {
		bulk := make([]*ent.TagRelationCreate, 0, len(data.Tags))
		for _, t := range data.Tags {
			amt := StrToFloat(t.GetAmount())
			b := tx.TagRelation.Create().
				SetBalanceFlowID(flowID).
				SetTagID(t.GetTagId()).
				SetAmount(amt)
			if t.ConvertedAmount != nil && *t.ConvertedAmount != "" {
				b = b.SetConvertedAmount(StrToFloat(t.GetConvertedAmount()))
			} else {
				b = b.SetConvertedAmount(amt)
			}
			bulk = append(bulk, b)
		}
		if _, err := tx.TagRelation.CreateBulk(bulk...).Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *BalanceFlowRepo) deleteRelationsTx(ctx context.Context, tx *ent.Tx, flowID int64) error {
	if _, err := tx.CategoryRelation.Delete().
		Where(func(s *sql.Selector) { s.Where(sql.EQ("balance_flow_id", flowID)) }).Exec(ctx); err != nil {
		return err
	}
	if _, err := tx.TagRelation.Delete().
		Where(func(s *sql.Selector) { s.Where(sql.EQ("balance_flow_id", flowID)) }).Exec(ctx); err != nil {
		return err
	}
	return nil
}

func (r *BalanceFlowRepo) confirmBalanceTx(ctx context.Context, tx *ent.Tx, flow *ent.BalanceFlow) error {
	if flow == nil || flow.Confirm == nil || !*flow.Confirm || flow.AccountID == nil || *flow.AccountID == 0 || flow.Type == nil {
		return nil
	}
	amount := 0.0
	if flow.Amount != nil {
		amount = *flow.Amount
	}
	convertedAmount := amount
	if flow.ConvertedAmount != nil {
		convertedAmount = *flow.ConvertedAmount
	}
	if !isValidFinite(amount) || !isValidFinite(convertedAmount) {
		return ledgerV1.ErrorBadRequest("invalid flow amount")
	}

	switch *flow.Type {
	case balanceflow.TypeFlowTypeExpense:
		return tx.Account.UpdateOneID(*flow.AccountID).
			AddBalance(-amount).Exec(ctx)
	case balanceflow.TypeFlowTypeIncome:
		return tx.Account.UpdateOneID(*flow.AccountID).
			AddBalance(amount).Exec(ctx)
	case balanceflow.TypeFlowTypeTransfer:
		if flow.ToAccountID == nil || *flow.ToAccountID == 0 {
			return ledgerV1.ErrorBadRequest("target account required for transfer")
		}
		if *flow.AccountID == *flow.ToAccountID {
			return ledgerV1.ErrorBadRequest("source and target account cannot be the same")
		}
		if err := tx.Account.UpdateOneID(*flow.AccountID).
			AddBalance(-amount).Exec(ctx); err != nil {
			return err
		}
		return tx.Account.UpdateOneID(*flow.ToAccountID).
			AddBalance(convertedAmount).Exec(ctx)
	case balanceflow.TypeFlowTypeAdjust:
		return tx.Account.UpdateOneID(*flow.AccountID).
			SetBalance(amount).Exec(ctx)
	}
	return nil
}

func (r *BalanceFlowRepo) refundBalanceTx(ctx context.Context, tx *ent.Tx, flow *ent.BalanceFlow) error {
	if flow == nil || flow.Confirm == nil || !*flow.Confirm || flow.AccountID == nil || *flow.AccountID == 0 || flow.Type == nil {
		return nil
	}
	amount := 0.0
	if flow.Amount != nil {
		amount = *flow.Amount
	}
	switch *flow.Type {
	case balanceflow.TypeFlowTypeExpense:
		return tx.Account.UpdateOneID(*flow.AccountID).
			AddBalance(amount).Exec(ctx)
	case balanceflow.TypeFlowTypeIncome:
		return tx.Account.UpdateOneID(*flow.AccountID).
			AddBalance(-amount).Exec(ctx)
	case balanceflow.TypeFlowTypeTransfer:
		if flow.ToAccountID == nil || *flow.ToAccountID == 0 {
			return ledgerV1.ErrorBadRequest("target account required for transfer")
		}
		if err := tx.Account.UpdateOneID(*flow.AccountID).
			AddBalance(amount).Exec(ctx); err != nil {
			return err
		}
		converted := amount
		if flow.ConvertedAmount != nil {
			converted = *flow.ConvertedAmount
		}
		return tx.Account.UpdateOneID(*flow.ToAccountID).
			AddBalance(-converted).Exec(ctx)
	case balanceflow.TypeFlowTypeAdjust:
		r.log.Warnf("cannot properly refund ADJUST flow id=%d", flow.ID)
		return nil
	}
	return nil
}

// CreateAtomic creates a balance flow, its category/tag relations, and applies
// balance updates (when confirm=true) in a single transaction.
func (r *BalanceFlowRepo) CreateAtomic(ctx context.Context, data *ledgerV1.BalanceFlow) (*ledgerV1.BalanceFlow, error) {
	var created *ent.BalanceFlow
	err := r.withTx(ctx, func(tx *ent.Tx) error {
		saved, err := r.createFlowTx(ctx, tx, data)
		if err != nil {
			r.log.Errorf("create balance flow failed: %s", err.Error())
			return ledgerV1.ErrorInternalServerError("create balance flow failed")
		}
		if err := r.createRelationsTx(ctx, tx, saved.ID, data); err != nil {
			r.log.Errorf("create flow relations failed: %s", err.Error())
			return ledgerV1.ErrorInternalServerError("create flow relations failed")
		}
		if saved.Confirm != nil && *saved.Confirm {
			if err := r.confirmBalanceTx(ctx, tx, saved); err != nil {
				r.log.Errorf("confirm balance failed: %s", err.Error())
				return err
			}
		}
		created = saved
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.mapper.ToDTO(created), nil
}

// UpdateAtomic replaces an existing flow inside a single transaction:
// creates new flow + relations, applies new balance (if confirmed), reassigns
// attachments, refunds old balance (if confirmed), deletes old relations and old flow.
func (r *BalanceFlowRepo) UpdateAtomic(ctx context.Context, oldID int64, data *ledgerV1.BalanceFlow) (*ledgerV1.BalanceFlow, error) {
	var created *ent.BalanceFlow
	err := r.withTx(ctx, func(tx *ent.Tx) error {
		oldFlow, err := tx.BalanceFlow.Query().Where(balanceflow.IDEQ(oldID)).Only(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return ledgerV1.ErrorNotFound("balance flow not found")
			}
			return ledgerV1.ErrorInternalServerError("get balance flow failed")
		}
		if oldFlow.Type != nil && *oldFlow.Type == balanceflow.TypeFlowTypeAdjust {
			return ledgerV1.ErrorBadRequest("adjust flow cannot be updated directly")
		}

		// Refund old balance first (inside tx)
		if err := r.refundBalanceTx(ctx, tx, oldFlow); err != nil {
			r.log.Errorf("refundBalance failed for old flow %d: %s", oldID, err.Error())
			return ledgerV1.ErrorInternalServerError("refund balance failed")
		}

		// Create new flow + relations
		saved, err := r.createFlowTx(ctx, tx, data)
		if err != nil {
			r.log.Errorf("create replacement balance flow failed: %s", err.Error())
			return ledgerV1.ErrorInternalServerError("create balance flow failed")
		}
		if err := r.createRelationsTx(ctx, tx, saved.ID, data); err != nil {
			r.log.Errorf("create replacement flow relations failed: %s", err.Error())
			return ledgerV1.ErrorInternalServerError("create flow relations failed")
		}
		if saved.Confirm != nil && *saved.Confirm {
			if err := r.confirmBalanceTx(ctx, tx, saved); err != nil {
				r.log.Errorf("confirm replacement balance failed: %s", err.Error())
				return err
			}
		}

		// Migrate attachments from old flow to new flow
		if _, err := tx.FlowFile.Update().
			Where(flowfile.FlowIDEQ(oldID)).
			SetFlowID(saved.ID).
			Save(ctx); err != nil {
			r.log.Errorf("migrate attachments from flow %d to %d failed: %s", oldID, saved.ID, err.Error())
			return ledgerV1.ErrorInternalServerError("migrate attachments failed")
		}

		// Clean up old relations and delete old flow
		if err := r.deleteRelationsTx(ctx, tx, oldID); err != nil {
			return ledgerV1.ErrorInternalServerError("delete old flow relations failed")
		}
		if err := tx.BalanceFlow.DeleteOneID(oldID).Exec(ctx); err != nil {
			return ledgerV1.ErrorInternalServerError("delete old balance flow failed")
		}

		created = saved
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.mapper.ToDTO(created), nil
}

// DeleteAtomic refunds (if confirmed), deletes relations, and deletes the flow
// inside a single transaction. Conditional delete prevents concurrent double-refund.
func (r *BalanceFlowRepo) DeleteAtomic(ctx context.Context, id int64) error {
	return r.withTx(ctx, func(tx *ent.Tx) error {
		flow, err := tx.BalanceFlow.Query().Where(balanceflow.IDEQ(id)).Only(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return ledgerV1.ErrorNotFound("balance flow not found")
			}
			return ledgerV1.ErrorInternalServerError("get balance flow failed")
		}

		if err := r.deleteRelationsTx(ctx, tx, id); err != nil {
			return ledgerV1.ErrorInternalServerError("delete flow relations failed")
		}

		affected, err := tx.BalanceFlow.Delete().Where(balanceflow.IDEQ(id)).Exec(ctx)
		if err != nil {
			return ledgerV1.ErrorInternalServerError("delete balance flow failed")
		}
		if affected == 0 {
			return ledgerV1.ErrorNotFound("balance flow not found")
		}

		if flow.Confirm != nil && *flow.Confirm {
			if err := r.refundBalanceTx(ctx, tx, flow); err != nil {
				r.log.Errorf("refund balance failed for flow id=%d: %s", id, err.Error())
				return ledgerV1.ErrorInternalServerError("refund balance failed, cannot delete flow")
			}
		}
		return nil
	})
}

// ConfirmAtomic atomically marks an unconfirmed flow as confirmed and applies
// its balance update inside a single transaction. Conditional update prevents
// concurrent double-confirm.
func (r *BalanceFlowRepo) ConfirmAtomic(ctx context.Context, id int64) (*ledgerV1.BalanceFlow, error) {
	var updated *ent.BalanceFlow
	err := r.withTx(ctx, func(tx *ent.Tx) error {
		flow, err := tx.BalanceFlow.Query().Where(balanceflow.IDEQ(id)).Only(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return ledgerV1.ErrorNotFound("balance flow not found")
			}
			return ledgerV1.ErrorInternalServerError("get balance flow failed")
		}
		if flow.Confirm != nil && *flow.Confirm {
			updated = flow
			return nil // already confirmed
		}

		affected, err := tx.BalanceFlow.Update().
			Where(
				balanceflow.IDEQ(id),
				balanceflow.Or(balanceflow.ConfirmIsNil(), balanceflow.ConfirmEQ(false)),
			).
			SetConfirm(true).
			SetUpdatedAt(time.Now()).
			Save(ctx)
		if err != nil {
			return ledgerV1.ErrorInternalServerError("persist confirm flag failed")
		}
		if affected == 0 {
			// Concurrent confirm won the race; return current state without double-applying balance.
			current, err := tx.BalanceFlow.Query().Where(balanceflow.IDEQ(id)).Only(ctx)
			if err != nil {
				return ledgerV1.ErrorInternalServerError("get balance flow failed")
			}
			updated = current
			return nil
		}

		confirmTrue := true
		flow.Confirm = &confirmTrue
		if err := r.confirmBalanceTx(ctx, tx, flow); err != nil {
			r.log.Errorf("confirm balance failed for flow id=%d: %s", id, err.Error())
			return ledgerV1.ErrorInternalServerError("confirm balance failed")
		}
		updated = flow
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.mapper.ToDTO(updated), nil
}

// ConfirmBalance updates account balances based on flow type.
func (r *BalanceFlowRepo) ConfirmBalance(ctx context.Context, flow *ledgerV1.BalanceFlow) error {
	if !flow.GetConfirm() || flow.GetAccountId() == 0 {
		return nil
	}
	amount := StrToFloat(flow.GetAmount())
	convertedAmount := amount
	if flow.ConvertedAmount != nil && *flow.ConvertedAmount != "" {
		convertedAmount = StrToFloat(flow.GetConvertedAmount())
	}

	switch flow.GetType() {
	case ledgerV1.FlowType_FLOW_TYPE_EXPENSE:
		return r.entClient.Client().Account.UpdateOneID(flow.GetAccountId()).
			AddBalance(-amount).Exec(ctx)
	case ledgerV1.FlowType_FLOW_TYPE_INCOME:
		return r.entClient.Client().Account.UpdateOneID(flow.GetAccountId()).
			AddBalance(amount).Exec(ctx)
	case ledgerV1.FlowType_FLOW_TYPE_TRANSFER:
		if flow.GetToAccountId() == 0 || flow.GetAccountId() == flow.GetToAccountId() {
			return ledgerV1.ErrorBadRequest("invalid transfer target account")
		}
		if err := r.entClient.Client().Account.UpdateOneID(flow.GetAccountId()).
			AddBalance(-amount).Exec(ctx); err != nil {
			return err
		}
		return r.entClient.Client().Account.UpdateOneID(flow.GetToAccountId()).
			AddBalance(convertedAmount).Exec(ctx)
	case ledgerV1.FlowType_FLOW_TYPE_ADJUST:
		return r.entClient.Client().Account.UpdateOneID(flow.GetAccountId()).
			SetBalance(amount).Exec(ctx)
	}
	return nil
}

// RefundBalance reverses confirmBalance when deleting a flow.
func (r *BalanceFlowRepo) RefundBalance(ctx context.Context, flow *ent.BalanceFlow) error {
	if flow == nil || flow.Confirm == nil || !*flow.Confirm || flow.AccountID == nil || flow.Type == nil {
		return nil
	}
	amount := 0.0
	if flow.Amount != nil {
		amount = *flow.Amount
	}
	switch *flow.Type {
	case balanceflow.TypeFlowTypeExpense:
		return r.entClient.Client().Account.UpdateOneID(*flow.AccountID).
			AddBalance(amount).Exec(ctx)
	case balanceflow.TypeFlowTypeIncome:
		return r.entClient.Client().Account.UpdateOneID(*flow.AccountID).
			AddBalance(-amount).Exec(ctx)
	case balanceflow.TypeFlowTypeTransfer:
		if flow.ToAccountID == nil || *flow.ToAccountID == 0 {
			return ledgerV1.ErrorBadRequest("target account required for transfer")
		}
		if err := r.entClient.Client().Account.UpdateOneID(*flow.AccountID).
			AddBalance(amount).Exec(ctx); err != nil {
			return err
		}
		converted := amount
		if flow.ConvertedAmount != nil {
			converted = *flow.ConvertedAmount
		}
		return r.entClient.Client().Account.UpdateOneID(*flow.ToAccountID).
			AddBalance(-converted).Exec(ctx)
	case balanceflow.TypeFlowTypeAdjust:
		r.log.Warnf("cannot properly refund ADJUST flow id=%d", flow.ID)
		return nil
	}
	return nil
}

// Statistics computes [expense, income, net] for the given book.
//
// book_id 作用域与 List 保持一致：当 bookID 为 0（调用方未指定，例如前端统计接口未传
// bookId）时不施加 book 过滤，避免 WHERE book_id = 0 把所有真实流水（book_id != 0）
// 排除在外导致统计恒为 0。多账本作用域的收口应通过鉴权层统一注入，不应在此处默认按 0 过滤。
func (r *BalanceFlowRepo) Statistics(ctx context.Context, bookID int64, confirmedOnly bool) (expense, income, net float64, err error) {
	baseQuery := r.entClient.Client().BalanceFlow.Query()
	if bookID != 0 {
		baseQuery = baseQuery.Where(balanceflow.BookIDEQ(bookID))
	}
	if confirmedOnly {
		baseQuery = baseQuery.Where(balanceflow.ConfirmEQ(true))
	}

	var expenseResult []struct {
		Sum float64 `json:"sum"`
	}
	expenseErr := baseQuery.Clone().
		Where(balanceflow.TypeEQ(balanceflow.TypeFlowTypeExpense)).
		Aggregate(ent.Sum(balanceflow.FieldConvertedAmount)).
		Scan(ctx, &expenseResult)
	if expenseErr != nil {
		r.log.Errorf("query expense sum failed: %s", expenseErr.Error())
		return 0, 0, 0, ledgerV1.ErrorInternalServerError("query expense statistics failed")
	}
	if len(expenseResult) > 0 {
		expense = expenseResult[0].Sum
	}

	var incomeResult []struct {
		Sum float64 `json:"sum"`
	}
	incomeErr := baseQuery.Clone().
		Where(balanceflow.TypeEQ(balanceflow.TypeFlowTypeIncome)).
		Aggregate(ent.Sum(balanceflow.FieldConvertedAmount)).
		Scan(ctx, &incomeResult)
	if incomeErr != nil {
		r.log.Errorf("query income sum failed: %s", incomeErr.Error())
		return 0, 0, 0, ledgerV1.ErrorInternalServerError("query income statistics failed")
	}
	if len(incomeResult) > 0 {
		income = incomeResult[0].Sum
	}

	net = income - expense
	return
}

func (r *BalanceFlowRepo) UpdateAccountBalance(ctx context.Context, accountID int64, newBalance float64) error {
	return r.entClient.Client().Account.UpdateOneID(accountID).SetBalance(newBalance).Exec(ctx)
}

func (r *BalanceFlowRepo) GetAccount(ctx context.Context, accountID int64) (*ent.Account, error) {
	return r.entClient.Client().Account.Query().Where(account.IDEQ(accountID)).Only(ctx)
}

func (r *BalanceFlowRepo) GetRawEntity(ctx context.Context, id int64) (*ent.BalanceFlow, error) {
	return r.entClient.Client().BalanceFlow.Query().Where(balanceflow.IDEQ(id)).Only(ctx)
}

// CategoryRelation helpers
type CategoryRelationItem struct {
	CategoryID      int64
	Amount          float64
	ConvertedAmount *float64
}

type TagRelationItem struct {
	TagID           int64
	Amount          float64
	ConvertedAmount *float64
}

func (r *BalanceFlowRepo) CreateCategoryRelations(ctx context.Context, flowID int64, categories []*CategoryRelationItem) error {
	bulk := make([]*ent.CategoryRelationCreate, 0, len(categories))
	for _, c := range categories {
		bulk = append(bulk, r.entClient.Client().CategoryRelation.Create().
			SetBalanceFlowID(flowID).
			SetCategoryID(c.CategoryID).
			SetAmount(c.Amount).
			SetNillableConvertedAmount(c.ConvertedAmount))
	}
	_, err := r.entClient.Client().CategoryRelation.CreateBulk(bulk...).Save(ctx)
	return err
}

func (r *BalanceFlowRepo) DeleteCategoryRelationsByFlow(ctx context.Context, flowID int64) error {
	_, err := r.entClient.Client().CategoryRelation.Delete().
		Where(func(s *sql.Selector) { s.Where(sql.EQ("balance_flow_id", flowID)) }).Exec(ctx)
	return err
}

func (r *BalanceFlowRepo) CreateTagRelations(ctx context.Context, flowID int64, tags []*TagRelationItem) error {
	bulk := make([]*ent.TagRelationCreate, 0, len(tags))
	for _, t := range tags {
		bulk = append(bulk, r.entClient.Client().TagRelation.Create().
			SetBalanceFlowID(flowID).
			SetTagID(t.TagID).
			SetAmount(t.Amount).
			SetNillableConvertedAmount(t.ConvertedAmount))
	}
	_, err := r.entClient.Client().TagRelation.CreateBulk(bulk...).Save(ctx)
	return err
}

func (r *BalanceFlowRepo) DeleteTagRelationsByFlow(ctx context.Context, flowID int64) error {
	_, err := r.entClient.Client().TagRelation.Delete().
		Where(func(s *sql.Selector) { s.Where(sql.EQ("balance_flow_id", flowID)) }).Exec(ctx)
	return err
}

// === Public query methods for ReportService ===

// QueryFlowsByType returns confirmed+included flows of a given type in a book.
func (r *BalanceFlowRepo) QueryFlowsByType(ctx context.Context, bookID int64, flowType balanceflow.Type) ([]*ent.BalanceFlow, error) {
	return r.entClient.Client().BalanceFlow.Query().
		Where(
			balanceflow.BookIDEQ(bookID),
			balanceflow.TypeEQ(flowType),
			balanceflow.ConfirmEQ(true),
			balanceflow.IncludeEQ(true),
		).
		All(ctx)
}

// QueryFlowsByBook returns all flows in a book ordered by create_time ascending.
func (r *BalanceFlowRepo) QueryFlowsByBook(ctx context.Context, bookID int64) ([]*ent.BalanceFlow, error) {
	return r.entClient.Client().BalanceFlow.Query().
		Where(balanceflow.BookIDEQ(bookID)).
		Order(ent.Asc(balanceflow.FieldCreateTime)).
		All(ctx)
}

// QueryCategoryRelationsByFlowIDs returns category relations for the given flow IDs.
func (r *BalanceFlowRepo) QueryCategoryRelationsByFlowIDs(ctx context.Context, flowIDs []int64) ([]*ent.CategoryRelation, error) {
	return r.entClient.Client().CategoryRelation.Query().
		Where(categoryrelation.BalanceFlowIDIn(flowIDs...)).
		All(ctx)
}

// QueryTagRelationsByFlowIDs returns tag relations for the given flow IDs.
func (r *BalanceFlowRepo) QueryTagRelationsByFlowIDs(ctx context.Context, flowIDs []int64) ([]*ent.TagRelation, error) {
	return r.entClient.Client().TagRelation.Query().
		Where(tagrelation.BalanceFlowIDIn(flowIDs...)).
		All(ctx)
}

// QueryAllCategories returns all categories (for name lookup).
func (r *BalanceFlowRepo) QueryAllCategories(ctx context.Context) ([]*ent.Category, error) {
	return r.entClient.Client().Category.Query().All(ctx)
}

// QueryAllTags returns all tags (for name lookup).
func (r *BalanceFlowRepo) QueryAllTags(ctx context.Context) ([]*ent.Tag, error) {
	return r.entClient.Client().Tag.Query().All(ctx)
}

// QueryAllPayees returns all payees (for name lookup).
func (r *BalanceFlowRepo) QueryAllPayees(ctx context.Context) ([]*ent.Payee, error) {
	return r.entClient.Client().Payee.Query().All(ctx)
}

// QueryEnabledAccounts returns enabled+included accounts (for balance report).
func (r *BalanceFlowRepo) QueryEnabledAccounts(ctx context.Context) ([]*ent.Account, error) {
	return r.entClient.Client().Account.Query().
		Where(account.EnableEQ(true), account.IncludeEQ(true)).
		All(ctx)
}
