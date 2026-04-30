package api

import (
	"alpha-signal/config"
	"alpha-signal/internal/store"
	"context"

	"github.com/sunls24/gox/openai"
	"github.com/sunls24/gox/server"
)

type configKey struct{}
type queriesKey struct{}
type oaiKey struct{}

func RegisterContext(srv *server.Server, cfg *config.Config, queries *store.Queries, oai *openai.OpenAI) {
	srv.ContextValue(configKey{}, cfg)
	srv.ContextValue(queriesKey{}, queries)
	srv.ContextValue(oaiKey{}, oai)
}

func Config(ctx context.Context) *config.Config {
	cfg, _ := ctx.Value(configKey{}).(*config.Config)
	return cfg
}

func Queries(ctx context.Context) *store.Queries {
	queries, _ := ctx.Value(queriesKey{}).(*store.Queries)
	return queries
}

func OAI(ctx context.Context) *openai.OpenAI {
	oai, _ := ctx.Value(oaiKey{}).(*openai.OpenAI)
	return oai
}
