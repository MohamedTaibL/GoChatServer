package http

import (
	"myproject/internal/http/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	router *gin.Engine
	db     *pgxpool.Pool
}

func NewServer(db *pgxpool.Pool) *Server {
	s := &Server{
		router: gin.Default(),
		db:     db,
	}

	// Configure CORS to allow requests from any origin
	s.router.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
	}))

	s.registerRoutes()
	return s

}

func (s *Server) registerRoutes() {
	s.router.GET("/health", s.health)
	s.router.POST("/signup", handlers.Signup(s.db))
	s.router.POST("/login", handlers.Login(s.db))
	s.router.POST("/validate" , handlers.Validate)
	s.router.GET("/users/search" , handlers.SearchUsers(s.db))
	
}

func (s *Server) health(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}
