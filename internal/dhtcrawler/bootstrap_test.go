package dhtcrawler

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmappedAddrPort(t *testing.T) {
	t.Parallel()

	// net.IPv4 returns the 16-byte form, as resolvers can.
	mapped := UnmappedAddrPort(&net.UDPAddr{IP: net.IPv4(1, 2, 3, 4), Port: 6881})
	assert.True(t, mapped.Addr().Is4())
	assert.Equal(t, "1.2.3.4:6881", mapped.String())

	v6 := UnmappedAddrPort(&net.UDPAddr{IP: net.ParseIP("2001:db8::1"), Port: 6881})
	assert.True(t, v6.Addr().Is6())
}
