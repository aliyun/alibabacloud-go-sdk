// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReleaseIpv6AddressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ReleaseIpv6AddressRequest
	GetClientToken() *string
	SetDryRun(v bool) *ReleaseIpv6AddressRequest
	GetDryRun() *bool
	SetIpv6AddressId(v string) *ReleaseIpv6AddressRequest
	GetIpv6AddressId() *string
	SetOwnerAccount(v string) *ReleaseIpv6AddressRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ReleaseIpv6AddressRequest
	GetOwnerId() *int64
	SetRegionId(v string) *ReleaseIpv6AddressRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *ReleaseIpv6AddressRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ReleaseIpv6AddressRequest
	GetResourceOwnerId() *int64
}

type ReleaseIpv6AddressRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must ensure that it is unique among different requests. The token can contain a maximum of 64 ASCII characters. If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is unique.
	//
	// example:
	//
	// 0c593ea1-3bea-11e9-b96b-88e9fe63****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: sends a check request and does not create the IP address pool. The system checks whether required parameters are specified, the request format is valid, and service limits are met. If the request fails the check, the corresponding error is returned. If the request passes the check, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a regular request. If the request passes the check, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID of the IPv6 address.
	//
	// This parameter is required.
	//
	// example:
	//
	// ipv6-2zen5j4axcp5l5qyy****
	Ipv6AddressId *string `json:"Ipv6AddressId,omitempty" xml:"Ipv6AddressId,omitempty"`
	OwnerAccount  *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId       *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s ReleaseIpv6AddressRequest) String() string {
	return dara.Prettify(s)
}

func (s ReleaseIpv6AddressRequest) GoString() string {
	return s.String()
}

func (s *ReleaseIpv6AddressRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ReleaseIpv6AddressRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ReleaseIpv6AddressRequest) GetIpv6AddressId() *string {
	return s.Ipv6AddressId
}

func (s *ReleaseIpv6AddressRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ReleaseIpv6AddressRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ReleaseIpv6AddressRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ReleaseIpv6AddressRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ReleaseIpv6AddressRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ReleaseIpv6AddressRequest) SetClientToken(v string) *ReleaseIpv6AddressRequest {
	s.ClientToken = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) SetDryRun(v bool) *ReleaseIpv6AddressRequest {
	s.DryRun = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) SetIpv6AddressId(v string) *ReleaseIpv6AddressRequest {
	s.Ipv6AddressId = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) SetOwnerAccount(v string) *ReleaseIpv6AddressRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) SetOwnerId(v int64) *ReleaseIpv6AddressRequest {
	s.OwnerId = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) SetRegionId(v string) *ReleaseIpv6AddressRequest {
	s.RegionId = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) SetResourceOwnerAccount(v string) *ReleaseIpv6AddressRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) SetResourceOwnerId(v int64) *ReleaseIpv6AddressRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ReleaseIpv6AddressRequest) Validate() error {
	return dara.Validate(s)
}
