// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAvailableVSwitchCidrRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCidrMask(v int32) *GetAvailableVSwitchCidrRequest
	GetCidrMask() *int32
	SetMaxResults(v int32) *GetAvailableVSwitchCidrRequest
	GetMaxResults() *int32
	SetOwnerAccount(v string) *GetAvailableVSwitchCidrRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *GetAvailableVSwitchCidrRequest
	GetOwnerId() *int64
	SetParentCidrBlock(v string) *GetAvailableVSwitchCidrRequest
	GetParentCidrBlock() *string
	SetRegionId(v string) *GetAvailableVSwitchCidrRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *GetAvailableVSwitchCidrRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *GetAvailableVSwitchCidrRequest
	GetResourceOwnerId() *int64
	SetVpcId(v string) *GetAvailableVSwitchCidrRequest
	GetVpcId() *string
}

type GetAvailableVSwitchCidrRequest struct {
	// The mask length of the available vSwitch CIDR blocks to be queried.
	//
	// Valid values: an integer less than or equal to 29.
	//
	// This parameter is required.
	//
	// example:
	//
	// 24
	CidrMask *int32 `json:"CidrMask,omitempty" xml:"CidrMask,omitempty"`
	// The maximum number of entries to return for this query. Default value: 5. Maximum value: 10.
	//
	// example:
	//
	// 10
	MaxResults   *int32  `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The parent CIDR block, which is used to limit the allocation scope of available vSwitch CIDR blocks.
	//
	// The value must be a CIDR block (primary or secondary) of the VPC or its subnet. The mask length must not be greater than the value of CidrMask. If this parameter is specified, the returned available vSwitch CIDR blocks are allocated within this parent CIDR block. If this parameter is not specified, the CIDR blocks are allocated from the primary and secondary CIDR blocks of the VPC in sequence by default.
	//
	// example:
	//
	// 172.16.0.0/12
	ParentCidrBlock *string `json:"ParentCidrBlock,omitempty" xml:"ParentCidrBlock,omitempty"`
	// The region ID of the VPC.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to obtain the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The ID of the VPC for which you want to query available vSwitch CIDR blocks.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-bp1b1xjllp3ve5yze****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s GetAvailableVSwitchCidrRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAvailableVSwitchCidrRequest) GoString() string {
	return s.String()
}

func (s *GetAvailableVSwitchCidrRequest) GetCidrMask() *int32 {
	return s.CidrMask
}

func (s *GetAvailableVSwitchCidrRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *GetAvailableVSwitchCidrRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *GetAvailableVSwitchCidrRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *GetAvailableVSwitchCidrRequest) GetParentCidrBlock() *string {
	return s.ParentCidrBlock
}

func (s *GetAvailableVSwitchCidrRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetAvailableVSwitchCidrRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *GetAvailableVSwitchCidrRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *GetAvailableVSwitchCidrRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *GetAvailableVSwitchCidrRequest) SetCidrMask(v int32) *GetAvailableVSwitchCidrRequest {
	s.CidrMask = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetMaxResults(v int32) *GetAvailableVSwitchCidrRequest {
	s.MaxResults = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetOwnerAccount(v string) *GetAvailableVSwitchCidrRequest {
	s.OwnerAccount = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetOwnerId(v int64) *GetAvailableVSwitchCidrRequest {
	s.OwnerId = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetParentCidrBlock(v string) *GetAvailableVSwitchCidrRequest {
	s.ParentCidrBlock = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetRegionId(v string) *GetAvailableVSwitchCidrRequest {
	s.RegionId = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetResourceOwnerAccount(v string) *GetAvailableVSwitchCidrRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetResourceOwnerId(v int64) *GetAvailableVSwitchCidrRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) SetVpcId(v string) *GetAvailableVSwitchCidrRequest {
	s.VpcId = &v
	return s
}

func (s *GetAvailableVSwitchCidrRequest) Validate() error {
	return dara.Validate(s)
}
