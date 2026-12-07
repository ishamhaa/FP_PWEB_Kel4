package services

import (
	"strings"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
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
	username := strings.TrimSpace(data.Username)
	_, err = s.repo.FindByEmailOrUsername(username)
	if err == nil {
		return nil, models.ErrDuplicateValue("username")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &entities.User{
		Username: username,
		Email:    email,
		Role:     data.Role,
		Password: string(hash),
	}
	err = s.repo.Create(u)
	if err != nil {
		return nil, err
	}
	return &dto.UserServiceResponse{
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
	}, nil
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
	return &dto.UserServiceResponse{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
	}, access, refresh, nil
}

func (s *UserService) Refresh(refreshToken string) (string, string, error) {
	claims, err := utils.ParseJWT(refreshToken, s.cfg.Jwt.RefreshSecret, "refresh")
	if err != nil {
		return "", "", err
	}
	_, err = s.repo.FindByID(claims.UserID)
	if err != nil {
		return "", "", models.ErrInvalidToken
	}
	return s.issueJWT(claims.UserID, claims.Role)
}

func (s *UserService) GetUser(id uuid.UUID) (*dto.UserServiceResponse, error) {
	u, err := s.repo.FindByID(id)
	return &dto.UserServiceResponse{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
		NoTelp:   u.NoTelp,
	}, err
}
