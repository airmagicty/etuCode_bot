package main

import (
	"context"
	"crypto/tls"
	"github.com/abelith/etu-bot/internal/adapters/dadata"
	max2 "github.com/abelith/etu-bot/internal/adapters/max"
	"github.com/abelith/etu-bot/internal/adapters/postgres"
	"github.com/abelith/etu-bot/internal/adapters/tags"
	"github.com/abelith/etu-bot/internal/handlers"
	"github.com/abelith/etu-bot/internal/infrastructure/events"
	"github.com/abelith/etu-bot/internal/usecases"
	"github.com/abelith/etu-bot/pkg/maxlib/core"
	"github.com/abelith/etu-bot/pkg/maxlib/middleware"
	"github.com/abelith/etu-bot/pkg/maxlib/state"
	"github.com/abelith/etu-bot/pkg/pgpool"
	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	log.Logger = log.Logger.Level(zerolog.DebugLevel).
		With().Stack().Logger()
	ctx = log.Logger.WithContext(ctx)

	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // for dev purposes only
			},
		},
		Timeout: 10 * time.Second,
	}
	opts := []maxbot.Opt{
		maxbot.WithHTTPClient(httpClient),
	}
	botToken := os.Getenv("TOKEN")
	api, err := maxbot.NewApi(botToken, opts...)
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	dadataCfg, err := dadata.NewConfig()
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	geo := dadata.NewGeocoder(dadataCfg)

	pool, err := pgpool.NewPool(ctx)
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	pgCfg, err := postgres.NewConfig()
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	repo := postgres.NewRepo(pgCfg, pool)
	repo.InitLogger(log.With().Str("name", "event_logger").Logger().WithContext(ctx))
	events.SetLogger(repo)

	cfgTags, err := tags.NewConfig()
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	t, err := tags.NewParser(cfgTags)
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	n := &max2.Notifier{Client: httpClient, BotToken: botToken, Api: api}

	uc := usecases.NewUseCases(repo, repo, repo, repo, repo, geo, t, repo, repo, n)
	uc.Init(log.With().Str("name", "usecase_background").Logger().WithContext(ctx))
	rt := handlers.NewHandlers(uc, uc, uc, uc, uc, uc)
	rt.Use(middleware.MwErrorResponder)
	rt.Use(middleware.MwLoggerInjector)
	rt.Use(middleware.MwDebugState)
	rt.Use(middleware.MwErrorLogger)

	dp := &core.Dispatcher{
		PollInterval: 500 * time.Millisecond,
		Api:          api,
		Handler:      rt,
		FSMStorage:   state.NewMemoryFSMStorage(),
	}
	dp.StartPolling(log.With().Str("name", "dispatcher").Logger().WithContext(ctx))
	uc.Wait()
}
