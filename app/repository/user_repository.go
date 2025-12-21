package repository

import (
	"context"
	"time"

	"github.com/VH288/messaging-app/app/models"
	"github.com/VH288/messaging-app/pkg/database"
	"github.com/VH288/messaging-app/pkg/jwttoken"
	"go.elastic.co/apm"
)

func InsertNewUser(ctx context.Context, user *models.User) error {
	span, _ := apm.StartSpan(ctx, "InsertNewUser", "repository")
	defer span.End()
	return database.DB.Create(user).Error
}

func InsertNewUserSession(ctx context.Context, userSession *models.UserSession) error {
	span, _ := apm.StartSpan(ctx, "InsertNewUserSession", "repository")
	defer span.End()
	return database.DB.Create(userSession).Error
}

func GetUserSessionByToken(ctx context.Context, token string) (*models.UserSession, error) {
	span, _ := apm.StartSpan(ctx, "GetUserSessionByToken", "repository")
	defer span.End()
	var (
		resp *models.UserSession
		err  error
	)
	err = database.DB.Where("token = ?", token).Last(&resp).Error
	return resp, err
}

func DeleteUserSessionByToken(ctx context.Context, token string) error {
	span, _ := apm.StartSpan(ctx, "DeleteUserSession", "repository")
	defer span.End()
	return database.DB.Exec("DELETE FROM user_sessions WHERE token = ?", token).Error
}

func UpdateUserSessionToken(ctx context.Context, token string, refreshToken string, now time.Time) error {
	span, _ := apm.StartSpan(ctx, "UpdateUserSession", "repository")
	defer span.End()
	return database.DB.Exec("UPDATE user_sessions SET token = ?, token_expired = ?, updated_at = ? WHERE refresh_token = ?", token, now.Add(jwttoken.MapTypeToken["token"]), now, refreshToken).Error
}

func GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	span, _ := apm.StartSpan(ctx, "GetUserByUsername", "repository")
	defer span.End()
	var (
		resp *models.User
		err  error
	)
	err = database.DB.Where("username = ?", username).Last(&resp).Error
	if err != nil {
		return nil, err
	}
	return resp, nil
}
