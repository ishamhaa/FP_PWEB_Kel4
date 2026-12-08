package services

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type RoomService struct {
	repo *repositories.RoomRepo
}

func NewRoomService(repo *repositories.RoomRepo) *RoomService {
	return &RoomService{repo: repo}
}

func (s *RoomService) NewRoom(data dto.RoomPayload) (*dto.RoomResponse, error) {
	roomNumber := data.RoomNumber
	_, err := s.repo.FindByRoomNumber(roomNumber)
	if err == nil {
		return nil, models.ErrDuplicateValue("room_number")
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}
	room := maps.RoomDtoToEntity(&data)
	err = s.repo.Create(room)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(room), nil
}

func (s *RoomService) GetRoom(params dto.RoomQueryParams) ([]dto.RoomResponse, *dto.MetaRepo, error) {
	var total int64
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	r, total, err := s.repo.FindAll(limit, page, params.Category)
	if err != nil {
		return nil, nil, err
	}

	rooms := make([]dto.RoomResponse, 0, len(r))
	for _, room := range r {
		rooms = append(rooms, *maps.RoomEntityToDto(&room))
	}

	meta := maps.MetaRepo(limit, page, total, params)
	return rooms, meta, nil
}

func (s *RoomService) GetRoomByID(id uuid.UUID) (*dto.RoomResponse, error) {
	room, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(room), nil
}

func (s *RoomService) UpdateRoom(id uuid.UUID, data dto.RoomPayload) (*dto.RoomResponse, error) {
	room := maps.RoomDtoToEntity(&data)
	uRoom, err := s.repo.Replace(id, room)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(uRoom), nil
}

func (s *RoomService) DeleteRoom(id uuid.UUID) (*dto.RoomResponse, error) {
	dRoom, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(dRoom), nil
}
