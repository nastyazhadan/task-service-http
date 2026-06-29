package client

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/sony/gobreaker/v2"
)

const (
	serviceName = "email-service"

	defaultTimeout     = 2 * time.Second
	defaultOpenTimeout = 20 * time.Second
	emailTimeout       = 30 * time.Millisecond

	defaultThreshold = 3
	maxRequests      = 1
)

type MockClient struct {
	timeout time.Duration
	breaker *gobreaker.CircuitBreaker[struct{}]
	logger  *slog.Logger
}

func NewMockClient(timeout time.Duration, failureThreshold int, openTimeout time.Duration, logger *slog.Logger) *MockClient {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if failureThreshold <= 0 {
		failureThreshold = defaultThreshold
	}
	if openTimeout <= 0 {
		openTimeout = defaultOpenTimeout
	}
	if logger == nil {
		logger = slog.Default()
	}

	breaker := gobreaker.NewCircuitBreaker[struct{}](gobreaker.Settings{
		Name:        serviceName,
		MaxRequests: maxRequests,
		Timeout:     openTimeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= uint32(failureThreshold)
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			logger.Info(
				"circuit breaker state changed",
				slog.String("name", name),
				slog.String("from", from.String()),
				slog.String("to", to.String()),
			)
		},
	})

	return &MockClient{
		timeout: timeout,
		breaker: breaker,
		logger:  logger,
	}
}

func (c *MockClient) SendInvite(ctx context.Context, to string, teamName string) error {
	_, err := c.breaker.Execute(func() (struct{}, error) {
		ctxWithTimeout, cancel := context.WithTimeout(ctx, c.timeout)
		defer cancel()

		select {
		case <-ctxWithTimeout.Done():
			return struct{}{}, fmt.Errorf("send invite timeout: %w", ctx.Err())

		case <-time.After(emailTimeout):
			c.logger.Info(
				"mock invite email sent",
				slog.String("to", to),
				slog.String("team", teamName),
			)

			return struct{}{}, nil
		}
	})

	if err != nil {
		return fmt.Errorf("send invite: %w", err)
	}

	return nil
}
