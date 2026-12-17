package services

import (
	"errors"
	"strings"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	AccessTTL  = 15 * time.Minute
	RefreshTTL = 7 * 24 * time.Hour
)

type UserService struct {
	cfg  *configs.Config
	repo *repositories.UserRepo
}

func NewUserService(repo *repositories.UserRepo, cfg *configs.Config) *UserService {
	return &UserService{
		cfg:  cfg,
		repo: repo,
	}
}

func (s *UserService) issueJWT(id uuid.UUID, role string) (string, string, error) {
	access, err := utils.SignJWT(id, role, "access", AccessTTL, s.cfg.Jwt.AccessSecret)
	if err != nil {
		return "", "", err
	}
	refresh, err := utils.SignJWT(id, role, "refresh", RefreshTTL, s.cfg.Jwt.RefreshSecret)
	if err != nil {
		return "", "", err
	}

	return access, refresh, nil
}

func (s *UserService) RegisterUser(data dto.RegisterUserPayload) (*dto.UserServiceResponse, error) {
	email := strings.TrimSpace(data.Email)

	_, err := s.repo.FindByEmailOrUsername(email)
	if err == nil {
		return nil, models.ErrDuplicateValue("email")
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	username := strings.TrimSpace(data.Username)

	_, err = s.repo.FindByEmailOrUsername(username)
	if err == nil {
		return nil, models.ErrDuplicateValue("username")
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &entities.User{
		Username: username,
		Email:    email,
		NoTelp:   strings.TrimSpace(data.NoTelp),
		Role:     data.Role,
		Password: string(hash),
	}
	if err := s.repo.Create(u); err != nil {
		return nil, err
	}

	return maps.UserEntityToDto(u), nil
}

func (s *UserService) Login(data dto.LoginPayload) (*dto.UserServiceResponse, string, string, error) {
	identity := strings.TrimSpace(data.Identity)

	u, findErr := s.repo.FindByEmailOrUsername(identity)

	hash := models.DummyHash
	if findErr == nil {
		hash = []byte(u.Password)
	}

	cmpErr := bcrypt.CompareHashAndPassword(hash, []byte(data.Password))
	if findErr != nil || cmpErr != nil {
		return nil, "", "", models.ErrInvalidCredential
	}

	access, refresh, err := s.issueJWT(u.ID, u.Role)
	if err != nil {
		return nil, "", "", err
	}

	return maps.UserEntityToDto(u), access, refresh, nil
}

func (s *UserService) Refresh(refreshToken string) (string, string, error) {
	claims, err := utils.ParseJWT(refreshToken, s.cfg.Jwt.RefreshSecret, "refresh")
	if err != nil {
		return "", "", err
	}
	user, err := s.repo.FindByID(claims.UserID)
	if err != nil {
		return "", "", models.ErrInvalidToken
	}
	return s.issueJWT(user.ID, user.Role)
}

func (s *UserService) GetUser(id uuid.UUID) (*dto.UserServiceResponse, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(u), nil
}

func (s *UserService) GetAllUsers(params dto.QueryParamBase) ([]dto.UserServiceResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	users, total, err := s.repo.FindAll(limit, page)
	if err != nil {
		return nil, nil, err
	}

	resp := make([]dto.UserServiceResponse, 0, len(users))
	for i := range users {
		resp = append(resp, *maps.UserEntityToDto(&users[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return resp, meta, nil
}
func (s *UserService) UpdateUser(id uuid.UUID, actor *dto.UserServiceResponse, data dto.UpdateUserPayload) (*dto.UserServiceResponse, error) {
	current, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if actor.ID != id {
		if actor.Role != "admin" {
			return nil, models.ErrForbidden
		}
		// Admin tidak berhak mengedit akun user biasa (maupun akun admin lain)
		if current.Role == "user" || current.Role == "admin" {
			return nil, models.ErrCannotEditUser
		}
	}

	email := strings.TrimSpace(data.Email)
	if existing, err := s.repo.FindByEmailOrUsername(email); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("email")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	username := strings.TrimSpace(data.Username)
	if existing, err := s.repo.FindByEmailOrUsername(username); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("username")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	updateEntity := &entities.User{
		Username: username,
		Email:    email,
		NoTelp:   strings.TrimSpace(data.NoTelp),
		Role:     current.Role,
	}

	// Hanya admin yang sedang mengedit staf non-user/non-admin lain yang boleh mengubah role
	if actor.Role == "admin" && actor.ID != id && data.Role != nil && *data.Role != "" {
		updateEntity.Role = *data.Role
	}

	if data.Password != nil && strings.TrimSpace(*data.Password) != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*data.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		updateEntity.Password = string(hash)
	}

	updated, err := s.repo.Replace(id, updateEntity)
	if err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(updated), nil
}

func (s *UserService) DeleteUser(id uuid.UUID, actor *dto.UserServiceResponse) (*dto.UserServiceResponse, error) {
	if actor.Role != "admin" && actor.ID != id {
		return nil, models.ErrForbidden
	}

	target, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Sesuai ROUTING.md: hapus akun asalkan bukan role admin
	if target.Role == "admin" {
		return nil, models.ErrInUseBy("admin role cannot be deleted")
	}

	deleted, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(deleted), nil
}
