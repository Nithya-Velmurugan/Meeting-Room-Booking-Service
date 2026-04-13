package repository

import (
	"errors"
	"strings"

	"quint/room-booking/models"

	"gorm.io/gorm"
)

type RoomRepository interface {
	CreateRoom(room *models.Room) error
	ListRooms(minCapacity int, amenity string) ([]models.Room, error)
	GetRoomByID(id uint) (*models.Room, error)
}

type roomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) RoomRepository {
	return &roomRepository{db: db}
}

func (r *roomRepository) CreateRoom(room *models.Room) error {
	// Attempt to create. Any unique constraint violation (like case-insensitive name) will return an error
	return r.db.Create(room).Error
}

func (r *roomRepository) ListRooms(minCapacity int, amenity string) ([]models.Room, error) {
	var rooms []models.Room
	query := r.db.Model(&models.Room{})

	if minCapacity > 0 {
		query = query.Where("capacity >= ?", minCapacity)
	}

	if amenity != "" {
		// Postgres specific: check if amenity is in the text array using ANY()
		// GORM handles it via standard strings or we can use raw query
		query = query.Where("? = ANY(amenities)", amenity)
	}

	err := query.Find(&rooms).Error
	return rooms, err
}

func (r *roomRepository) GetRoomByID(id uint) (*models.Room, error) {
	var room models.Room
	err := r.db.First(&room, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // not found
		}
		return nil, err
	}
	return &room, nil
}
