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
	repo         *repositories.RoomRepo
	categoryRepo *repositories.CategoryRepo
}

func NewRoomService(repo *repositories.RoomRepo, categoryRepo *repositories.CategoryRepo) *RoomService {
	return &RoomService{repo: repo, categoryRepo: categoryRepo}
}

func (s *RoomService) NewRoom(data dto.RoomPayload) (*dto.RoomResponse, error) {
	if _, err := s.categoryRepo.FindByID(data.CategoryID); err != nil {
		return nil, err
	}

	if _, err := s.repo.FindByRoomNumber(data.RoomNumber); err == nil {
		return nil, models.ErrDuplicateValue("room_number")
	} else if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	room := maps.RoomDtoToEntity(&data)
	if err := s.repo.Create(room); err != nil {
		return nil, err
	}
	created, err := s.repo.FindByID(room.ID)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(created), nil
}

func (s *RoomService) GetRoom(params dto.RoomQueryParams) ([]dto.RoomResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	r, total, err := s.repo.FindAll(limit, page, params.Category)
	if err != nil {
		return nil, nil, err
	}

	rooms := make([]dto.RoomResponse, 0, len(r))
	for i := range r {
		rooms = append(rooms, *maps.RoomEntityToDto(&r[i]))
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
	if _, err := s.categoryRepo.FindByID(data.CategoryID); err != nil {
		return nil, err
	}

	if existing, err := s.repo.FindByRoomNumber(data.RoomNumber); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("room_number")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	room := maps.RoomDtoToEntity(&data)
	uRoom, err := s.repo.Replace(id, room)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(uRoom), nil
}

func (s *RoomService) DeleteRoom(id uuid.UUID) (*dto.RoomResponse, error) {
	room, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if room.RoomStatus == "occupied" {
		return nil, models.ErrInUseBy("active occupancy")
	}

	dRoom, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(dRoom), nil
}
