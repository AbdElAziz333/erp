package consul

import "fmt"

func (c *consulClient) Resolve(serviceName string) (string, error) {
    services, _, err := c.client.Health().Service(serviceName, "", true, nil)
    if err != nil {
        return "", err
    }
    if len(services) == 0 {
        return "", fmt.Errorf("no healthy instances for %s", serviceName)
    }

    entry := services[0]
    return fmt.Sprintf("http://%s:%d", entry.Service.Address, entry.Service.Port), nil
}