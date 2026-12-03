package models

import "time"

type HookEndpoint struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HookRequest struct {
	ID             int64     `json:"id"`
	HookEndpointID int64     `json:"hook_endpoint_id"`
	Method         string    `json:"method"`
	Path           string    `json:"path"`
	Headers        string    `json:"headers"`
	QueryData      string    `json:"query_data"`
	Body           string    `json:"body"`
	BodyEncoding   string    `json:"body_encoding"`
	BodySize       int       `json:"body_size"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
