package apitokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/nationalid"
)

const (
	tokenLifetime = 30 * 24 * time.Hour
	refreshWindow = time.Hour
)

var (
	errInvalidToken    = errors.New("API token is invalid")
	errRefreshTooEarly = errors.New("API token refresh is not available yet")
)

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

	if _, err := rate.Attempt(r, "api-token-issuance:account:"+form.NationalID, rate.PerMinute(5)); err != nil {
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
	familyID, err := newFamilyID()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	token := models.APIToken{
		UserID:    user.ID,
		TokenHash: tokenHash(rawToken),
		FamilyID:  familyID,
		Abilities: db.NewJSON(abilities),
		ExpiresAt: now.Add(tokenLifetime),
	}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"access_token": rawToken,
		"token_type":   "Bearer",
		"abilities":    token.Abilities.V,
		"expires_at":   token.ExpiresAt,
		"expires_in":   int64(tokenLifetime.Seconds()),
	})
}

func Bootstrap(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	if _, err := rate.Attempt(r, "web-api-token-bootstrap:user:"+fmt.Sprint(user.ID), rate.PerMinute(10)); err != nil {
		return web.Fail(err)
	}

	abilities := make([]string, 0, len(supportedAbilities))
	for _, ability := range supportedAbilities {
		if user.CanIssueAPITokenAbility(ability) {
			abilities = append(abilities, ability)
		}
	}
	rawToken, err := newToken()
	if err != nil {
		return web.Fail(err)
	}
	familyID, err := newFamilyID()
	if err != nil {
		return web.Fail(err)
	}

	token := models.APIToken{
		UserID: user.ID, TokenHash: tokenHash(rawToken), FamilyID: familyID,
		Abilities: db.NewJSON(abilities), ExpiresAt: date.Now(r).Add(tokenLifetime),
	}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"access_token": rawToken,
		"token_type":   "Bearer",
		"abilities":    abilities,
		"expires_at":   token.ExpiresAt,
		"expires_in":   int64(tokenLifetime.Seconds()),
	})
}

func Refresh(r *web.Request) *web.Response {
	authenticatedUser := models.CurrentUser(r)
	if authenticatedUser == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	var rawToken string
	var expiresAt time.Time
	var rotatedTokenID int64
	var rotatedUserID int64
	var rotatedFamilyID string
	var abilities []string
	err := db.Transaction(r, func(ctx context.Context) error {
		candidate, err := model.Query[models.APIToken]().
			WhereEq("user_id", authenticatedUser.ID).
			WhereEq("token_hash", tokenHash(r.BearerToken())).
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return errInvalidToken
			}
			return err
		}
		if candidate.FamilyID == "" {
			return errInvalidToken
		}
		if _, err := lockTokenFamily(ctx, candidate.FamilyID); err != nil {
			return err
		}
		token, err := model.Query[models.APIToken]().
			WhereEq("user_id", authenticatedUser.ID).
			WhereEq("token_hash", tokenHash(r.BearerToken())).
			LockForUpdate().
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return errInvalidToken
			}
			return err
		}
		now := date.Now(ctx)
		if token.FamilyID != candidate.FamilyID || token.RotatedAt != nil || token.RevokedAt != nil || !now.Before(token.ExpiresAt) {
			return errInvalidToken
		}
		if now.Before(token.ExpiresAt.Add(-refreshWindow)) {
			return errRefreshTooEarly
		}

		user, err := model.Query[models.User]().Find(ctx, token.UserID)
		if err != nil {
			return err
		}
		abilities = refreshableAbilities(&user, token.Abilities.V)
		rawToken, err = newToken()
		if err != nil {
			return err
		}

		replacement := models.APIToken{
			UserID:    token.UserID,
			TokenHash: tokenHash(rawToken),
			FamilyID:  token.FamilyID,
			Abilities: db.NewJSON(abilities),
			ExpiresAt: now.Add(tokenLifetime),
		}
		if err := model.Create(ctx, &replacement); err != nil {
			return err
		}

		changed, err := db.Table("api_tokens").
			WhereEq("id", token.ID).
			WhereNull("rotated_at").
			WhereNull("revoked_at").
			Update(ctx, db.Values{"rotated_at": now, "revoked_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		if changed != 1 {
			return errInvalidToken
		}

		expiresAt = replacement.ExpiresAt
		rotatedTokenID = token.ID
		rotatedUserID = token.UserID
		rotatedFamilyID = token.FamilyID
		return nil
	})
	if errors.Is(err, errInvalidToken) {
		return web.Abort(http.StatusUnauthorized)
	}
	if errors.Is(err, errRefreshTooEarly) {
		return web.Abort(http.StatusBadRequest)
	}
	if err != nil {
		return web.Fail(err)
	}

	slog.InfoContext(r, "api.token.rotated", "token_id", rotatedTokenID, "user_id", rotatedUserID, "family_id", rotatedFamilyID)
	return web.JSON(map[string]any{
		"access_token": rawToken,
		"token_type":   "Bearer",
		"abilities":    abilities,
		"expires_at":   expiresAt,
		"expires_in":   int64(tokenLifetime.Seconds()),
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

	now := date.Now(r)
	if !now.Before(token.ExpiresAt) || token.FamilyID == "" {
		return nil, nil
	}
	if token.RotatedAt != nil {
		if err := revokeTokenFamily(r, token); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if token.RevokedAt != nil {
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
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	err := db.Transaction(r, func(ctx context.Context) error {
		candidate, err := model.Query[models.APIToken]().
			WhereEq("user_id", user.ID).
			WhereEq("token_hash", tokenHash(r.BearerToken())).
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return errInvalidToken
			}
			return err
		}
		if candidate.FamilyID == "" {
			return errInvalidToken
		}
		if _, err := lockTokenFamily(ctx, candidate.FamilyID); err != nil {
			return err
		}
		// Refresh uses the same family lock before inserting a successor. Do not
		// re-reject the candidate here: it may have been rotated while this
		// transaction waited for that lock, and logout must revoke the successor.
		now := date.Now(ctx)
		_, err = db.Table("api_tokens").
			WhereEq("family_id", candidate.FamilyID).
			WhereNull("revoked_at").
			Update(ctx, db.Values{"revoked_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		return nil
	})
	if errors.Is(err, errInvalidToken) {
		return web.Abort(http.StatusUnauthorized)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func revokeTokenFamily(r *web.Request, token models.APIToken) error {
	var revoked int64
	var replayed bool
	err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := lockTokenFamily(ctx, token.FamilyID); errors.Is(err, errInvalidToken) {
			return nil
		} else if err != nil {
			return err
		}
		now := date.Now(ctx)
		if !now.Before(token.ExpiresAt) {
			return nil
		}
		replayed = true
		changed, err := db.Table("api_tokens").
			WhereEq("family_id", token.FamilyID).
			WhereNull("revoked_at").
			Update(ctx, db.Values{"revoked_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		revoked = changed
		return nil
	})
	if err != nil {
		return err
	}
	if replayed {
		slog.WarnContext(r, "api.token.reuse_detected", "token_id", token.ID, "user_id", token.UserID, "family_id", token.FamilyID, "revoked_tokens", revoked)
	}
	return nil
}

func lockTokenFamily(ctx context.Context, familyID string) (models.APIToken, error) {
	root, err := model.Query[models.APIToken]().
		WhereEq("family_id", familyID).
		OrderBy("id").
		LockForUpdate().
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return models.APIToken{}, errInvalidToken
		}
		return models.APIToken{}, err
	}
	return root, nil
}

func refreshableAbilities(user *models.User, current []string) []string {
	abilities := make([]string, 0, len(current))
	seen := make(map[string]bool, len(current))
	for _, ability := range current {
		if seen[ability] || !user.CanIssueAPITokenAbility(ability) {
			continue
		}
		seen[ability] = true
		abilities = append(abilities, ability)
	}
	return abilities
}

func newToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "hg_" + base64.RawURLEncoding.EncodeToString(bytes), nil
}

func newFamilyID() (string, error) {
	familyID, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return familyID.String(), nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
