package data

import (
	"context"
	"time"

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
	"go-wind-ledger/app/core/service/internal/data/ent/predicate"

	ledgerV1 "go-wind-ledger/api/gen/go/ledger/service/v1"
)

type AccountRepo struct {
	entClient     *entCrud.EntClient[*ent.Client]
	log           *log.Helper
	mapper        *mapper.CopierMapper[ledgerV1.Account, ent.Account]
	typeConverter *mapper.EnumTypeConverter[ledgerV1.AccountType, account.Type]
	repository    *entCrud.Repository[
		ent.AccountQuery, ent.AccountSelect,
		ent.AccountCreate, ent.AccountCreateBulk,
		ent.AccountUpdate, ent.AccountUpdateOne,
		ent.AccountDelete,
		predicate.Account,
		ledgerV1.Account, ent.Account,
	]
}

func NewAccountRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *AccountRepo {
	repo := &AccountRepo{
		log:       ctx.NewLoggerHelper("account/repo/core-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[ledgerV1.Account, ent.Account](),
		typeConverter: mapper.NewEnumTypeConverter[ledgerV1.AccountType, account.Type](
			ledgerV1.AccountType_name, ledgerV1.AccountType_value,
		),
	}
	repo.init()
	return repo
}

func (r *AccountRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.AccountQuery, ent.AccountSelect,
		ent.AccountCreate, ent.AccountCreateBulk,
		ent.AccountUpdate, ent.AccountUpdateOne,
		ent.AccountDelete,
		predicate.Account,
		ledgerV1.Account, ent.Account,
	](r.mapper)
	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	r.mapper.AppendConverters(float64StringConverters)
	r.mapper.AppendConverters(r.typeConverter.NewConverterPair())
}

func (r *AccountRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*ledgerV1.ListAccountResponse, error) {
	if req == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid parameter")
	}
	builder := r.entClient.Client().Account.Query()
	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &ledgerV1.ListAccountResponse{Total: 0}, nil
	}
	return &ledgerV1.ListAccountResponse{Total: ret.Total, Items: ret.Items}, nil
}

func (r *AccountRepo) ListAll(ctx context.Context, includeDisabled bool) (*ledgerV1.ListAccountResponse, error) {
	q := r.entClient.Client().Account.Query()
	if !includeDisabled {
		q = q.Where(account.EnableEQ(true))
	}
	entities, err := q.All(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("query accounts failed")
	}
	items := make([]*ledgerV1.Account, 0, len(entities))
	for _, e := range entities {
		items = append(items, r.mapper.ToDTO(e))
	}
	return &ledgerV1.ListAccountResponse{Items: items, Total: int64(len(items))}, nil
}

func (r *AccountRepo) Get(ctx context.Context, id int64) (*ledgerV1.Account, error) {
	entity, err := r.entClient.Client().Account.Query().Where(account.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("account not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get account failed")
	}
	return r.mapper.ToDTO(entity), nil
}

func (r *AccountRepo) Create(ctx context.Context, data *ledgerV1.Account) (*ledgerV1.Account, error) {
	if data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid parameter")
	}
	builder := r.entClient.Client().Account.Create().
		SetNillableName(data.Name).
		SetNillableBalance(strPtrToFloatPtr(data.Balance)).
		SetNillableInitialBalance(strPtrToFloatPtr(data.InitialBalance)).
		SetNillableCreditLimit(strPtrToFloatPtr(data.CreditLimit)).
		SetNillableBillDay(data.BillDay).
		SetNillableApr(strPtrToFloatPtr(data.Apr)).
		SetNillableCurrencyCode(data.CurrencyCode).
		SetNillableNo(data.No).
		SetNillableInclude(data.Include).
		SetNillableCanExpense(data.CanExpense).
		SetNillableCanIncome(data.CanIncome).
		SetNillableCanTransferFrom(data.CanTransferFrom).
		SetNillableCanTransferTo(data.CanTransferTo).
		SetNillableNotes(data.Notes).
		SetNillableEnable(data.Enable).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Type != nil {
		builder = builder.SetType(account.Type(data.Type.String()))
	}

	saved, err := builder.Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("create account failed")
	}
	return r.mapper.ToDTO(saved), nil
}

func (r *AccountRepo) Update(ctx context.Context, id int64, data *ledgerV1.Account, mask *fieldmaskpb.FieldMask) (*ledgerV1.Account, error) {
	if data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid parameter")
	}
	builder := r.entClient.Client().Account.UpdateOneID(id).
		SetNillableName(data.Name).
		SetNillableInitialBalance(strPtrToFloatPtr(data.InitialBalance)).
		SetNillableCreditLimit(strPtrToFloatPtr(data.CreditLimit)).
		SetNillableBillDay(data.BillDay).
		SetNillableApr(strPtrToFloatPtr(data.Apr)).
		SetNillableNo(data.No).
		SetNillableInclude(data.Include).
		SetNillableCanExpense(data.CanExpense).
		SetNillableCanIncome(data.CanIncome).
		SetNillableCanTransferFrom(data.CanTransferFrom).
		SetNillableCanTransferTo(data.CanTransferTo).
		SetNillableNotes(data.Notes).
		SetNillableEnable(data.Enable).
		SetNillableUpdatedBy(data.UpdatedBy).
		SetUpdatedAt(time.Now())

	updated, err := builder.Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("update account failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *AccountRepo) Delete(ctx context.Context, id int64) error {
	count, err := r.entClient.Client().BalanceFlow.Query().
		Where(balanceflow.Or(balanceflow.AccountIDEQ(id), balanceflow.ToAccountIDEQ(id))).
		Count(ctx)
	if err != nil {
		return ledgerV1.ErrorInternalServerError("check account balance flows failed")
	}
	if count > 0 {
		return ledgerV1.ErrorConflict("account has related balance flows, cannot delete")
	}
	return r.entClient.Client().Account.DeleteOneID(id).Exec(ctx)
}

func boolVal(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}

func (r *AccountRepo) Toggle(ctx context.Context, id int64) (*ledgerV1.Account, error) {
	entity, err := r.entClient.Client().Account.Query().Where(account.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("account not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get account failed")
	}
	updated, err := r.entClient.Client().Account.UpdateOneID(id).SetEnable(!boolVal(entity.Enable)).Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("toggle account failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *AccountRepo) ToggleInclude(ctx context.Context, id int64) (*ledgerV1.Account, error) {
	entity, err := r.entClient.Client().Account.Query().Where(account.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("account not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get account failed")
	}
	updated, err := r.entClient.Client().Account.UpdateOneID(id).SetInclude(!boolVal(entity.Include)).Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("toggle account include failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *AccountRepo) ToggleCanExpense(ctx context.Context, id int64) (*ledgerV1.Account, error) {
	entity, err := r.entClient.Client().Account.Query().Where(account.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("account not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get account failed")
	}
	updated, err := r.entClient.Client().Account.UpdateOneID(id).SetCanExpense(!boolVal(entity.CanExpense)).Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("toggle account can_expense failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *AccountRepo) ToggleCanIncome(ctx context.Context, id int64) (*ledgerV1.Account, error) {
	entity, err := r.entClient.Client().Account.Query().Where(account.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("account not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get account failed")
	}
	updated, err := r.entClient.Client().Account.UpdateOneID(id).SetCanIncome(!boolVal(entity.CanIncome)).Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("toggle account can_income failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *AccountRepo) ToggleCanTransferFrom(ctx context.Context, id int64) (*ledgerV1.Account, error) {
	entity, err := r.entClient.Client().Account.Query().Where(account.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("account not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get account failed")
	}
	updated, err := r.entClient.Client().Account.UpdateOneID(id).SetCanTransferFrom(!boolVal(entity.CanTransferFrom)).Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("toggle account can_transfer_from failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *AccountRepo) ToggleCanTransferTo(ctx context.Context, id int64) (*ledgerV1.Account, error) {
	entity, err := r.entClient.Client().Account.Query().Where(account.IDEQ(id)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ledgerV1.ErrorNotFound("account not found")
		}
		return nil, ledgerV1.ErrorInternalServerError("get account failed")
	}
	updated, err := r.entClient.Client().Account.UpdateOneID(id).SetCanTransferTo(!boolVal(entity.CanTransferTo)).Save(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("toggle account can_transfer_to failed")
	}
	return r.mapper.ToDTO(updated), nil
}

func (r *AccountRepo) UpdateBalance(ctx context.Context, id int64, newBalance float64) error {
	_, err := r.entClient.Client().Account.UpdateOneID(id).SetBalance(newBalance).Save(ctx)
	return err
}

// AdjustBalanceAtomic updates the account balance and creates an ADJUST flow
// record inside a single transaction.
func (r *AccountRepo) AdjustBalanceAtomic(ctx context.Context, id int64, newBalance float64, bookID int64, title, notes *string, createTime int64) (*ledgerV1.Account, error) {
	tx, err := r.entClient.Client().Tx(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("start transaction failed")
	}
	var opErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if opErr != nil {
			_ = tx.Rollback()
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			opErr = ledgerV1.ErrorInternalServerError("commit transaction failed")
		}
	}()

	updated, err := tx.Account.UpdateOneID(id).
		SetBalance(newBalance).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			opErr = ledgerV1.ErrorNotFound("account not found")
		} else {
			opErr = ledgerV1.ErrorInternalServerError("update balance failed")
		}
		return nil, opErr
	}

	now := time.Now().UnixMilli()
	if createTime == 0 {
		createTime = now
	}
	confirmTrue := true
	includeTrue := true
	_, err = tx.BalanceFlow.Create().
		SetType(balanceflow.TypeFlowTypeAdjust).
		SetAccountID(id).
		SetAmount(newBalance).
		SetConvertedAmount(newBalance).
		SetBookID(bookID).
		SetNillableTitle(title).
		SetNillableNotes(notes).
		SetConfirm(confirmTrue).
		SetInclude(includeTrue).
		SetCreateTime(createTime).
		SetInsertAt(now).
		SetCreatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		r.log.Errorf("failed to create ADJUST flow for account id=%d new=%.2f: %s", id, newBalance, err.Error())
		opErr = ledgerV1.ErrorInternalServerError("create adjust flow failed")
		return nil, opErr
	}

	return r.mapper.ToDTO(updated), nil
}

// Overview returns an aggregated view of assets and debts based on accounts
// that are enabled (enable=true) and included in statistics (include=true).
//
// Classification by type:
//   - CHECKING / ASSET  -> assets (balance taken as-is, expected positive)
//   - CREDIT  / DEBT    -> debts  (balance negated, since liabilities are stored negative)
func (r *AccountRepo) Overview(ctx context.Context) (*ledgerV1.OverviewResponse, error) {
	entities, err := r.entClient.Client().Account.Query().
		Where(
			account.EnableEQ(true),
			account.IncludeEQ(true),
		).
		All(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("query accounts for overview failed")
	}

	return computeAccountOverview(entities), nil
}

// computeAccountOverview aggregates assets, debts, and net worth without
// silently clamping overdrawn asset accounts or overpaid liability accounts,
// keeping the calculation consistent with ReportService.Balance.
func computeAccountOverview(entities []*ent.Account) *ledgerV1.OverviewResponse {
	var (
		totalAssets float64
		totalDebts  float64
		assets      []*ledgerV1.AccountAsset
		debts       []*ledgerV1.AccountAsset
	)

	for _, e := range entities {
		balance := 0.0
		if e.Balance != nil {
			balance = *e.Balance
		}
		currencyCode := ""
		if e.CurrencyCode != nil {
			currencyCode = *e.CurrencyCode
		}
		name := ""
		if e.Name != nil {
			name = *e.Name
		}
		typeName := ""
		if e.Type != nil {
			typeName = (*e.Type).String()
		}

		isDebt := false
		if e.Type != nil {
			switch *e.Type {
			case account.TypeAccountTypeCredit, account.TypeAccountTypeDebt:
				isDebt = true
			}
		}

		if isDebt {
			// Liabilities: balance is stored negative for owed amounts; negate it
			// so positive debt reduces net worth and overpayment (positive balance)
			// becomes negative debt that increases net worth.
			debtValue := -balance
			totalDebts += debtValue
			debts = append(debts, &ledgerV1.AccountAsset{
				Name:         name,
				Type:         typeName,
				Balance:      FloatToStr(debtValue),
				CurrencyCode: currencyCode,
			})
		} else {
			// Assets: report signed balance as-is so overdrafts reduce net worth.
			totalAssets += balance
			assets = append(assets, &ledgerV1.AccountAsset{
				Name:         name,
				Type:         typeName,
				Balance:      FloatToStr(balance),
				CurrencyCode: currencyCode,
			})
		}
	}

	return &ledgerV1.OverviewResponse{
		TotalAssets: FloatToStr(totalAssets),
		TotalDebts:  FloatToStr(totalDebts),
		NetWorth:    FloatToStr(totalAssets - totalDebts),
		Assets:      assets,
		Debts:       debts,
	}
}

// Statistics returns aggregated balance/credit figures across all enabled
// accounts. An optional currency_code filter may be applied.
func (r *AccountRepo) Statistics(ctx context.Context, currencyCode string) (*ledgerV1.AccountStatisticsResponse, error) {
	q := r.entClient.Client().Account.Query().Where(account.EnableEQ(true))
	if currencyCode != "" {
		q = q.Where(account.CurrencyCodeEQ(currencyCode))
	}

	entities, err := q.All(ctx)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("query accounts for statistics failed")
	}

	var (
		totalBalance     float64
		totalCreditLimit float64
	)

	for _, e := range entities {
		if e.Balance != nil {
			totalBalance += *e.Balance
		}
		if e.CreditLimit != nil {
			totalCreditLimit += *e.CreditLimit
		}
	}

	return &ledgerV1.AccountStatisticsResponse{
		TotalBalance:     FloatToStr(totalBalance),
		TotalCreditLimit: FloatToStr(totalCreditLimit),
		TotalAvailable:   FloatToStr(totalBalance + totalCreditLimit),
	}, nil
}
