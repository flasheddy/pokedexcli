package pokeapi

import (
	"net/http"
	"time"
)

// Client is a PokeAPI HTTP client.
type Client struct {
	httpClient http.Client
}

// NewClient returns a Client configured with the given request timeout.
func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
