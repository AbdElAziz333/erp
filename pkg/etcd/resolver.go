package etcd

import (
	"fmt"
	"math/rand"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func (e *Client) Resolve(serviceName string) (string, error) {
    prefix := fmt.Sprintf("services/%s/", serviceName)
    resp, err := e.client.Get(e.ctx, prefix, clientv3.WithPrefix())
    if err != nil {
        return "", err
    }

    if len(resp.Kvs) == 0 {
        return "", fmt.Errorf("no instances found for %s", serviceName)
    }

    var candidates []string
    for _, kv := range resp.Kvs {
        candidates = append(candidates, string(kv.Value))
    }

    // Your existing Shuffle and Health Probe logic goes here...
    // Note: Instead of Consul's Health() API, you just use the list from etcd
    // and continue with your manual http client probes as you did before.
    
    rand.Shuffle(len(candidates), func(i, j int) {
        candidates[i], candidates[j] = candidates[j], candidates[i]
    })
    
    return "http://" + candidates[0], nil 
}