package marketdata

import (
	"alpha-signal/internal/market"
	"context"
	"errors"
	"time"
)

var ErrQuoteSourceUnavailable = errors.New("quote source unavailable")

type Security struct {
	ID     int64
	Market market.Market
	Symbol string
	Name   string
}

type LatestQuote struct {
	Price         string
	ChangeAmount  string
	ChangePercent string
	QuoteTime     time.Time
}

type Provider interface {
	GetLatestQuote(ctx context.Context, security Security) (LatestQuote, error)
}

type UnavailableProvider struct{}

func (UnavailableProvider) GetLatestQuote(context.Context, Security) (LatestQuote, error) {
	return LatestQuote{}, ErrQuoteSourceUnavailable
}
