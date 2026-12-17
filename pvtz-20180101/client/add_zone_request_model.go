// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddZoneRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *AddZoneRequest
	GetClientToken() *string
	SetDnsGroup(v string) *AddZoneRequest
	GetDnsGroup() *string
	SetLang(v string) *AddZoneRequest
	GetLang() *string
	SetProxyPattern(v string) *AddZoneRequest
	GetProxyPattern() *string
	SetResourceGroupId(v string) *AddZoneRequest
	GetResourceGroupId() *string
	SetZoneName(v string) *AddZoneRequest
	GetZoneName() *string
	SetZoneTag(v string) *AddZoneRequest
	GetZoneTag() *string
	SetZoneType(v string) *AddZoneRequest
	GetZoneType() *string
}

type AddZoneRequest struct {
	// The client token that ensures the idempotence of the request. Generate a token on your client to ensure that the token is unique across different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 21079fa016944979537637959d09bc
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The location zone of the built-in authoritative zone. Valid values:
	//
	// - **NORMAL_ZONE**: Normal zone. DNS query responses are cached. The system queries the built-in authoritative normal zone only when a cache miss occurs. DNS record changes take effect based on the time-to-live (TTL). Custom line resolution and weighted resolution are not supported.
	//
	// - **FAST_ZONE**: Fast zone. Recommended. The system directly responds to DNS queries with the lowest resolution latency. Record changes take effect in real time. Custom line resolution and weighted resolution are supported.
	//
	// Default value: **NORMAL_ZONE**.
	//
	// >The built-in authoritative accelerated zone is located before the cache module, and resolution results are not cached. Enable [NSCD for ECS](https://help.aliyun.com/document_detail/2592999.html) to reduce the increase in DNS queries caused by the lack of local cache, thereby avoiding excessive additional costs.
	//
	// ><props="china">Starting April 30, 2025 (UTC+8), when users who newly activate Alibaba Cloud DNS PrivateZone add a zone, the zone is set to an accelerated zone by default.
	//
	// example:
	//
	// FAST_ZONE
	DnsGroup *string `json:"DnsGroup,omitempty" xml:"DnsGroup,omitempty"`
	// The language of the response. Valid values:
	//
	// 	- **zh**: Chinese.
	//
	// 	- **en**: English.
	//
	// Default value: **en**.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Specifies whether to enable the recursive proxy for subdomains. Valid values:
	//
	// - **ZONE**: Disabled. When a DNS query is made for a non-existent subdomain under this domain name, NXDOMAIN is directly returned to indicate that the subdomain does not exist.
	//
	// - **RECORD**: Enabled. When a DNS query is made for a non-existent subdomain under this domain name, the system sequentially queries the forwarding and recursive resolution modules, and responds to the DNS query with the final resolution result.
	//
	// Default value: **ZONE**.
	//
	// example:
	//
	// ZONE
	ProxyPattern *string `json:"ProxyPattern,omitempty" xml:"ProxyPattern,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmykd63gt****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The name of the zone to add.
	//
	// example:
	//
	// example.com
	ZoneName *string `json:"ZoneName,omitempty" xml:"ZoneName,omitempty"`
	// This parameter is not available to users. Do not specify a value for this parameter.
	//
	// example:
	//
	// BLINK
	ZoneTag *string `json:"ZoneTag,omitempty" xml:"ZoneTag,omitempty"`
	// This parameter is not available to users. Do not specify a value for this parameter.
	//
	// example:
	//
	// CLOUD_PRODUCT_ZONE
	ZoneType *string `json:"ZoneType,omitempty" xml:"ZoneType,omitempty"`
}

func (s AddZoneRequest) String() string {
	return dara.Prettify(s)
}

func (s AddZoneRequest) GoString() string {
	return s.String()
}

func (s *AddZoneRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddZoneRequest) GetDnsGroup() *string {
	return s.DnsGroup
}

func (s *AddZoneRequest) GetLang() *string {
	return s.Lang
}

func (s *AddZoneRequest) GetProxyPattern() *string {
	return s.ProxyPattern
}

func (s *AddZoneRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *AddZoneRequest) GetZoneName() *string {
	return s.ZoneName
}

func (s *AddZoneRequest) GetZoneTag() *string {
	return s.ZoneTag
}

func (s *AddZoneRequest) GetZoneType() *string {
	return s.ZoneType
}

func (s *AddZoneRequest) SetClientToken(v string) *AddZoneRequest {
	s.ClientToken = &v
	return s
}

func (s *AddZoneRequest) SetDnsGroup(v string) *AddZoneRequest {
	s.DnsGroup = &v
	return s
}

func (s *AddZoneRequest) SetLang(v string) *AddZoneRequest {
	s.Lang = &v
	return s
}

func (s *AddZoneRequest) SetProxyPattern(v string) *AddZoneRequest {
	s.ProxyPattern = &v
	return s
}

func (s *AddZoneRequest) SetResourceGroupId(v string) *AddZoneRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *AddZoneRequest) SetZoneName(v string) *AddZoneRequest {
	s.ZoneName = &v
	return s
}

func (s *AddZoneRequest) SetZoneTag(v string) *AddZoneRequest {
	s.ZoneTag = &v
	return s
}

func (s *AddZoneRequest) SetZoneType(v string) *AddZoneRequest {
	s.ZoneType = &v
	return s
}

func (s *AddZoneRequest) Validate() error {
	return dara.Validate(s)
}
