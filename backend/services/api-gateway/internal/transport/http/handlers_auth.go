package httptransport

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	userv1 "github.com/nexus-commerce/backend/api/gen/go/user/v1"
	"github.com/nexus-commerce/backend/pkg/httpx"
)

type authResponse struct {
	User         userJSON `json:"user"`
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	ExpiresIn    int64    `json:"expiresIn"`
}

type userJSON struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	Phone     string `json:"phone,omitempty"`
	CreatedAt string `json:"createdAt"`
}

type profileJSON struct {
	UserID    string `json:"userId"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type addressJSON struct {
	ID         string `json:"id"`
	UserID     string `json:"userId"`
	Label      string `json:"label"`
	FullName   string `json:"fullName"`
	Phone      string `json:"phone"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postalCode"`
	Country    string `json:"country"`
	IsDefault  bool   `json:"isDefault"`
}

func authResponseJSON(a *authv1.AuthResponse) authResponse {
	u := a.GetUser()
	return authResponse{
		User:         userJSON{ID: u.GetId(), Email: u.GetEmail(), Name: u.GetName(), Role: u.GetRole(), CreatedAt: u.GetCreatedAt()},
		AccessToken:  a.GetAccessToken(),
		RefreshToken: a.GetRefreshToken(),
		ExpiresIn:    a.GetExpiresIn(),
	}
}

func profileJSONFromProto(p *userv1.Profile) profileJSON {
	return profileJSON{
		UserID: p.GetUserId(), Email: p.GetEmail(), Name: p.GetName(), Phone: p.GetPhone(),
		CreatedAt: p.GetCreatedAt(), UpdatedAt: p.GetUpdatedAt(),
	}
}

func addressJSONFromProto(a *userv1.Address) addressJSON {
	return addressJSON{
		ID: a.GetId(), UserID: a.GetUserId(), Label: a.GetLabel(), FullName: a.GetFullName(), Phone: a.GetPhone(),
		Line1: a.GetLine1(), Line2: a.GetLine2(), City: a.GetCity(), State: a.GetState(),
		PostalCode: a.GetPostalCode(), Country: a.GetCountry(), IsDefault: a.GetIsDefault(),
	}
}

func (g *Gateway) register(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
		Name     string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "valid email, name and a password of at least 8 characters are required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.auth.Register(ctx, &authv1.RegisterRequest{Email: req.Email, Password: req.Password, Name: req.Name})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusCreated, authResponseJSON(res))
}

func (g *Gateway) login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "email and password are required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.auth.Login(ctx, &authv1.LoginRequest{Email: req.Email, Password: req.Password})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, authResponseJSON(res))
}

func (g *Gateway) refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "refreshToken is required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.auth.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: req.RefreshToken})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, authResponseJSON(res))
}

func (g *Gateway) logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken"`
	}
	_ = c.ShouldBindJSON(&req)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	_, _ = g.auth.Logout(ctx, &authv1.LogoutRequest{RefreshToken: req.RefreshToken})
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (g *Gateway) me(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	u, err := g.auth.GetUser(ctx, &authv1.GetUserRequest{UserId: userID(c)})
	if err != nil {
		grpcError(c, err)
		return
	}
	out := userJSON{ID: u.GetId(), Email: u.GetEmail(), Name: u.GetName(), Role: u.GetRole(), CreatedAt: u.GetCreatedAt()}
	if p, err := g.users.GetProfile(ctx, &userv1.GetProfileRequest{UserId: u.GetId(), Email: u.GetEmail(), Name: u.GetName()}); err == nil {
		out.Name = p.GetName()
		out.Phone = p.GetPhone()
	}
	c.JSON(http.StatusOK, out)
}

func (g *Gateway) getProfile(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	p, err := g.users.GetProfile(ctx, &userv1.GetProfileRequest{UserId: userID(c), Email: userEmail(c)})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, profileJSONFromProto(p))
}

func (g *Gateway) updateProfile(c *gin.Context) {
	var req struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "invalid payload")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := g.users.GetProfile(ctx, &userv1.GetProfileRequest{UserId: userID(c), Email: userEmail(c)}); err != nil {
		grpcError(c, err)
		return
	}
	p, err := g.users.UpdateProfile(ctx, &userv1.UpdateProfileRequest{UserId: userID(c), Name: strings.TrimSpace(req.Name), Phone: strings.TrimSpace(req.Phone)})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, profileJSONFromProto(p))
}

func (g *Gateway) listAddresses(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.users.ListAddresses(ctx, &userv1.ListAddressesRequest{UserId: userID(c)})
	if err != nil {
		grpcError(c, err)
		return
	}
	items := make([]addressJSON, 0, len(res.GetAddresses()))
	for _, a := range res.GetAddresses() {
		items = append(items, addressJSONFromProto(a))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type addressPayload struct {
	Label      string `json:"label"`
	FullName   string `json:"fullName" binding:"required"`
	Phone      string `json:"phone"`
	Line1      string `json:"line1" binding:"required"`
	Line2      string `json:"line2"`
	City       string `json:"city" binding:"required"`
	State      string `json:"state"`
	PostalCode string `json:"postalCode" binding:"required"`
	Country    string `json:"country" binding:"required"`
	IsDefault  bool   `json:"isDefault"`
}

func (g *Gateway) createAddress(c *gin.Context) {
	var req addressPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "fullName, line1, city, postalCode and country are required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	a, err := g.users.CreateAddress(ctx, &userv1.CreateAddressRequest{
		UserId: userID(c), Label: req.Label, FullName: req.FullName, Phone: req.Phone, Line1: req.Line1,
		Line2: req.Line2, City: req.City, State: req.State, PostalCode: req.PostalCode, Country: req.Country, IsDefault: req.IsDefault,
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusCreated, addressJSONFromProto(a))
}

func (g *Gateway) updateAddress(c *gin.Context) {
	var req addressPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "fullName, line1, city, postalCode and country are required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	a, err := g.users.UpdateAddress(ctx, &userv1.UpdateAddressRequest{
		UserId: userID(c), AddressId: c.Param("id"), Label: req.Label, FullName: req.FullName, Phone: req.Phone,
		Line1: req.Line1, Line2: req.Line2, City: req.City, State: req.State, PostalCode: req.PostalCode,
		Country: req.Country, IsDefault: req.IsDefault,
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, addressJSONFromProto(a))
}

func (g *Gateway) deleteAddress(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := g.users.DeleteAddress(ctx, &userv1.DeleteAddressRequest{UserId: userID(c), AddressId: c.Param("id")}); err != nil {
		grpcError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (g *Gateway) setDefaultAddress(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	a, err := g.users.SetDefaultAddress(ctx, &userv1.SetDefaultAddressRequest{UserId: userID(c), AddressId: c.Param("id")})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, addressJSONFromProto(a))
}
