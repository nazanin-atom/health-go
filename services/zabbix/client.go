package zabbix

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

const trafficMaxSamples = 5000

type Point struct {
	X int64   `json:"x"`
	Y float64 `json:"y"`
}

type Client interface {
	Traffic(context.Context, string, time.Duration) ([]Point, error)
	LatestValues(context.Context, []string) (map[string]*float64, error)
}

type APIClient struct {
	Endpoint string
	Token    string
}

func NewClient(endpoint, token string) *APIClient {
	return &APIClient{Endpoint: endpoint, Token: token}
}

func (c *APIClient) Traffic(ctx context.Context, itemID string, duration time.Duration) ([]Point, error) {
	now := date.Now(ctx)
	records, hasResult, err := request[[]historyRecord](ctx, c, "history.get", map[string]any{
		"output":    []string{"clock", "value"},
		"history":   3,
		"itemids":   []string{itemID},
		"sortfield": "clock",
		"sortorder": "DESC",
		"limit":     trafficMaxSamples,
		"time_from": now.Add(-duration).Unix(),
		"time_till": now.Unix(),
	})
	if err != nil {
		return nil, err
	}
	if !hasResult {
		return []Point{}, nil
	}

	sort.SliceStable(records, func(i, j int) bool { return records[i].Clock < records[j].Clock })
	points := make([]Point, 0, max(0, len(records)-1))
	for i := 1; i < len(records); i++ {
		previous, current := records[i-1], records[i]
		if current.Clock <= previous.Clock {
			points = append(points, Point{X: current.Clock * 1000, Y: 0})
			continue
		}

		bytesPerSecond := 0.0
		if current.Value >= previous.Value {
			bytesPerSecond = (current.Value - previous.Value) / float64(current.Clock-previous.Clock)
		}
		points = append(points, Point{X: current.Clock * 1000, Y: math.Round(bytesPerSecond/1000000*100) / 100})
	}

	return points, nil
}

func (c *APIClient) LatestValues(ctx context.Context, itemIDs []string) (map[string]*float64, error) {
	result := make(map[string]*float64, len(itemIDs))
	for _, id := range itemIDs {
		result[id] = nil
	}
	if len(itemIDs) == 0 {
		return result, nil
	}

	items, hasResult, err := request[[]latestItem](ctx, c, "item.get", map[string]any{
		"output":  []string{"itemid", "lastvalue"},
		"itemids": itemIDs,
	})
	if err != nil {
		return nil, err
	}
	if !hasResult {
		return nil, errors.New("Zabbix API returned an unexpected latest-values response")
	}

	for _, item := range items {
		if _, requested := result[item.ItemID]; !requested || item.LastValue == nil {
			continue
		}
		value, err := strconv.ParseFloat(*item.LastValue, 64)
		if err != nil {
			return nil, fmt.Errorf("parse Zabbix latest value for item %s: %w", item.ItemID, err)
		}
		result[item.ItemID] = &value
	}

	return result, nil
}

func request[T any](ctx context.Context, client *APIClient, method string, params any) (T, bool, error) {
	var zero T
	if client.Endpoint == "" || client.Token == "" {
		return zero, false, errors.New("Zabbix service is not configured")
	}

	payload := rpcRequest{JSONRPC: "2.0", Method: method, Params: params, ID: 1}
	response, err := httpclient.Timeout(10*time.Second).
		Token(client.Token).
		AcceptJSON().
		JSON(payload).
		Post(ctx, client.Endpoint)
	if err != nil {
		return zero, false, fmt.Errorf("send Zabbix API request: %w", err)
	}
	if !response.Successful() {
		return zero, false, fmt.Errorf("Zabbix API HTTP error: %d", response.Status)
	}

	envelope, err := response.JSON[rpcResponse[T]]()
	if err != nil {
		return zero, false, fmt.Errorf("decode Zabbix API response: %w", err)
	}
	if envelope.Error != nil {
		return zero, false, fmt.Errorf("Zabbix API error %d: %s", envelope.Error.Code, envelope.Error.Message)
	}
	if envelope.Result == nil {
		return zero, false, nil
	}

	return *envelope.Result, true, nil
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
	ID      int    `json:"id"`
}

type rpcResponse[T any] struct {
	Result *T        `json:"result"`
	Error  *rpcError `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type historyRecord struct {
	Clock int64   `json:"clock,string"`
	Value float64 `json:"value,string"`
}

type latestItem struct {
	ItemID    string  `json:"itemid"`
	LastValue *string `json:"lastvalue"`
}
