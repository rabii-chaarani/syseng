package broker

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type reviewHandler = func(context.Context, api.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error)

func NewDesignReviewHandler(model func(context.Context, bc.ModelEvidencePort) error) reviewHandler {
	return protectedReview[api.ReviewDesign]("UC07", gateway.ReviewProviders{Model: model})
}

func NewTraceHandler(model func(context.Context, bc.ModelEvidencePort) error, repository func(context.Context, bc.RepositoryEvidencePort) error) reviewHandler {
	return protectedReview[api.TraceCorrespondences]("UC09", gateway.ReviewProviders{Model: model, Repository: repository})
}

func protectedReview[T interface {
	api.ReviewDesign | api.TraceCorrespondences
	api.WorkflowCall
}](uc string, providers gateway.ReviewProviders) reviewHandler {
	return func(ctx context.Context, caller api.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		owner := ReviewEvidenceOwner(uc)
		if ctx == nil || ctx.Err() != nil || owner == nil {
			return nil, errors.New("review unavailable")
		}
		request, lifetime, err := engineeradmission.ConsumeReview[T](ctx, caller, payload)
		if err != nil {
			return nil, err
		}
		run, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(lifetime, cancel)
		defer stop()
		reply, err := providers.Review(run, caller, request, owner)
		if err != nil {
			return nil, err
		}
		if lifetime.Err() != nil || run.Err() != nil || os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" {
			return nil, errors.New("review retired")
		}
		return json.Marshal(reply)
	}
}
