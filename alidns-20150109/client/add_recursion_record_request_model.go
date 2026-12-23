// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddRecursionRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *AddRecursionRecordRequest
	GetClientToken() *string
	SetPriority(v int32) *AddRecursionRecordRequest
	GetPriority() *int32
	SetRequestSource(v string) *AddRecursionRecordRequest
	GetRequestSource() *string
	SetRr(v string) *AddRecursionRecordRequest
	GetRr() *string
	SetTtl(v int32) *AddRecursionRecordRequest
	GetTtl() *int32
	SetType(v string) *AddRecursionRecordRequest
	GetType() *string
	SetUserClientIp(v string) *AddRecursionRecordRequest
	GetUserClientIp() *string
	SetValue(v string) *AddRecursionRecordRequest
	GetValue() *string
	SetWeight(v int32) *AddRecursionRecordRequest
	GetWeight() *int32
	SetZoneId(v string) *AddRecursionRecordRequest
	GetZoneId() *string
}

type AddRecursionRecordRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can generate the value on your client, but you must ensure that it is unique among different requests. The token can only contain ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 6447728c8578e66aacf062d2df4446dc
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The priority of the MX record. A smaller value indicates a higher priority. Valid values: 1 to 99.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The DNS resolution line. Default value: **default**. For more information, see:
	//
	// <props="china">[DNS resolution lines](https://help.aliyun.com/document_detail/29807.html)
	//
	// <props="intl">[DNS resolution lines](https://www.alibabacloud.com/help/zh/doc-detail/29807.htm)
	//
	// example:
	//
	// default
	RequestSource *string `json:"RequestSource,omitempty" xml:"RequestSource,omitempty"`
	// The host record. The host record is the prefix of the domain name. Common values include www, @, 	- (wildcard DNS resolution), and mail (commonly used for email).
	//
	// For example, to resolve @.example.com, set the host record to "@" instead of leaving it empty.
	//
	// example:
	//
	// www
	Rr *string `json:"Rr,omitempty" xml:"Rr,omitempty"`
	// The time-to-live (TTL) of the DNS record in the local cache. Valid values: 5, 30, 60, 3600 (1 hour), 43200 (12 hours), and 86400 (24 hours). Unit: seconds. Default value: 60.
	//
	// example:
	//
	// 60
	Ttl *int32 `json:"Ttl,omitempty" xml:"Ttl,omitempty"`
	// The type of the DNS record. Valid values:
	//
	// - A: IPv4 record. Maps a domain name to an IPv4 address.
	//
	// - AAAA: IPv6 record. Maps a domain name to an IPv6 address.
	//
	// - CNAME: Canonical name record. Points a domain name to another domain name.
	//
	// - MX: Mail exchange record. Points a domain name to a mail server address.
	//
	// - TXT: Text record. Stores arbitrary human-readable text.
	//
	// - SRV: Service record. Identifies a server that provides a specific service and is commonly used in directory management for Microsoft systems.
	//
	// - NS: Name server record. Delegates a subdomain to another DNS service provider for resolution.
	//
	// - CAA: Certification Authority Authorization record. Restricts the certificate authorities that can issue certificates for a domain name.
	//
	// - URL: URL forwarding record. Redirects a domain name to another existing website.
	//
	// - SVCB: Service binding record. Discloses supported protocols and service parameters through DNS records for service discovery.
	//
	// - HTTPS: HTTPS record. Specifies secure HTTPS connection protocols and the optimal service site address for HTTPS services.
	//
	// example:
	//
	// A
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The IP address of the client.
	//
	// example:
	//
	// 192.168.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
	// The value of the DNS record. Specify the value based on the DNS record type.
	//
	// example:
	//
	// 1.1.1.1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The weight of the DNS record. Valid values: integers from 1 to 100. Default value: 1. You can set different weights for addresses to return them based on the weight ratio in DNS queries.
	//
	// example:
	//
	// 2
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
	// The zone ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 173671468000011
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s AddRecursionRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s AddRecursionRecordRequest) GoString() string {
	return s.String()
}

func (s *AddRecursionRecordRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddRecursionRecordRequest) GetPriority() *int32 {
	return s.Priority
}

func (s *AddRecursionRecordRequest) GetRequestSource() *string {
	return s.RequestSource
}

func (s *AddRecursionRecordRequest) GetRr() *string {
	return s.Rr
}

func (s *AddRecursionRecordRequest) GetTtl() *int32 {
	return s.Ttl
}

func (s *AddRecursionRecordRequest) GetType() *string {
	return s.Type
}

func (s *AddRecursionRecordRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *AddRecursionRecordRequest) GetValue() *string {
	return s.Value
}

func (s *AddRecursionRecordRequest) GetWeight() *int32 {
	return s.Weight
}

func (s *AddRecursionRecordRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *AddRecursionRecordRequest) SetClientToken(v string) *AddRecursionRecordRequest {
	s.ClientToken = &v
	return s
}

func (s *AddRecursionRecordRequest) SetPriority(v int32) *AddRecursionRecordRequest {
	s.Priority = &v
	return s
}

func (s *AddRecursionRecordRequest) SetRequestSource(v string) *AddRecursionRecordRequest {
	s.RequestSource = &v
	return s
}

func (s *AddRecursionRecordRequest) SetRr(v string) *AddRecursionRecordRequest {
	s.Rr = &v
	return s
}

func (s *AddRecursionRecordRequest) SetTtl(v int32) *AddRecursionRecordRequest {
	s.Ttl = &v
	return s
}

func (s *AddRecursionRecordRequest) SetType(v string) *AddRecursionRecordRequest {
	s.Type = &v
	return s
}

func (s *AddRecursionRecordRequest) SetUserClientIp(v string) *AddRecursionRecordRequest {
	s.UserClientIp = &v
	return s
}

func (s *AddRecursionRecordRequest) SetValue(v string) *AddRecursionRecordRequest {
	s.Value = &v
	return s
}

func (s *AddRecursionRecordRequest) SetWeight(v int32) *AddRecursionRecordRequest {
	s.Weight = &v
	return s
}

func (s *AddRecursionRecordRequest) SetZoneId(v string) *AddRecursionRecordRequest {
	s.ZoneId = &v
	return s
}

func (s *AddRecursionRecordRequest) Validate() error {
	return dara.Validate(s)
}
