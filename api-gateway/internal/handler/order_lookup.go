package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

var (
	errOrderNotFound = errors.New("order not found")
	errOrderClosed   = errors.New("order is closed")
)

type orderInfo struct {
	ID          string  `json:"id"`
	TotalAmount float64 `json:"total_amount"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
}

// findOwn returns an order only if it belongs to the given user.
func (h *OrderHandler) findOwn(ctx context.Context, orderID, userID string) (*orderInfo, error) {
	if orderID == "" || userID == "" {
		return nil, errOrderNotFound
	}
	query := url.Values{"user_id": {userID}}
	resp, err := h.read(ctx, "/orders/"+url.PathEscape(orderID)+"?"+query.Encode())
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

// recordPayment links an order to its payment. It tells whether this call made
// the link: calling it again changes nothing.
func (h *OrderHandler) recordPayment(ctx context.Context, orderID, paymentID string) (changed bool, err error) {
	return h.tellOrder(ctx, orderID, "payment", paymentID)
}

// recordRefund marks an order as refunded.
func (h *OrderHandler) recordRefund(ctx context.Context, orderID, paymentID string) error {
	_, err := h.tellOrder(ctx, orderID, "refund", paymentID)
	return err
}

func (h *OrderHandler) tellOrder(ctx context.Context, orderID, action, paymentID string) (bool, error) {
	resp, err := h.send(ctx, http.MethodPut, "/orders/"+url.PathEscape(orderID)+"/"+action, map[string]string{"payment_id": paymentID})
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusConflict:
		return false, errOrderClosed
	default:
		return false, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var result struct {
		Data struct {
			Changed bool `json:"changed"`
		} `json:"data"`
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result.Data.Changed, err
}
