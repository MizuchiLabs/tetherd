package client

import (
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/assert"
)

func TestUDPServiceIgnoresTCPOnlyPublicPort(t *testing.T) {
	t.Parallel()
	c := newContainer("svc", ports{80: 8080}, map[string]string{
		"traefik.udp.routers.r.entrypoints":               "dns",
		"traefik.udp.services.r.loadbalancer.server.port": "8080",
	})
	c.Ports = append(c.Ports, container.PortSummary{PrivatePort: 53, PublicPort: 1053, Type: "udp"})
	cfg := build(t, c)
	assert.Equal(t, "10.0.0.5:1053", cfg.UDP.Services["r"].LoadBalancer.Servers[0].Address)
}
