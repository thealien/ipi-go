// Package ipinfo provides information about ip address (cidr, geo, etc)
package ipinfo

import (
	"context"
	"fmt"
	"net/netip"

	"ipi/internal/ipwhois"
)

type Service struct {
	client *ipwhois.Client
}

func New(c *ipwhois.Client) *Service {
	return &Service{client: c}
}

func (s *Service) Lookup(ctx context.Context, ip string) (*Info, error) {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrInvalidIP, ip)
	}

	if addr.IsPrivate() || addr.IsLoopback() || addr.IsUnspecified() ||
		addr.IsLinkLocalUnicast() || addr.IsMulticast() {
		return nil, fmt.Errorf("%w: %q", ErrReservedIP, ip)
	}

	resp, err := s.client.Get(ctx, addr.String())
	if err != nil {
		return nil, fmt.Errorf("ipwhois get: %w", err)
	}
	return toInfo(resp), nil
}

func toInfo(r *ipwhois.Response) *Info {
	var i Info
	i.IP = r.IP

	i.Geo.Country = r.Country
	i.Geo.CountryCode = r.CountryCode
	i.Geo.Region = r.Region
	i.Geo.City = r.City
	i.Geo.Postal = r.Postal
	i.Geo.Timezone = r.Timezone.ID
	i.Geo.Latitude = r.Latitude
	i.Geo.Longitude = r.Longitude

	i.Network.ASN = r.Connection.ASN
	i.Network.ASNOrg = r.Connection.Domain
	i.Network.ISP = r.Connection.ISP
	i.Network.Organization = r.Connection.Org

	if r.Type == "IPv6" {
		i.Technical.Version = 6
	} else {
		i.Technical.Version = 4
	}
	i.Technical.Hostname = r.Connection.Domain

	return &i
}
