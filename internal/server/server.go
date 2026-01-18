package server

import (
	"context"
	"net/http"
	"simplewallet/configs"
	"simplewallet/internal/db/pgx"
	"simplewallet/internal/wallet"
)

type Server struct {
	Server http.Server
	Config *configs.Config
	Router *http.ServeMux
}

func (s *Server) Run() {
	db, err := pgx.New(s.Config.ConnDB)
	if err != nil {
		panic(err)
	}
	if err := db.Pool.Ping(context.Background()); err != nil {
		panic(err)
	}

	wallet.NewWalletHandler(s.Router, db)

	s.Server.ListenAndServe()
}

func New(config *configs.Config) *Server {
	router := http.NewServeMux()
	return &Server{
		Server: http.Server{
			Addr:    config.Port,
			Handler: router,
		},
		Config: config,
		Router: router,
	}
}
