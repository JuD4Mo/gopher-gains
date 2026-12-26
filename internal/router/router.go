package router

import (
	"net/http"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/exercise"
	"github.com/JuD4Mo/gopher-gains/internal/middleware"
	"github.com/JuD4Mo/gopher-gains/internal/routine"
	"github.com/JuD4Mo/gopher-gains/internal/server"
	"github.com/JuD4Mo/gopher-gains/internal/syncing"
	"github.com/JuD4Mo/gopher-gains/internal/user"
	"github.com/JuD4Mo/gopher-gains/internal/workoutsession"

	"github.com/go-chi/chi/v5"
)

type Controllers struct {
	ExerciseController        *exercise.Controller
	RoutineController         *routine.Controller
	UserController            *user.Controller
	SessionController         *workoutsession.Controller
	ExerciseSetController     *workoutsession.SetsController
	SyncController            *syncing.Controller
	UserRoutineController     *routine.AssignmentsController
	RoutineExerciseController *routine.ExercisesController
}

func NewRouter(s *server.Server, controllers Controllers, authMw *auth.Middleware) *chi.Mux {
	r := chi.NewRouter()

	globalMw := middleware.NewGlobalMiddlewares(s)

	r.Use(globalMw.Recover)
	r.Use(globalMw.RequestLogger)
	r.Use(globalMw.CORS)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(authMw.Authenticate)

		r.Mount("/exercise", exerciseRoutes(controllers.ExerciseController))
		r.Mount("/routine", routineRoutes(controllers.RoutineController))
		r.Mount("/users", userRoutes(controllers.UserController))
		r.Mount("/sessions", sessionRoutes(controllers.SessionController))
		r.Mount("/sets", exerciseSetRoutes(controllers.ExerciseSetController))
		r.Mount("/user-routines", userRoutineRoutes(controllers.UserRoutineController))
		r.Mount("/routine-exercises", routineExerciseRoutes(controllers.RoutineExerciseController))
		r.Mount("/sync", syncRoutes(controllers.SyncController))
	})

	return r
}

func exerciseRoutes(ctrl *exercise.Controller) chi.Router {
	r := chi.NewRouter()
	r.Use(exercise.Lang)
	// Admins write the catalog; members make exercises of their own (see the service).
	r.Post("/create", ctrl.Create)
	r.Get("/getAll", ctrl.GetAll)
	r.Get("/getById/{id}", ctrl.GetById)
	r.Get("/onerm/{exerciseId}", ctrl.GetExercise1RM)
	r.Patch("/update/{id}", ctrl.Update)
	r.Put("/unilateral/{id}", ctrl.SetUnilateral)
	r.Delete("/unilateral/{id}", ctrl.ResetUnilateral)
	r.Put("/timed/{id}", ctrl.SetTimed)
	r.Put("/muscle/{id}", ctrl.SetMuscle)
	return r
}

func routineRoutes(ctrl *routine.Controller) chi.Router {
	r := chi.NewRouter()
	r.Post("/create", ctrl.Create)
	r.Get("/getAll", ctrl.GetAll)
	r.Get("/getById/{id}", ctrl.GetById)
	r.Patch("/update/{id}", ctrl.Update)
	r.Delete("/delete/{id}", ctrl.Delete)
	return r
}

func userRoutes(ctrl *user.Controller) chi.Router {
	r := chi.NewRouter()
	r.Get("/me", ctrl.GetMe)
	r.Patch("/me", ctrl.UpdateMe)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAdmin)
		r.Post("/create", ctrl.Create)
		r.Get("/getAll", ctrl.GetAll)
		r.Get("/getById/{id}", ctrl.GetById)
		r.Patch("/update/{id}", ctrl.Update)
	})
	return r
}

func sessionRoutes(ctrl *workoutsession.Controller) chi.Router {
	r := chi.NewRouter()
	r.Post("/create", ctrl.Create)
	r.Get("/getAll", ctrl.GetAll)
	r.Get("/getById/{id}", ctrl.GetById)
	r.Patch("/update/{id}", ctrl.Update)
	r.Delete("/delete/{id}", ctrl.Delete)
	return r
}

func exerciseSetRoutes(ctrl *workoutsession.SetsController) chi.Router {
	r := chi.NewRouter()
	r.Post("/create", ctrl.Create)
	r.Get("/getAll", ctrl.GetAll)
	r.Get("/getById/{id}", ctrl.GetById)
	r.Get("/progress", ctrl.GetProgressSet)
	r.Patch("/update/{id}", ctrl.Update)
	r.Delete("/delete/{id}", ctrl.Delete)
	return r
}

func userRoutineRoutes(ctrl *routine.AssignmentsController) chi.Router {
	r := chi.NewRouter()
	r.Post("/assign", ctrl.Assign)
	r.Get("/byUser/{userId}", ctrl.GetByUser)
	r.With(auth.RequireAdmin).Get("/byRoutine/{routineId}", ctrl.GetByRoutine)
	return r
}

func routineExerciseRoutes(ctrl *routine.ExercisesController) chi.Router {
	r := chi.NewRouter()
	r.Post("/add", ctrl.AddExercise)
	r.Get("/byRoutine/{routineId}", ctrl.GetByRoutine)
	r.Patch("/updateStep/{routineId}/{exerciseId}", ctrl.UpdateStep)
	r.Delete("/remove/{routineId}/{exerciseId}", ctrl.RemoveExercise)
	return r
}

func syncRoutes(ctrl *syncing.Controller) chi.Router {
	r := chi.NewRouter()
	r.Post("/push", ctrl.Push)
	r.Get("/pull", ctrl.Pull)
	return r
}
