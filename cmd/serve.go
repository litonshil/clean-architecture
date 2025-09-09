package cmd

import (
	"context"
	"github.com/spf13/cobra"
	"identity/client/conn"
	"identity/internal/http/controllers"
	httpRoutes "identity/internal/http/routes"
	httpServer "identity/internal/http/server"
	"identity/internal/repositories/db"
	txservice "identity/internal/services/transaction"
	userservice "identity/internal/services/user"
)

var serveCmd = &cobra.Command{
	Use: "serve",
	Run: serve,
}

func serve(cmd *cobra.Command, args []string) {
	// base context
	baseContext := context.Background()

	dbClient := conn.Db()

	dbRepo := db.NewRepository(dbClient)

	txsvc := txservice.NewDBTransaction(dbRepo)
	usersvc := userservice.NewService(dbRepo)

	_ = txsvc

	// HttpServer
	var HttpServer = httpServer.New()

	userController := controllers.NewUserController(
		baseContext,
		usersvc,
	)

	var Routes = httpRoutes.New(
		HttpServer.Echo,
		userController,
	)

	// Spooling
	Routes.Init()
	HttpServer.Start()
}
