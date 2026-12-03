// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyVpcCidrBlockRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyVpcCidrBlockRequest
	GetClientToken() *string
	SetDryRun(v bool) *ModifyVpcCidrBlockRequest
	GetDryRun() *bool
	SetOriginalCidrBlock(v string) *ModifyVpcCidrBlockRequest
	GetOriginalCidrBlock() *string
	SetRegionId(v string) *ModifyVpcCidrBlockRequest
	GetRegionId() *string
	SetTargetCidrBlock(v string) *ModifyVpcCidrBlockRequest
	GetTargetCidrBlock() *string
	SetVpcId(v string) *ModifyVpcCidrBlockRequest
	GetVpcId() *string
}

type ModifyVpcCidrBlockRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform only a dry run on the request. Valid values:
	//
	// - **true**: sends a dry run request and does not modify the CIDR block of the virtual private cloud (VPC). If the request fails the dry run, an error is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, an HTTP 2xx status code is returned and the modification is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The original CIDR block of the VPC that you want to modify. Both primary and secondary CIDR blocks are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.0.0/8
	OriginalCidrBlock *string `json:"OriginalCidrBlock,omitempty" xml:"OriginalCidrBlock,omitempty"`
	// The region ID of the VPC.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The target CIDR block of the VPC.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.0.0/16
	TargetCidrBlock *string `json:"TargetCidrBlock,omitempty" xml:"TargetCidrBlock,omitempty"`
	// The ID of the VPC.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-bp1di7uewzmtvfuq8****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ModifyVpcCidrBlockRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpcCidrBlockRequest) GoString() string {
	return s.String()
}

func (s *ModifyVpcCidrBlockRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyVpcCidrBlockRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyVpcCidrBlockRequest) GetOriginalCidrBlock() *string {
	return s.OriginalCidrBlock
}

func (s *ModifyVpcCidrBlockRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyVpcCidrBlockRequest) GetTargetCidrBlock() *string {
	return s.TargetCidrBlock
}

func (s *ModifyVpcCidrBlockRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ModifyVpcCidrBlockRequest) SetClientToken(v string) *ModifyVpcCidrBlockRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyVpcCidrBlockRequest) SetDryRun(v bool) *ModifyVpcCidrBlockRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyVpcCidrBlockRequest) SetOriginalCidrBlock(v string) *ModifyVpcCidrBlockRequest {
	s.OriginalCidrBlock = &v
	return s
}

func (s *ModifyVpcCidrBlockRequest) SetRegionId(v string) *ModifyVpcCidrBlockRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyVpcCidrBlockRequest) SetTargetCidrBlock(v string) *ModifyVpcCidrBlockRequest {
	s.TargetCidrBlock = &v
	return s
}

func (s *ModifyVpcCidrBlockRequest) SetVpcId(v string) *ModifyVpcCidrBlockRequest {
	s.VpcId = &v
	return s
}

func (s *ModifyVpcCidrBlockRequest) Validate() error {
	return dara.Validate(s)
}
