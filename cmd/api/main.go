package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/CryZRz/sprintboard/docs"
	"github.com/CryZRz/sprintboard/internal/auth"
	"github.com/CryZRz/sprintboard/internal/cache"
	"github.com/CryZRz/sprintboard/internal/handler"
	"github.com/CryZRz/sprintboard/internal/logger"
	"github.com/CryZRz/sprintboard/internal/middlewares"
	"github.com/CryZRz/sprintboard/internal/repository/postgres"
	"github.com/CryZRz/sprintboard/internal/server"
	"github.com/CryZRz/sprintboard/internal/usecase"
	"github.com/CryZRz/sprintboard/internal/validator"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title SprintBoard API
// @version 1.0
// @desciprtion API REST para gestion de proyectos
// @contect.name Sporte Hola
// @host localhost:8090
// @BasePath /api/v1
func main() {

	// 1. Configuracion del entorno
	// 2. Logger
	log := setupLoggwer()

	dbURL := os.Getenv("DATABASE_URL")
	redisAddr := os.Getenv("REDIS_URL")

	//Crear pool de conexiones
	pool, err := postgres.NewPool(context.Background(), postgres.Config{
		URL:             dbURL,
		MaxConns:        25,
		MinConns:        5,
		MaxConnLifeTime: 1 * time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
	})

	if err != nil {
		log.Error("no se pudo conectar a la base de datos",
			slog.Any("error", err),
		)
		os.Exit(1)
	}

	defer pool.Close()

	log.Info("conexon a db establecida")

	redisClient, err := cache.NewClient(context.Background(), cache.Config{
		Addr:    redisAddr,
		Timeout: 5 * time.Second,
	})

	if err != nil {
		log.Error("no se pudo conectar a redis",
			slog.Any("error", err),
		)
		os.Exit(1)
	}

	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Error("no se pudo cerrar la conexion a redis",
				slog.Any("error", err),
			)
			os.Exit(1)
		}
	}()

	log.Info("conexon a redis establecida")

	//Auth Infrastructure
	jwtSecret := os.Getenv("JWT_SECRET")
	refreshTokenDuration := 7 * 24 * time.Hour

	jwtManager, err := auth.NewJWTManager(auth.JWTConfig{
		SecretKey:            []byte(jwtSecret),
		AccessTokenDuration:  15 * time.Minute,
		RefreshTokenDuration: refreshTokenDuration,
	})

	if err != nil {
		log.Error("error configurando jwt", slog.Any("error", err))
		os.Exit(1)
	}

	tokenStore := auth.NewTokenStore(redisClient)

	//3. Dependencias compartidas
	//userRepo := memory.NewUserRepository()
	//taskRepo := memory.NewTaskRepository()

	userRepo := postgres.NewUserRepository(pool)
	taskRepo := postgres.NewTaskRepository(pool)
	workspaceRepo := postgres.NewWorkspaceRepository(pool)
	projectRepo := postgres.NewProjectRepository(pool)
	commentRepo := postgres.NewCommentRepository(pool)

	//use cases logica del negocio
	userUc := usecase.NewUserUseCase(userRepo)
	taskUC := usecase.NewTaskUseCase(taskRepo, taskRepo)
	authUC := usecase.NewAuthUseCase(userRepo, jwtManager, tokenStore, refreshTokenDuration)
	workspaceUC := usecase.NewWorkspaceUseCase(workspaceRepo)
	projectUC := usecase.NewProjectUseCase(projectRepo, workspaceRepo)
	commentUC := usecase.NewCommentUseCase(commentRepo, taskRepo)

	//validacion compartida
	validate := validator.New()

	//validate := validator.New()
	//notifier := notification.NewLoggNotifier(log)
	//_ = notifier

	// 5.-Hanlders
	healthHendler := handler.NewHealthHanlder()
	userHandler := handler.NewUserHandler(userUc, validate, log)
	taskHanlder := handler.NewTaskHandler(taskUC, validate, log)
	authHandler := handler.NewAuthHandler(authUC, validate, log)
	worksapceHandler := handler.NewWorkspaceHandler(workspaceUC, validate, log)
	projectHandler := handler.NewProjectHandler(projectUC, validate, log)
	commentHandler := handler.NewCommentHandler(commentUC, validate, log)

	//4. Servidor con functional options
	srv := server.New(":8090",
		server.WithLogger(log),
		server.WithIdleTimeout(15*time.Second),
	)

	/*exampleHandler := middlewares.Chain(
		middlewares.Recovery(logger),
		middlewares.Logger(logger),
	)*/

	//log.Println("Server start in :8090")
	//logger.Info("Server init in ", slog.String("addr", ":8090"))

	//Middleware authh
	authMW := middlewares.RequiredAuth(jwtManager, log)

	//6. Registro de rutas
	srv.RegisterRoutes("GET /docs/", httpSwagger.WrapHandler)
	srv.RegisterRoutes("GET /health", healthHendler)

	srv.RegisterRoutes("POST /api/v1/auth/register", http.HandlerFunc(authHandler.Register))
	srv.RegisterRoutes("POST /api/v1/auth/login", http.HandlerFunc(authHandler.Login))
	srv.RegisterRoutes("POST /api/v1/auth/refresh", http.HandlerFunc(authHandler.Refresh))
	srv.RegisterRoutes("POST /api/v1/auth/logout", http.HandlerFunc(authHandler.Logout))

	srv.RegisterRoutes("GET /ready", healthHendler)
	srv.RegisterRoutes("POST /api/v1/users", http.HandlerFunc(userHandler.Create))
	srv.RegisterRoutes("GET /api/v1/users/{id}", http.HandlerFunc(userHandler.Get))
	srv.RegisterRoutes("POST /api/v1/tasks", middlewares.Chain(http.HandlerFunc(taskHanlder.Create), authMW))

	srv.RegisterRoutes("GET /panic", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("cette est une errour")
	}))

	//rutas protegidas
	//GET /api/v1/task/{id}
	srv.RegisterRoutes("GET /api/v1/tasks/{id}", middlewares.Chain(http.HandlerFunc(taskHanlder.Get), authMW))
	//GET /api/v1/projects/{id}/task
	srv.RegisterRoutes("GET /api/v1/projects/{id}/tasks", middlewares.Chain(http.HandlerFunc(taskHanlder.ListByProject), authMW))
	//PUT /api/v1/tasks/{id}/assign
	srv.RegisterRoutes("PUT /api/v1/tasks/{id}/assign", middlewares.Chain(http.HandlerFunc(taskHanlder.Assign), authMW))
	//PUT /api/v1/tasks/{id}/status
	srv.RegisterRoutes("PUT /api/v1/tasks/{id}/status", middlewares.Chain(http.HandlerFunc(taskHanlder.UpdateStatus), authMW))

	srv.RegisterRoutes("POST /api/v1/workspaces", middlewares.Chain(http.HandlerFunc(worksapceHandler.Create), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces", middlewares.Chain(http.HandlerFunc(worksapceHandler.List), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}", middlewares.Chain(http.HandlerFunc(worksapceHandler.Get), authMW))
	srv.RegisterRoutes("POST /api/v1/workspaces/{id}/members", middlewares.Chain(http.HandlerFunc(worksapceHandler.AddMember), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}/members", middlewares.Chain(http.HandlerFunc(worksapceHandler.ListMembers), authMW))
	srv.RegisterRoutes("DELETE /api/v1/workspaces/{id}/members/{userID}", middlewares.Chain(http.HandlerFunc(worksapceHandler.RemoveMember), authMW))

	srv.RegisterRoutes("POST /api/v1/projects", middlewares.Chain(http.HandlerFunc(projectHandler.Create), authMW))
	srv.RegisterRoutes("GET /api/v1/projects/{id}", middlewares.Chain(http.HandlerFunc(projectHandler.Get), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}/projects", middlewares.Chain(http.HandlerFunc(projectHandler.ListByWorkspace), authMW))

	srv.RegisterRoutes("POST /api/v1/tasks/{id}/comments", middlewares.Chain(http.HandlerFunc(commentHandler.Create), authMW))
	srv.RegisterRoutes("GET /api/v1/tasks/{id}/comments", middlewares.Chain(http.HandlerFunc(commentHandler.ListByTask), authMW))
	srv.RegisterRoutes("DELETE /api/v1/comments/{id}", middlewares.Chain(http.HandlerFunc(commentHandler.Delete), authMW))

	//7 Middleware chain
	srv.UseChain(
		middlewares.Recovery(log),
		middlewares.Logger(log),
		middlewares.SecurityHeaders(middlewares.SecurityConfig{
			AllowOrigins: []string{
				"http://localhost:3000",
				"http://localhost:5173",
			},
		}),
	)

	//8. Arrancar shutdown limpio
	if err := srv.Start(); err != nil {
		log.Error("error fatal", "error", err)
		os.Exit(1)
	}

}

func setupLoggwer() *slog.Logger {
	env := os.Getenv("GO_ENV")

	if env == "production" {
		return logger.New(logger.ProductionConfig())
	}

	return logger.New(logger.DefaultConfig())
}

/*logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))*/
