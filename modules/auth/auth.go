// Copyright 2019 GoAdmin Core Team. All rights reserved.
// Use of this source code is governed by a Apache-2.0 style
// license that can be found in the LICENSE file.

// Butterfly change: persist and atomically consume form tokens in the shared database.

package auth

import (
	"github.com/GoAdminGroup/go-admin/modules/logger"

	"github.com/GoAdminGroup/go-admin/context"
	"github.com/GoAdminGroup/go-admin/modules/db"
	"github.com/GoAdminGroup/go-admin/modules/service"
	"github.com/GoAdminGroup/go-admin/plugins/admin/models"
	"github.com/GoAdminGroup/go-admin/plugins/admin/modules"
	uuid "github.com/satori/go.uuid"
	"golang.org/x/crypto/bcrypt"
)

// Auth get the user model from Context.
func Auth(ctx *context.Context) models.UserModel {
	return ctx.User().(models.UserModel)
}

// Check check the password and username and return the user model.
func Check(password string, username string, conn db.Connection) (user models.UserModel, ok bool) {

	user = models.User().SetConn(conn).FindByUserName(username)

	if user.IsEmpty() {
		ok = false
	} else {
		if comparePassword(password, user.Password) {
			ok = true
			user = user.WithRoles().WithPermissions().WithMenus()
			user.UpdatePwd(EncodePassword([]byte(password)))
		} else {
			ok = false
		}
	}
	return
}

func comparePassword(comPwd, pwdHash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(pwdHash), []byte(comPwd))
	return err == nil
}

// EncodePassword encode the password.
func EncodePassword(pwd []byte) string {
	hash, err := bcrypt.GenerateFromPassword(pwd, bcrypt.DefaultCost)
	if err != nil {
		return ""
	}
	return string(hash)
}

// SetCookie set the cookie.
func SetCookie(ctx *context.Context, user models.UserModel, conn db.Connection) error {
	ses, err := InitSession(ctx, conn)

	if err != nil {
		return err
	}

	return ses.Add("user_id", user.Id)
}

// DelCookie delete the cookie from Context.
func DelCookie(ctx *context.Context, conn db.Connection) error {
	ses, err := InitSession(ctx, conn)

	if err != nil {
		return err
	}

	return ses.Clear()
}

type TokenService struct {
	conn         db.Connection
	valuesColumn string
}

func (s *TokenService) Name() string {
	return TokenServiceKey
}

func InitCSRFTokenSrv(conn db.Connection) (string, service.Service) {
	return TokenServiceKey, &TokenService{conn: conn, valuesColumn: conn.GetDelimiter() + "values" + conn.GetDelimiter2()}
}

const (
	TokenServiceKey = "token_csrf_helper"
	ServiceKey      = "auth"
)

func GetTokenService(s interface{}) *TokenService {
	if srv, ok := s.(*TokenService); ok {
		return srv
	}
	panic("wrong service")
}

const csrfTokenMarker = "__csrf_token__"

// AddToken issues a form token only after it has been stored successfully.
func (s *TokenService) AddToken() string {
	token := modules.Uuid()
	ok := s.changeToken("INSERT INTO goadmin_session (sid, "+s.valuesColumn+") VALUES (?, ?)", token)
	if !ok {
		return ""
	}
	return token
}

// CheckToken consumes the stored row atomically across server instances.
func (s *TokenService) CheckToken(token string) bool {
	// Preserve exact token matching on case-insensitive database collations.
	id, err := uuid.FromString(token)
	if err != nil || id.String() != token {
		return false
	}
	return s.changeToken("DELETE FROM goadmin_session WHERE sid = ? AND "+s.valuesColumn+" = ?", token)
}

func (s *TokenService) changeToken(query, token string) bool {
	result, err := s.conn.Exec(query, token, csrfTokenMarker)
	if err != nil {
		logger.Error("csrf token storage error: ", err)
		return false
	}
	n, err := result.RowsAffected()
	if err != nil {
		logger.Error("csrf token affected rows error: ", err)
		return false
	}
	return n == 1
}

// CSRFToken is type of a csrf token list.
type CSRFToken []string

type Processor func(ctx *context.Context) (model models.UserModel, exist bool, msg string)

type Service struct {
	P Processor
}

func (s *Service) Name() string {
	return "auth"
}

func GetService(s interface{}) *Service {
	if srv, ok := s.(*Service); ok {
		return srv
	}
	panic("wrong service")
}

func NewService(processor Processor) *Service {
	return &Service{
		P: processor,
	}
}
