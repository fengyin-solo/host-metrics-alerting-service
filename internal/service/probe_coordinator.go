package service

import (
	"context"

	"sysmon/internal/store"
)

type ProbeCoordinator struct {
	backend *store.ProbeBackend
}

func NewProbeCoordinator(backend *store.ProbeBackend) *ProbeCoordinator {
	return &ProbeCoordinator{backend: backend}
}

func (c *ProbeCoordinator) Run(ctx context.Context, host string) error {
	c.backend.Bind(ctx)
	return c.backend.Probe(host)
}
