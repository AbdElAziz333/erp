package consul

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func (c *consulClient) Resolve(serviceName string) (string, error) {
	services, _, err := c.client.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return "", err
	}
	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances for %s", serviceName)
	}

	type candidate struct {
		host string
		port int
	}

	candidates := make([]candidate, 0, len(services))
	seen := make(map[string]struct{}, len(services))
	for _, entry := range services {
		host := entry.Service.Address
		if host == "" {
			host = entry.Node.Address
		}
		port := entry.Service.Port
		if host == "" || port == 0 {
			continue
		}

		key := fmt.Sprintf("%s:%d", host, port)
		if _, ok := seen[key]; ok {
			continue
		}

		seen[key] = struct{}{}
		candidates = append(candidates, candidate{host: host, port: port})
	}

	if len(candidates) == 0 {
		return "", fmt.Errorf("no usable instances for %s", serviceName)
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	httpClient := &http.Client{Timeout: 500 * time.Millisecond}
	maxProbes := 3
	if len(candidates) < maxProbes {
		maxProbes = len(candidates)
	}

	for i := 0; i < maxProbes; i++ {
		cand := candidates[i]
		healthURL := fmt.Sprintf("http://%s:%d/health", cand.host, cand.port)
		resp, err := httpClient.Get(healthURL)
		if err != nil {
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return fmt.Sprintf("http://%s:%d", cand.host, cand.port), nil
		}
	}

	chosen := candidates[0]
	return fmt.Sprintf("http://%s:%d", chosen.host, chosen.port), nil
}