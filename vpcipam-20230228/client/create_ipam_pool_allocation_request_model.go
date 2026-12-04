// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateIpamPoolAllocationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCidr(v string) *CreateIpamPoolAllocationRequest
	GetCidr() *string
	SetCidrMask(v int32) *CreateIpamPoolAllocationRequest
	GetCidrMask() *int32
	SetClientToken(v string) *CreateIpamPoolAllocationRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateIpamPoolAllocationRequest
	GetDryRun() *bool
	SetIpamPoolAllocationDescription(v string) *CreateIpamPoolAllocationRequest
	GetIpamPoolAllocationDescription() *string
	SetIpamPoolAllocationName(v string) *CreateIpamPoolAllocationRequest
	GetIpamPoolAllocationName() *string
	SetIpamPoolId(v string) *CreateIpamPoolAllocationRequest
	GetIpamPoolId() *string
	SetRegionId(v string) *CreateIpamPoolAllocationRequest
	GetRegionId() *string
}

type CreateIpamPoolAllocationRequest struct {
	// The CIDR block used to create a custom reserved CIDR block from the IPAM pool.
	//
	// > You must specify at least one of the **Cidr*	- and **CidrMask*	- parameters.
	//
	// example:
	//
	// 192.168.1.0/24
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// The CIDR mask used to create a custom reserved CIDR block from the IPAM pool.
	//
	// > You must specify at least one of the **Cidr*	- and **CidrMask*	- parameters.
	//
	// example:
	//
	// 24
	CidrMask *int32 `json:"CidrMask,omitempty" xml:"CidrMask,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that the value is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is unique.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: prechecks the request without creating the custom reserved CIDR block. The system checks whether required parameters are specified, the request format is valid, and service limits are met. If the request fails the precheck, an error is returned. If the request passes the precheck, the DryRunOperation error code is returned.
	//
	// - **false*	- (default): sends the request. If the request passes the precheck, an HTTP 2xx status code is returned and the custom reserved CIDR block is created.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The description of the custom reserved CIDR block.
	//
	// The description must be 1 to 256 characters in length and must start with a letter or a Chinese character. It cannot start with `http://` or `https://`. If you do not specify this parameter, it is empty by default.
	//
	// example:
	//
	// test description
	IpamPoolAllocationDescription *string `json:"IpamPoolAllocationDescription,omitempty" xml:"IpamPoolAllocationDescription,omitempty"`
	// The name of the custom reserved CIDR block.
	//
	// The name must be 1 to 128 characters in length and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// test name
	IpamPoolAllocationName *string `json:"IpamPoolAllocationName,omitempty" xml:"IpamPoolAllocationName,omitempty"`
	// The instance ID of the IPAM pool.
	//
	// This parameter is required.
	//
	// example:
	//
	// ipam-pool-6rcq3tobayc20t****
	IpamPoolId *string `json:"IpamPoolId,omitempty" xml:"IpamPoolId,omitempty"`
	// The region ID of the custom reserved CIDR block to be created.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateIpamPoolAllocationRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateIpamPoolAllocationRequest) GoString() string {
	return s.String()
}

func (s *CreateIpamPoolAllocationRequest) GetCidr() *string {
	return s.Cidr
}

func (s *CreateIpamPoolAllocationRequest) GetCidrMask() *int32 {
	return s.CidrMask
}

func (s *CreateIpamPoolAllocationRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateIpamPoolAllocationRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateIpamPoolAllocationRequest) GetIpamPoolAllocationDescription() *string {
	return s.IpamPoolAllocationDescription
}

func (s *CreateIpamPoolAllocationRequest) GetIpamPoolAllocationName() *string {
	return s.IpamPoolAllocationName
}

func (s *CreateIpamPoolAllocationRequest) GetIpamPoolId() *string {
	return s.IpamPoolId
}

func (s *CreateIpamPoolAllocationRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateIpamPoolAllocationRequest) SetCidr(v string) *CreateIpamPoolAllocationRequest {
	s.Cidr = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) SetCidrMask(v int32) *CreateIpamPoolAllocationRequest {
	s.CidrMask = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) SetClientToken(v string) *CreateIpamPoolAllocationRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) SetDryRun(v bool) *CreateIpamPoolAllocationRequest {
	s.DryRun = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) SetIpamPoolAllocationDescription(v string) *CreateIpamPoolAllocationRequest {
	s.IpamPoolAllocationDescription = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) SetIpamPoolAllocationName(v string) *CreateIpamPoolAllocationRequest {
	s.IpamPoolAllocationName = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) SetIpamPoolId(v string) *CreateIpamPoolAllocationRequest {
	s.IpamPoolId = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) SetRegionId(v string) *CreateIpamPoolAllocationRequest {
	s.RegionId = &v
	return s
}

func (s *CreateIpamPoolAllocationRequest) Validate() error {
	return dara.Validate(s)
}
