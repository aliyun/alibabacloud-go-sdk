// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteIpamPoolCidrRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCidr(v string) *DeleteIpamPoolCidrRequest
	GetCidr() *string
	SetClientToken(v string) *DeleteIpamPoolCidrRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteIpamPoolCidrRequest
	GetDryRun() *bool
	SetIpamPoolId(v string) *DeleteIpamPoolCidrRequest
	GetIpamPoolId() *string
	SetRegionId(v string) *DeleteIpamPoolCidrRequest
	GetRegionId() *string
}

type DeleteIpamPoolCidrRequest struct {
	// The preset CIDR block that you want to delete.
	//
	// > Only IPv4 CIDR blocks are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 192.168.1.0/24
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, and you must ensure that the token is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is unique.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run for the request. Valid values:
	//
	// - **true**: performs a dry run and does not delete the CIDR block from the IPAM pool. The system checks whether required parameters are specified, the request format is valid, and service limits are met. If the request fails the dry run, an error is returned. If the request passes the dry run, the DryRunOperation error code is returned.
	//
	// - **false*	- (default): sends the actual request. If the request passes the dry run, an HTTP 2xx status code is returned and the CIDR block is deleted.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID of the IPAM pool.
	//
	// This parameter is required.
	//
	// example:
	//
	// ipam-pool-6rcq3tobayc20t****
	IpamPoolId *string `json:"IpamPoolId,omitempty" xml:"IpamPoolId,omitempty"`
	// The ID of the IPAM hosted region.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to retrieve the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DeleteIpamPoolCidrRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteIpamPoolCidrRequest) GoString() string {
	return s.String()
}

func (s *DeleteIpamPoolCidrRequest) GetCidr() *string {
	return s.Cidr
}

func (s *DeleteIpamPoolCidrRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteIpamPoolCidrRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteIpamPoolCidrRequest) GetIpamPoolId() *string {
	return s.IpamPoolId
}

func (s *DeleteIpamPoolCidrRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteIpamPoolCidrRequest) SetCidr(v string) *DeleteIpamPoolCidrRequest {
	s.Cidr = &v
	return s
}

func (s *DeleteIpamPoolCidrRequest) SetClientToken(v string) *DeleteIpamPoolCidrRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteIpamPoolCidrRequest) SetDryRun(v bool) *DeleteIpamPoolCidrRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteIpamPoolCidrRequest) SetIpamPoolId(v string) *DeleteIpamPoolCidrRequest {
	s.IpamPoolId = &v
	return s
}

func (s *DeleteIpamPoolCidrRequest) SetRegionId(v string) *DeleteIpamPoolCidrRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteIpamPoolCidrRequest) Validate() error {
	return dara.Validate(s)
}
