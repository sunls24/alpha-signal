package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"alpha-signal/internal/market"
	"alpha-signal/internal/marketdata"
	"alpha-signal/internal/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrSecurityNotFound = errors.New("security not found")
	ErrInvalidQuote     = errors.New("invalid quote")
)

type quoteStore interface {
	GetSecurity(ctx context.Context, id int64) (store.Security, error)
	GetQuote(ctx context.Context, securityID int64) (store.Quote, error)
	UpsertQuote(ctx context.Context, arg store.UpsertQuoteParams) (store.Quote, error)
}

type QuoteService struct {
	store    quoteStore
	provider marketdata.Provider
}

type RefreshQuoteResult struct {
	Success  bool
	Quote    *QuoteRecord
	FetchErr error
}

type QuoteRecord struct {
	SecurityID    int64
	Price         string
	ChangeAmount  string
	ChangePercent string
	QuoteTime     time.Time
	UpdatedAt     time.Time
}

func NewQuoteService(store quoteStore, provider marketdata.Provider) *QuoteService {
	if provider == nil {
		provider = marketdata.UnavailableProvider{}
	}
	return &QuoteService{
		store:    store,
		provider: provider,
	}
}

func (s *QuoteService) RefreshQuote(ctx context.Context, securityID int64) (RefreshQuoteResult, error) {
	security, err := s.store.GetSecurity(ctx, securityID)
	if errors.Is(err, pgx.ErrNoRows) {
		return RefreshQuoteResult{}, ErrSecurityNotFound
	}
	if err != nil {
		return RefreshQuoteResult{}, fmt.Errorf("get security: %w", err)
	}

	latest, err := s.provider.GetLatestQuote(ctx, marketdata.Security{
		ID:     security.ID,
		Market: market.Market(security.Market),
		Symbol: security.Symbol,
		Name:   security.Name,
	})
	if err != nil {
		quote, quoteErr := s.store.GetQuote(ctx, securityID)
		if errors.Is(quoteErr, pgx.ErrNoRows) {
			return RefreshQuoteResult{Success: false, FetchErr: err}, nil
		}
		if quoteErr != nil {
			return RefreshQuoteResult{}, fmt.Errorf("get current quote: %w", quoteErr)
		}
		record, recordErr := quoteToRecord(quote)
		if recordErr != nil {
			return RefreshQuoteResult{}, recordErr
		}
		return RefreshQuoteResult{Success: false, Quote: &record, FetchErr: err}, nil
	}

	upsertArg, err := latestQuoteToUpsertArg(securityID, latest)
	if err != nil {
		return RefreshQuoteResult{}, err
	}
	quote, err := s.store.UpsertQuote(ctx, upsertArg)
	if err != nil {
		return RefreshQuoteResult{}, fmt.Errorf("upsert quote: %w", err)
	}
	record, err := quoteToRecord(quote)
	if err != nil {
		return RefreshQuoteResult{}, err
	}
	return RefreshQuoteResult{Success: true, Quote: &record}, nil
}

func latestQuoteToUpsertArg(securityID int64, quote marketdata.LatestQuote) (store.UpsertQuoteParams, error) {
	price, err := numericFromDecimalString(quote.Price)
	if err != nil {
		return store.UpsertQuoteParams{}, fmt.Errorf("%w: price: %w", ErrInvalidQuote, err)
	}
	changeAmount, err := numericFromDecimalString(quote.ChangeAmount)
	if err != nil {
		return store.UpsertQuoteParams{}, fmt.Errorf("%w: change amount: %w", ErrInvalidQuote, err)
	}
	changePercent, err := numericFromDecimalString(quote.ChangePercent)
	if err != nil {
		return store.UpsertQuoteParams{}, fmt.Errorf("%w: change percent: %w", ErrInvalidQuote, err)
	}
	if quote.QuoteTime.IsZero() {
		return store.UpsertQuoteParams{}, fmt.Errorf("%w: quote time is required", ErrInvalidQuote)
	}

	return store.UpsertQuoteParams{
		SecurityID:    securityID,
		Price:         price,
		ChangeAmount:  changeAmount,
		ChangePercent: changePercent,
		QuoteTime:     pgtype.Timestamptz{Time: quote.QuoteTime, Valid: true},
	}, nil
}

func numericFromDecimalString(value string) (pgtype.Numeric, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.Numeric{}, errors.New("empty decimal")
	}
	var numeric pgtype.Numeric
	if err := numeric.Scan(value); err != nil {
		return pgtype.Numeric{}, err
	}
	if !numeric.Valid || numeric.NaN || numeric.InfinityModifier != pgtype.Finite {
		return pgtype.Numeric{}, errors.New("decimal must be finite")
	}
	return numeric, nil
}

func quoteToRecord(quote store.Quote) (QuoteRecord, error) {
	price, err := numericToString(quote.Price)
	if err != nil {
		return QuoteRecord{}, fmt.Errorf("quote price: %w", err)
	}
	changeAmount, err := numericToString(quote.ChangeAmount)
	if err != nil {
		return QuoteRecord{}, fmt.Errorf("quote change amount: %w", err)
	}
	changePercent, err := numericToString(quote.ChangePercent)
	if err != nil {
		return QuoteRecord{}, fmt.Errorf("quote change percent: %w", err)
	}
	if !quote.QuoteTime.Valid {
		return QuoteRecord{}, errors.New("quote time is invalid")
	}
	if !quote.UpdatedAt.Valid {
		return QuoteRecord{}, errors.New("quote updated at is invalid")
	}

	return QuoteRecord{
		SecurityID:    quote.SecurityID,
		Price:         price,
		ChangeAmount:  changeAmount,
		ChangePercent: changePercent,
		QuoteTime:     quote.QuoteTime.Time,
		UpdatedAt:     quote.UpdatedAt.Time,
	}, nil
}

func numericToString(numeric pgtype.Numeric) (string, error) {
	value, err := numeric.Value()
	if err != nil {
		return "", err
	}
	if value == nil {
		return "", errors.New("numeric is invalid")
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("unexpected numeric value type %T", value)
	}
	return text, nil
}
