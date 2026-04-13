package main

import (
	"log"
	"net/http"
	"os"

	"quint/room-booking/handlers"
	"quint/room-booking/models"
	"quint/room-booking/repository"
	"quint/room-booking/services"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func initializeDB() *gorm.DB {
	dsn := "host=localhost user=quint_user password=quint_password dbname=room_booking port=5432 sslmode=disable TimeZone=UTC"
	if envDSN := os.Getenv("DATABASE_URL"); envDSN != "" {
		dsn = envDSN
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Create dependencies
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS citext;").Error; err != nil {
		log.Printf("Warning: Could not create citext extension: %v", err)
	}

	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto;").Error; err != nil {
		log.Printf("Warning: Could not create pgcrypto extension for UUIDs: %v", err)
	}

	// Run migrations
	log.Println("Running AutoMigration...")
	err = db.AutoMigrate(
		&models.Room{},
		&models.Booking{},
		&models.IdempotencyRecord{},
	)
	if err != nil {
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	return db
}

func main() {
	db := initializeDB()

	// Initialize Repositories
	roomRepo := repository.NewRoomRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

	// Initialize Services
	roomService := services.NewRoomService(roomRepo)
	bookingService := services.NewBookingService(bookingRepo)
	reportService := services.NewReportService(roomRepo, bookingRepo)

	// Initialize Handlers
	roomHandler := handlers.NewRoomHandler(roomService)
	bookingHandler := handlers.NewBookingHandler(bookingService)
	reportHandler := handlers.NewReportHandler(reportService)

	router := gin.Default()

	// Generic error recovery / generic panics will return 500 automatically by gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "up"})
	})

	// Rooms
	router.POST("/rooms", roomHandler.CreateRoom)
	router.GET("/rooms", roomHandler.ListRooms)

	// Bookings
	router.POST("/bookings", bookingHandler.CreateBooking)
	router.GET("/bookings", bookingHandler.ListBookings)
	router.POST("/bookings/:id/cancel", bookingHandler.CancelBooking)

	// Reports
	router.GET("/reports/room-utilization", reportHandler.GetRoomUtilization)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Server starting on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
