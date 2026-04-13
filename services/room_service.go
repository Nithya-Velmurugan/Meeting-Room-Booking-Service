package services

import (
	"errors"
	"quint/room-booking/models"
	"quint/room-booking/repository"
)

type RoomService interface {
	CreateRoom(name string, capacity int, floor int, amenities []string) (*models.Room, error)
	ListRooms(minCapacity int, amenity string) ([]models.Room, error)
}

type roomService struct {
	repo repository.RoomRepository
}

func NewRoomService(repo repository.RoomRepository) RoomService {
	return &roomService{repo: repo}
}

func (s *roomService) CreateRoom(name string, capacity int, floor int, amenities []string) (*models.Room, error) {
	if capacity < 1 {
		return nil, errors.New("capacity must be positive")
	}

	room := &models.Room{
		Name:      name,
		Capacity:  capacity,
		Floor:     floor,
		Amenities: amenities,
	}

	if err := s.repo.CreateRoom(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *roomService) ListRooms(minCapacity int, amenity string) ([]models.Room, error) {
	return s.repo.ListRooms(minCapacity, amenity)
}
