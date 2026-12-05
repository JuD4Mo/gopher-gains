package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/config"
	"github.com/JuD4Mo/gopher-gains/internal/database"
	"github.com/JuD4Mo/gopher-gains/internal/exercise"
	"github.com/JuD4Mo/gopher-gains/internal/keycloak"
	"github.com/JuD4Mo/gopher-gains/internal/router"
	"github.com/JuD4Mo/gopher-gains/internal/routine"
	"github.com/JuD4Mo/gopher-gains/internal/server"
	"github.com/JuD4Mo/gopher-gains/internal/user"
	"github.com/JuD4Mo/gopher-gains/internal/syncing"
	"github.com/JuD4Mo/gopher-gains/internal/workoutsession"
	"github.com/JuD4Mo/gopher-gains/pkg/logger"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	appLogger := logger.NewLogger()

	ctx := context.Background()
	if err := database.Migrate(ctx, &appLogger, cfg); err != nil {
		appLogger.Fatal().Err(err).Msg("failed to run database migrations")
	}

	srv, err := server.New(cfg, &appLogger)
	if err != nil {
		appLogger.Fatal().Err(err).Msg("failed to initialize server")
	}

	exerciseRepo := exercise.NewRepository(srv.DB.Pool)
	exerciseService := exercise.NewService(exerciseRepo)
	exerciseController := exercise.NewController(exerciseService, srv)

	routineRepo := routine.NewRepository(srv.DB.Pool)
	routineService := routine.NewService(routineRepo)
	routineController := routine.NewController(routineService, srv)

	userRepo := user.NewRepository(srv.DB.Pool)
	userService := user.NewService(userRepo, keycloak.NewClient(cfg.Auth))
	userController := user.NewController(userService, srv)

	sessionRepo := workoutsession.NewRepository(srv.DB.Pool)
	sessionService := workoutsession.NewService(sessionRepo, routineService)
	sessionController := workoutsession.NewController(sessionService, srv)

	setRepo := workoutsession.NewSetsRepository(srv.DB.Pool)
	setService := workoutsession.NewSetsService(setRepo, exerciseService, sessionService)
	setController := workoutsession.NewSetsController(setService, srv)

	userRoutineRepo := routine.NewAssignmentsRepository(srv.DB.Pool)
	userRoutineService := routine.NewAssignmentsService(userRoutineRepo, routineService)
	userRoutineController := routine.NewAssignmentsController(userRoutineService)

	routineExerciseRepo := routine.NewExercisesRepository(srv.DB.Pool)
	routineExerciseService := routine.NewExercisesService(routineExerciseRepo, routineService)
	routineExerciseController := routine.NewExercisesController(routineExerciseService)

	controllers := router.Controllers{
		ExerciseController:        exerciseController,
		RoutineController:         routineController,
		UserController:            userController,
		SessionController:         sessionController,
		ExerciseSetController:     setController,
		UserRoutineController:     userRoutineController,
		RoutineExerciseController: routineExerciseController,
		SyncController:            syncing.NewController(syncing.NewRepository(srv.DB.Pool)),
	}

	r := router.NewRouter(srv, controllers, auth.NewMiddleware(cfg.Auth, userService))

	srv.SetupHTTPServer(r)

	go func() {
		if err := srv.Start(); err != nil {
			appLogger.Fatal().Err(err).Msg("server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info().Msg("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Fatal().Err(err).Msg("failed to shutdown server gracefully")
	}

	appLogger.Info().Msg("server stopped")
}
