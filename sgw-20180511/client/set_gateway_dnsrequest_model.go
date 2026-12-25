// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewayDNSRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDnsServer(v string) *SetGatewayDNSRequest
	GetDnsServer() *string
	SetGatewayId(v string) *SetGatewayDNSRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *SetGatewayDNSRequest
	GetSecurityToken() *string
}

type SetGatewayDNSRequest struct {
	// The IP addresses of the DNS servers. If you specify multiple IP addresses, separate them with commas.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100.100.XX.XX,100.100.XX.XX
	DnsServer *string `json:"DnsServer,omitempty" xml:"DnsServer,omitempty"`
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000c6hshwukkbryp****
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s SetGatewayDNSRequest) String() string {
	return dara.Prettify(s)
}

func (s SetGatewayDNSRequest) GoString() string {
	return s.String()
}

func (s *SetGatewayDNSRequest) GetDnsServer() *string {
	return s.DnsServer
}

func (s *SetGatewayDNSRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *SetGatewayDNSRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *SetGatewayDNSRequest) SetDnsServer(v string) *SetGatewayDNSRequest {
	s.DnsServer = &v
	return s
}

func (s *SetGatewayDNSRequest) SetGatewayId(v string) *SetGatewayDNSRequest {
	s.GatewayId = &v
	return s
}

func (s *SetGatewayDNSRequest) SetSecurityToken(v string) *SetGatewayDNSRequest {
	s.SecurityToken = &v
	return s
}

func (s *SetGatewayDNSRequest) Validate() error {
	return dara.Validate(s)
}
