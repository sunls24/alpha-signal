package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"alpha-signal/internal/api"
	"alpha-signal/internal/market"
	"alpha-signal/internal/marketdata"
	"alpha-signal/internal/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sunls24/gox/server"
)

const (
	maxListedSecurities int32 = 20
)

type ListSecuritiesRequest struct {
	Keyword string        `query:"keyword"`
	Market  market.Market `query:"market"`
}

type SecurityIDRequest struct {
	ID int64 `param:"id"`
}

type ListSecuritiesResponse struct {
	Items []SecurityResponse `json:"items"`
}

type SecurityResponse struct {
	ID     int64          `json:"id"`
	Market market.Market  `json:"market"`
	Symbol string         `json:"symbol"`
	Name   string         `json:"name"`
	Quote  *QuoteResponse `json:"quote"`
}

type QuoteResponse struct {
	Price         json.Number `json:"price"`
	ChangeAmount  json.Number `json:"change_amount"`
	ChangePercent json.Number `json:"change_percent"`
	QuoteTime     time.Time   `json:"quote_time"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

type RefreshSecurityQuoteResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Quote   *QuoteResponse `json:"quote"`
}

func ListSecurities(ctx context.Context, req ListSecuritiesRequest) (*ListSecuritiesResponse, error) {
	if !req.Market.Valid() {
		return nil, errors.New("market is invalid")
	}
	queries := api.Queries(ctx)
	rows, err := queries.ListSecuritiesWithQuotes(ctx, store.ListSecuritiesWithQuotesParams{
		Keyword:   strings.TrimSpace(req.Keyword),
		Market:    string(req.Market),
		LimitRows: maxListedSecurities,
	})
	if err != nil {
		return nil, fmt.Errorf("list securities: %w", err)
	}

	items := make([]SecurityResponse, 0, len(rows))
	for _, row := range rows {
		item, err := listSecurityRowToResponse(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return &ListSecuritiesResponse{Items: items}, nil
}

func GetSecurityDetail(ctx context.Context, req SecurityIDRequest) (SecurityResponse, error) {
	if req.ID <= 0 {
		return SecurityResponse{}, server.BadParam()
	}
	row, err := api.Queries(ctx).GetSecurityWithQuote(ctx, req.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return SecurityResponse{}, server.ErrMsg("股票不存在").WithStatusCode(http.StatusNotFound)
	}
	if err != nil {
		return SecurityResponse{}, fmt.Errorf("get security detail: %w", err)
	}
	return detailSecurityRowToResponse(row)
}

func RefreshSecurityQuote(ctx context.Context, req SecurityIDRequest) (RefreshSecurityQuoteResponse, error) {
	if req.ID <= 0 {
		return RefreshSecurityQuoteResponse{}, server.BadParam()
	}

	quoteService := NewQuoteService(api.Queries(ctx), marketdata.UnavailableProvider{})
	result, err := quoteService.RefreshQuote(ctx, req.ID)
	if errors.Is(err, ErrSecurityNotFound) {
		return RefreshSecurityQuoteResponse{}, server.ErrMsg("股票不存在").WithStatusCode(http.StatusNotFound)
	}
	if err != nil {
		return RefreshSecurityQuoteResponse{}, err
	}

	quote, err := quoteRecordToResponse(result.Quote)
	if err != nil {
		return RefreshSecurityQuoteResponse{}, err
	}
	if result.Success {
		return RefreshSecurityQuoteResponse{
			Success: true,
			Message: "行情已更新",
			Quote:   quote,
		}, nil
	}
	if quote == nil {
		return RefreshSecurityQuoteResponse{
			Success: false,
			Message: "行情获取失败，暂无可展示行情",
			Quote:   nil,
		}, nil
	}
	return RefreshSecurityQuoteResponse{
		Success: false,
		Message: "行情获取失败，当前显示上次成功更新的数据",
		Quote:   quote,
	}, nil
}

func listSecurityRowToResponse(row store.ListSecuritiesWithQuotesRow) (SecurityResponse, error) {
	quote, err := quoteFieldsToResponse(
		row.QuoteSecurityID,
		row.QuotePrice,
		row.QuoteChangeAmount,
		row.QuoteChangePercent,
		row.QuoteQuoteTime,
		row.QuoteUpdatedAt,
	)
	if err != nil {
		return SecurityResponse{}, err
	}
	return SecurityResponse{
		ID:     row.ID,
		Market: market.Market(row.Market),
		Symbol: row.Symbol,
		Name:   row.Name,
		Quote:  quote,
	}, nil
}

func detailSecurityRowToResponse(row store.GetSecurityWithQuoteRow) (SecurityResponse, error) {
	quote, err := quoteFieldsToResponse(
		row.QuoteSecurityID,
		row.QuotePrice,
		row.QuoteChangeAmount,
		row.QuoteChangePercent,
		row.QuoteQuoteTime,
		row.QuoteUpdatedAt,
	)
	if err != nil {
		return SecurityResponse{}, err
	}
	return SecurityResponse{
		ID:     row.ID,
		Market: market.Market(row.Market),
		Symbol: row.Symbol,
		Name:   row.Name,
		Quote:  quote,
	}, nil
}

func quoteFieldsToResponse(securityID pgtype.Int8, price, changeAmount, changePercent pgtype.Numeric, quoteTime, updatedAt pgtype.Timestamptz) (*QuoteResponse, error) {
	if !securityID.Valid {
		return nil, nil
	}
	priceText, err := numericToString(price)
	if err != nil {
		return nil, fmt.Errorf("quote price: %w", err)
	}
	changeAmountText, err := numericToString(changeAmount)
	if err != nil {
		return nil, fmt.Errorf("quote change amount: %w", err)
	}
	changePercentText, err := numericToString(changePercent)
	if err != nil {
		return nil, fmt.Errorf("quote change percent: %w", err)
	}
	if !quoteTime.Valid {
		return nil, errors.New("quote time is invalid")
	}
	if !updatedAt.Valid {
		return nil, errors.New("quote updated at is invalid")
	}

	return &QuoteResponse{
		Price:         json.Number(priceText),
		ChangeAmount:  json.Number(changeAmountText),
		ChangePercent: json.Number(changePercentText),
		QuoteTime:     quoteTime.Time,
		UpdatedAt:     updatedAt.Time,
	}, nil
}

func quoteRecordToResponse(record *QuoteRecord) (*QuoteResponse, error) {
	if record == nil {
		return nil, nil
	}
	return &QuoteResponse{
		Price:         json.Number(record.Price),
		ChangeAmount:  json.Number(record.ChangeAmount),
		ChangePercent: json.Number(record.ChangePercent),
		QuoteTime:     record.QuoteTime,
		UpdatedAt:     record.UpdatedAt,
	}, nil
}
