package models

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	APITokenAbilityTrafficRead = "traffic:read"
	ZabbixDeviceTypeNetwork    = "network"
	ZabbixDeviceTypeWireless   = "wireless"
)

type ZabbixDevice struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	Type            string    `json:"type"`
	OutItemID       *string   `json:"out_item_id"`
	InItemID        *string   `json:"in_item_id"`
	SignalItemID    *string   `json:"signal_item_id"`
	FrequencyItemID *string   `json:"frequency_item_id"`
	ResponseItemID  *string   `json:"response_item_id"`
	InitialDuration int64     `json:"initial_duration" db:",default"`
	Min             *float64  `json:"min"`
	Max             *float64  `json:"max"`
	SortOrder       int64     `json:"sort_order" db:",default"`
	IsActive        bool      `json:"is_active" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (d ZabbixDevice) ItemIDs() []string {
	ids := make([]string, 0, 5)
	for _, id := range []*string{d.OutItemID, d.InItemID, d.SignalItemID, d.FrequencyItemID, d.ResponseItemID} {
		if id != nil && *id != "" {
			ids = append(ids, *id)
		}
	}
	return ids
}

func RegisteredZabbixItemIDs(ctx context.Context) (map[string]struct{}, error) {
	devices, err := model.Query[ZabbixDevice]().WhereEq("is_active", true).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make(map[string]struct{})
	for _, device := range devices {
		for _, id := range device.ItemIDs() {
			ids[id] = struct{}{}
		}
	}

	return ids, nil
}

func SortedZabbixItemIDs(ctx context.Context) ([]string, error) {
	registered, err := RegisteredZabbixItemIDs(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(registered))
	for id := range registered {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

func (u *User) HasZabbixPermission() bool {
	return u.CanAccessZabbix
}

func ReadZabbix() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasZabbixPermission() && user.HasAPITokenAbility(APITokenAbilityTrafficRead))
	}
}
