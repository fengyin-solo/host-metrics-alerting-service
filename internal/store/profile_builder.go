package store

import (
	"fmt"
	"sync"
)

type HostProfile struct {
	Labels map[string]string
}

type ProfileBuilder struct {
	mu    sync.RWMutex
	cache map[string]*HostProfile
}

func NewProfileBuilder() *ProfileBuilder {
	return &ProfileBuilder{cache: make(map[string]*HostProfile)}
}

func (b *ProfileBuilder) Build(key string, labels []string) (profile *HostProfile, err error) {
	profile = &HostProfile{}
	b.mu.Lock()
	b.cache[key] = profile
	b.mu.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("profile build failed: %v", recovered)
		}
	}()
	for _, label := range labels {
		if label == "panic" {
			panic("invalid label source")
		}
		if profile.Labels == nil {
			profile.Labels = make(map[string]string)
		}
		profile.Labels[label] = "active"
	}
	return profile, nil
}

func (b *ProfileBuilder) Get(key string) (*HostProfile, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	profile, ok := b.cache[key]
	if !ok {
		return nil, ErrNotFound
	}
	return profile, nil
}
