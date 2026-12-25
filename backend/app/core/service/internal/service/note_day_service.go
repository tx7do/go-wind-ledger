package service

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-ledger/app/core/service/internal/data"
	"go-wind-ledger/pkg/metadata"

	ledgerV1 "go-wind-ledger/api/gen/go/ledger/service/v1"
)

type NoteDayService struct {
	ledgerV1.UnimplementedNoteDayServiceServer
	noteDayRepo *data.NoteDayRepo
	log         *log.Helper
}

func NewNoteDayService(ctx *bootstrap.Context, noteDayRepo *data.NoteDayRepo) *NoteDayService {
	return &NoteDayService{
		log:         ctx.NewLoggerHelper("noteday/service/core-service"),
		noteDayRepo: noteDayRepo,
	}
}

func (s *NoteDayService) List(ctx context.Context, req *paginationV1.PagingRequest) (*ledgerV1.ListNoteDayResponse, error) {
	return s.noteDayRepo.List(ctx, req)
}

func checkNoteDayOwnership(ctx context.Context, nd *ledgerV1.NoteDay) error {
	if nd == nil || nd.GetUserId() == 0 {
		return nil
	}
	if operator, err := metadata.FromServerContext(ctx); err == nil && operator.GetUserId() != 0 {
		if nd.GetUserId() != operator.GetUserId() {
			return ledgerV1.ErrorForbidden("cannot access another user's note day")
		}
	}
	return nil
}

func (s *NoteDayService) Get(ctx context.Context, req *ledgerV1.GetNoteDayRequest) (*ledgerV1.NoteDay, error) {
	nd, err := s.noteDayRepo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := checkNoteDayOwnership(ctx, nd); err != nil {
		return nil, err
	}
	return nd, nil
}

func (s *NoteDayService) Create(ctx context.Context, req *ledgerV1.CreateNoteDayRequest) (*ledgerV1.NoteDay, error) {
	if req == nil || req.Data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid request")
	}
	// Calculate totalCount based on date range and interval
	d := req.Data
	if d.UserId == nil || *d.UserId == 0 {
		if operator, err := metadata.FromServerContext(ctx); err == nil && operator.GetUserId() != 0 {
			uid := operator.GetUserId()
			d.UserId = &uid
		}
	}
	zero := int32(0)
	if d.RunCount == nil {
		d.RunCount = &zero
	}
	if d.RepeatType != nil && d.StartDate != nil {
		repeatType := d.GetRepeatType()
		if repeatType == 0 { // Once
			val := int32(1)
			d.TotalCount = &val
			d.EndDate = d.StartDate
			d.NextDate = d.StartDate
		} else if d.EndDate != nil && d.Interval != nil {
			if d.GetEndDate() < d.GetStartDate() {
				return nil, ledgerV1.ErrorBadRequest("end date must be on or after start date")
			}
			interval := d.GetInterval()
			if interval < 1 {
				interval = 1
			}
			var count int32
			diffMs := d.GetEndDate() - d.GetStartDate()
			diffDays := diffMs / (24 * 3600 * 1000)
			switch repeatType {
			case 1: // Daily
				count = int32(diffDays)/interval + 1
			case 2: // Monthly
				count = int32(diffDays/30)/interval + 1
			case 3: // Yearly
				count = int32(diffDays/365)/interval + 1
			}
			if count < 1 {
				count = 1
			}
			d.TotalCount = &count
			d.NextDate = d.StartDate
		}
	}
	return s.noteDayRepo.Create(ctx, req.Data)
}

func (s *NoteDayService) Update(ctx context.Context, req *ledgerV1.UpdateNoteDayRequest) (*ledgerV1.NoteDay, error) {
	if req == nil || req.Data == nil {
		return nil, ledgerV1.ErrorBadRequest("invalid request")
	}
	existing, err := s.noteDayRepo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := checkNoteDayOwnership(ctx, existing); err != nil {
		return nil, err
	}
	return s.noteDayRepo.Update(ctx, req.GetId(), req.Data, req.GetUpdateMask())
}

func (s *NoteDayService) Delete(ctx context.Context, req *ledgerV1.DeleteNoteDayRequest) (*emptypb.Empty, error) {
	existing, err := s.noteDayRepo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := checkNoteDayOwnership(ctx, existing); err != nil {
		return nil, err
	}
	if err := s.noteDayRepo.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func shiftNoteDayDate(currentMs int64, repeatType int32, interval int32, dir int) int64 {
	if repeatType == 0 || currentMs == 0 {
		return currentMs
	}
	if interval < 1 {
		interval = 1
	}
	step := int(interval) * dir
	t := time.UnixMilli(currentMs)
	switch repeatType {
	case 1: // Daily
		return t.AddDate(0, 0, step).UnixMilli()
	case 2: // Monthly
		return t.AddDate(0, step, 0).UnixMilli()
	case 3: // Yearly
		return t.AddDate(step, 0, 0).UnixMilli()
	default:
		return currentMs
	}
}

// Run advances nextDate by interval and increments runCount atomically.
func (s *NoteDayService) Run(ctx context.Context, req *ledgerV1.RunNoteDayRequest) (*ledgerV1.NoteDay, error) {
	if req == nil || req.GetId() == 0 {
		return nil, ledgerV1.ErrorBadRequest("invalid id")
	}
	nd, err := s.noteDayRepo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := checkNoteDayOwnership(ctx, nd); err != nil {
		return nil, err
	}
	currentRunCount := nd.GetRunCount()
	if nd.GetTotalCount() > 0 && currentRunCount >= nd.GetTotalCount() {
		return nil, ledgerV1.ErrorBadRequest("note day has already completed all runs")
	}

	nextDate := shiftNoteDayDate(nd.GetNextDate(), nd.GetRepeatType(), nd.GetInterval(), 1)
	runCount := currentRunCount + 1
	updated, err := s.noteDayRepo.UpdateNextDateCAS(ctx, req.GetId(), currentRunCount, nextDate, runCount)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("update next date failed")
	}
	if !updated {
		return nil, ledgerV1.ErrorConflict("note day state changed concurrently, please retry")
	}
	return s.noteDayRepo.Get(ctx, req.GetId())
}

// Recall reverses the Run operation atomically.
func (s *NoteDayService) Recall(ctx context.Context, req *ledgerV1.RecallNoteDayRequest) (*ledgerV1.NoteDay, error) {
	if req == nil || req.GetId() == 0 {
		return nil, ledgerV1.ErrorBadRequest("invalid id")
	}
	nd, err := s.noteDayRepo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := checkNoteDayOwnership(ctx, nd); err != nil {
		return nil, err
	}
	currentRunCount := nd.GetRunCount()
	if currentRunCount <= 0 {
		return nil, ledgerV1.ErrorBadRequest("no runs to recall")
	}

	nextDate := shiftNoteDayDate(nd.GetNextDate(), nd.GetRepeatType(), nd.GetInterval(), -1)
	runCount := currentRunCount - 1
	updated, err := s.noteDayRepo.UpdateNextDateCAS(ctx, req.GetId(), currentRunCount, nextDate, runCount)
	if err != nil {
		return nil, ledgerV1.ErrorInternalServerError("update next date failed")
	}
	if !updated {
		return nil, ledgerV1.ErrorConflict("note day state changed concurrently, please retry")
	}
	return s.noteDayRepo.Get(ctx, req.GetId())
}
