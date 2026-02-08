package grpc

import (
	"context"
	"rucinema/pkg/pb/auth"
	"rucinema/services/auth/domain"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHandler struct {
	auth.UnimplementedAuthServiceServer
	authUC domain.AuthUseCase
}

func NewAuthHandler(authUC domain.AuthUseCase) *AuthHandler {
	return &AuthHandler{
		authUC: authUC,
	}
}

func (h *AuthHandler) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.RegisterResponse, error) {
	domainReq := &domain.RegisterRequest{
		Email:       req.Email,
		Password:    req.Password,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DateOfBirth: req.DateOfBirth.AsTime(),
		CountryID:   req.CountryId,
		Username:    req.Username,
	}

	result, err := h.authUC.Register(ctx, domainReq)
	if err != nil {
		return nil, err
	}

	return h.mapRegisterResponse(result), nil
}

func (h *AuthHandler) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	result, err := h.authUC.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	return h.mapLoginResponse(result), nil
}

func (h *AuthHandler) LoginByUsername(ctx context.Context, req *auth.LoginByUsernameRequest) (*auth.LoginResponse, error) {
	result, err := h.authUC.LoginByUsername(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}

	return h.mapLoginResponse(result), nil
}

func (h *AuthHandler) ValidateToken(ctx context.Context, req *auth.ValidateTokenRequest) (*auth.ValidateTokenResponse, error) {
	user, err := h.authUC.ValidateToken(ctx, req.Token)
	if err != nil {
		return &auth.ValidateTokenResponse{
			Valid: false,
		}, nil
	}

	return &auth.ValidateTokenResponse{
		Valid: true,
		User:  h.mapUser(user),
	}, nil
}

func (h *AuthHandler) RefreshToken(ctx context.Context, req *auth.RefreshTokenRequest) (*auth.RefreshTokenResponse, error) {
	result, err := h.authUC.RefreshToken(ctx, req.Token)
	if err != nil {
		return nil, err
	}

	return &auth.RefreshTokenResponse{
		Token:     result.Token,
		ExpiresAt: timestamppb.New(result.ExpiresAt),
	}, nil
}

func (h *AuthHandler) Logout(ctx context.Context, req *auth.LogoutRequest) (*auth.LogoutResponse, error) {
	// Logout requires userID, but usually we extract it from token in context (metadata)
	// Or passed in request.
	// Let's assume req has UserId or Token.
	// If proto LogoutRequest has UserId:
	err := h.authUC.Logout(ctx, req.UserId)
	if err != nil {
		return &auth.LogoutResponse{Success: false}, err
	}
	return &auth.LogoutResponse{Success: true}, nil
}

func (h *AuthHandler) GetProfile(ctx context.Context, req *auth.GetProfileRequest) (*auth.GetProfileResponse, error) {
	user, err := h.authUC.GetProfile(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	return &auth.GetProfileResponse{
		User: h.mapUser(user),
	}, nil
}

// Helpers

func (h *AuthHandler) mapUser(user *domain.User) *auth.User {
	return &auth.User{
		Id:           user.ID,
		Email:        user.Email,
		Username:     user.Username,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		DateOfBirth:  timestamppb.New(user.DateOfBirth),
		CountryId:    user.CountryID,
		UserPhoto:    user.UserPhoto,
		Role:         auth.UserRole(auth.UserRole_value[string(user.Role)]),
		RegisteredAt: timestamppb.New(user.RegisteredAt),
	}
}

func (h *AuthHandler) mapRegisterResponse(res *domain.AuthResult) *auth.RegisterResponse {
	return &auth.RegisterResponse{
		User:      h.mapUser(res.User),
		Token:     res.Token,
		ExpiresAt: timestamppb.New(res.ExpiresAt),
	}
}

func (h *AuthHandler) mapLoginResponse(res *domain.AuthResult) *auth.LoginResponse {
	return &auth.LoginResponse{
		User:      h.mapUser(res.User),
		Token:     res.Token,
		ExpiresAt: timestamppb.New(res.ExpiresAt),
	}
}
