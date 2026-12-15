package zabbix

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	zabbixclient "app/services/zabbix"
)

const (
	cacheFreshFor = 4 * time.Minute
	cacheStaleFor = 5 * time.Minute
)

type TrafficQuery struct {
	OutItemID string `json:"out_item_id"`
	InItemID  string `json:"in_item_id"`
	Duration  string `json:"duration"`
}

type MultiLatestQuery struct {
	ItemIDs      []string `json:"item_ids"`
	BracketedIDs []string `json:"item_ids[]"`
}

type point struct {
	X int64   `json:"x"`
	Y float64 `json:"y"`
}

func Traffic(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadZabbix()); err != nil {
		return web.Fail(err)
	}

	query := TrafficQuery{}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	if !validItemID(query.OutItemID, 32) {
		return web.Invalid("out_item_id", "The out item ID must be a numeric registered ID.")
	}
	if !validItemID(query.InItemID, 32) {
		return web.Invalid("in_item_id", "The in item ID must be a numeric registered ID.")
	}

	duration := 3600
	if query.Duration != "" {
		parsed, err := strconv.Atoi(query.Duration)
		if err != nil || parsed < 60 || parsed > 86400 {
			return web.Invalid("duration", "The duration must be between 60 and 86400 seconds.")
		}
		duration = parsed
	}

	registered, err := models.RegisteredZabbixItemIDs(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, ok := registered[query.OutItemID]; !ok {
		return web.Invalid("out_item_id", "The out item ID is not registered on an active device.")
	}
	if _, ok := registered[query.InItemID]; !ok {
		return web.Invalid("in_item_id", "The in item ID is not registered on an active device.")
	}

	key := "traffic_" + query.OutItemID + "_" + query.InItemID + "_" + strconv.Itoa(duration)
	result, err := cache.Flexible(r, key, cacheFreshFor, cacheStaleFor, func(ctx context.Context) (map[string][]point, error) {
		out, err := services.From(ctx).Zabbix.Traffic(ctx, query.OutItemID, time.Duration(duration)*time.Second)
		if err != nil {
			return nil, err
		}
		in, err := services.From(ctx).Zabbix.Traffic(ctx, query.InItemID, time.Duration(duration)*time.Second)
		if err != nil {
			return nil, err
		}
		return map[string][]point{"out": convertPoints(out), "in": convertPoints(in)}, nil
	})
	if err != nil {
		return unavailable(r, "Zabbix traffic request failed", err)
	}

	return web.JSON(result)
}

func MultiLatest(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadZabbix()); err != nil {
		return web.Fail(err)
	}

	query := MultiLatestQuery{}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	itemIDs := append(query.ItemIDs, query.BracketedIDs...)
	if len(itemIDs) < 1 || len(itemIDs) > 100 {
		return web.Invalid("item_ids", "The item IDs list must contain between 1 and 100 values.")
	}
	for i, id := range itemIDs {
		if !validItemID(id, 64) {
			return web.Invalid("item_ids."+strconv.Itoa(i), "Each item ID must be a numeric registered ID.")
		}
	}

	registered, err := models.RegisteredZabbixItemIDs(r)
	if err != nil {
		return web.Fail(err)
	}
	for i, id := range itemIDs {
		if _, ok := registered[id]; !ok {
			return web.Invalid("item_ids."+strconv.Itoa(i), "Each item ID must be registered on an active device.")
		}
	}

	sort.Strings(itemIDs)
	key := "multi_latest_" + strings.Join(itemIDs, "_")
	values, err := cache.Flexible(r, key, cacheFreshFor, cacheStaleFor, func(ctx context.Context) (map[string]*float64, error) {
		return services.From(ctx).Zabbix.LatestValues(ctx, itemIDs)
	})
	if err != nil {
		return unavailable(r, "Zabbix latest-values request failed", err)
	}

	return web.JSON(values)
}

func validItemID(value string, maxLength int) bool {
	if len(value) == 0 || len(value) > maxLength {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func convertPoints(points []zabbixclient.Point) []point {
	converted := make([]point, len(points))
	for i, item := range points {
		converted[i] = point{X: item.X, Y: item.Y}
	}
	return converted
}

func unavailable(r *web.Request, message string, err error) *web.Response {
	slog.ErrorContext(r, message, "error", err)
	return web.JSON(map[string]string{"error": "Service temporarily unavailable"}).WithStatus(http.StatusServiceUnavailable)
}
