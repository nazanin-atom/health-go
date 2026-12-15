package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/nationalid"
)

const tokenLifetime = 30 * 24 * time.Hour

var supportedAbilities = []string{
	models.APITokenAbilityCalendar,
	models.APITokenAbilityTodosRead,
	models.APITokenAbilityTodosWrite,
	models.APITokenAbilityNotificationsRead,
	models.APITokenAbilityNotificationsWrite,
	models.APITokenAbilityTicketsRead,
	models.APITokenAbilityTicketsWrite,
	models.APITokenAbilityTrafficRead,
	models.APITokenAbilityReportsRead,
	models.APITokenAbilityHRRead,
}

type Credentials struct {
	NationalID string   `json:"national_id"`
	Password   string   `json:"password"`
	Abilities  []string `json:"abilities"`
}

func (f *Credentials) Rules() validation.Rules {
	f.NationalID = nationalid.Normalize(f.NationalID)
	return validation.For(f,
		rule.Field(&f.NationalID, rule.Required, rule.Digits(10), nationalid.ValidationRule()),
		rule.Field(&f.Password, rule.Required, hash.Password),
		rule.Field(&f.Abilities, rule.In(supportedAbilities...)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().Where("national_id", "=", form.NationalID).First(r)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			hash.From(r).CheckLogin(form.Password, "")
			return web.Abort(http.StatusUnauthorized)
		}
		return web.Fail(err)
	}

	hasher := hash.From(r)
	if !hasher.CheckLogin(form.Password, user.Password) {
		return web.Abort(http.StatusUnauthorized)
	}
	for _, ability := range form.Abilities {
		if !user.CanIssueAPITokenAbility(ability) {
			return web.Abort(http.StatusForbidden)
		}
	}
	if hasher.NeedsRehash(user.Password) {
		hashed, err := hasher.Make(form.Password)
		if err != nil {
			return web.Fail(err)
		}
		if err := model.Update(r, &user, db.Values{"password": hashed}); err != nil {
			return web.Fail(err)
		}
	}

	abilities := form.Abilities
	if abilities == nil {
		abilities = []string{}
	}

	rawToken, err := newToken()
	if err != nil {
		return web.Fail(err)
	}

	token := models.APIToken{
		UserID:    user.ID,
		TokenHash: tokenHash(rawToken),
		Abilities: db.NewJSON(abilities),
		ExpiresAt: date.Now(r).Add(tokenLifetime),
	}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"access_token": rawToken,
		"token_type":   "Bearer",
		"abilities":    token.Abilities.V,
		"expires_at":   token.ExpiresAt,
	})
}

func User(r *web.Request) (*models.User, error) {
	rawToken := r.BearerToken()
	if rawToken == "" {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().WhereEq("token_hash", tokenHash(rawToken)).First(r)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return nil, nil
		}
		return nil, err
	}
	if !date.Now(r).Before(token.ExpiresAt) {
		return nil, nil
	}

	user, err := model.Query[models.User]().Find(r, token.UserID)
	if err == nil {
		user.APITokenAbilities = token.Abilities.V
	}
	return auth.Found(&user, err)
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	_, err := db.Table("api_tokens").
		WhereEq("user_id", user.ID).
		WhereEq("token_hash", tokenHash(r.BearerToken())).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func newToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "hg_" + base64.RawURLEncoding.EncodeToString(bytes), nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
