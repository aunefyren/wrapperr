package utilities

import (
	"errors"
	"net"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

var (
	trustedProxyMu   sync.RWMutex
	trustedProxyNets []*net.IPNet
)

// ParseTrustedProxies splits a comma-separated list of IP addresses and CIDR
// ranges (the trusted_proxies setting) and validates every entry. An empty
// value gives an empty list, which means no proxy is trusted.
func ParseTrustedProxies(value string) ([]string, error) {
	proxies := []string{}
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if _, err := proxyNet(entry); err != nil {
			return nil, errors.New("Invalid trusted proxy '" + SanitizeLogValue(entry) + "'. Expected an IP address or a CIDR range.")
		}
		proxies = append(proxies, entry)
	}
	return proxies, nil
}

// proxyNet turns an IP address or CIDR range into a network.
func proxyNet(entry string) (*net.IPNet, error) {
	if strings.Contains(entry, "/") {
		_, network, err := net.ParseCIDR(entry)
		return network, err
	}
	ip := net.ParseIP(entry)
	if ip == nil {
		return nil, errors.New("invalid IP address")
	}
	bits := 128
	if ip.To4() != nil {
		ip = ip.To4()
		bits = 32
	}
	return &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)}, nil
}

// SetTrustedProxies stores the proxies that RequestIsHTTPS trusts. Pass the
// same list that was given to the router's SetTrustedProxies.
func SetTrustedProxies(proxies []string) {
	networks := []*net.IPNet{}
	for _, entry := range proxies {
		if network, err := proxyNet(entry); err == nil {
			networks = append(networks, network)
		}
	}
	trustedProxyMu.Lock()
	trustedProxyNets = networks
	trustedProxyMu.Unlock()
}

// isTrustedProxy reports whether the TCP peer of the request is a trusted proxy.
func isTrustedProxy(context *gin.Context) bool {
	host, _, err := net.SplitHostPort(context.Request.RemoteAddr)
	if err != nil {
		host = context.Request.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}

	trustedProxyMu.RLock()
	defer trustedProxyMu.RUnlock()
	for _, network := range trustedProxyNets {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// RequestHost returns the host the browser addressed: X-Forwarded-Host when a
// trusted proxy sets it, otherwise the Host header.
func RequestHost(context *gin.Context) string {
	if isTrustedProxy(context) {
		if forwarded, _, _ := strings.Cut(context.GetHeader("X-Forwarded-Host"), ","); strings.TrimSpace(forwarded) != "" {
			return strings.TrimSpace(forwarded)
		}
	}
	return context.Request.Host
}

// RequestIsHTTPS reports whether the browser reached Wrapperr over HTTPS:
// either Wrapperr terminated TLS itself, or a trusted proxy says so in
// X-Forwarded-Proto. The header is ignored from anyone else, since any client
// can send it.
func RequestIsHTTPS(context *gin.Context) bool {
	if context.Request.TLS != nil {
		return true
	}
	if !isTrustedProxy(context) {
		return false
	}
	proto, _, _ := strings.Cut(context.GetHeader("X-Forwarded-Proto"), ",")
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}
