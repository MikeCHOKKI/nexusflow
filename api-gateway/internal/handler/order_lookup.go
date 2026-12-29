package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

var errOrderNotFound = errors.New("order not found")

type orderInfo struct {
	ID          string  `json:"id"`
	TotalAmount float64 `json:"total_amount"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
}

// findOwn returns an order only if it belongs to the given user.
func (h *OrderHandler) findOwn(orderID, userID string) (*orderInfo, error) {
	if orderID == "" || userID == "" {
		return nil, errOrderNotFound
	}
	query := url.Values{"user_id": {userID}}
	resp, err := http.Get(h.restURL("/orders/" + url.PathEscape(orderID) + "?" + query.Encode()))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusBadRequest {
		return nil, errOrderNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var result struct {
		Data orderInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}
