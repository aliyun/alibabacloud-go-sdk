// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInboundEndpointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *DescribeInboundEndpointResponseBody
	GetCreateTime() *string
	SetCreateTimestamp(v int64) *DescribeInboundEndpointResponseBody
	GetCreateTimestamp() *int64
	SetEndpointType(v string) *DescribeInboundEndpointResponseBody
	GetEndpointType() *string
	SetId(v string) *DescribeInboundEndpointResponseBody
	GetId() *string
	SetIpConfigs(v []*DescribeInboundEndpointResponseBodyIpConfigs) *DescribeInboundEndpointResponseBody
	GetIpConfigs() []*DescribeInboundEndpointResponseBodyIpConfigs
	SetName(v string) *DescribeInboundEndpointResponseBody
	GetName() *string
	SetRequestId(v string) *DescribeInboundEndpointResponseBody
	GetRequestId() *string
	SetSecurityGroupId(v string) *DescribeInboundEndpointResponseBody
	GetSecurityGroupId() *string
	SetSpecVersion(v string) *DescribeInboundEndpointResponseBody
	GetSpecVersion() *string
	SetStatus(v string) *DescribeInboundEndpointResponseBody
	GetStatus() *string
	SetUpdateTime(v string) *DescribeInboundEndpointResponseBody
	GetUpdateTime() *string
	SetUpdateTimestamp(v int64) *DescribeInboundEndpointResponseBody
	GetUpdateTimestamp() *int64
	SetVpcId(v string) *DescribeInboundEndpointResponseBody
	GetVpcId() *string
	SetVpcName(v string) *DescribeInboundEndpointResponseBody
	GetVpcName() *string
	SetVpcRegionId(v string) *DescribeInboundEndpointResponseBody
	GetVpcRegionId() *string
}

type DescribeInboundEndpointResponseBody struct {
	// The creation time.
	//
	// example:
	//
	// 2018-01-23T03:15Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creation timestamp.
	//
	// example:
	//
	// 1516775741000
	CreateTimestamp *int64 `json:"CreateTimestamp,omitempty" xml:"CreateTimestamp,omitempty"`
	// The endpoint type. Valid values:
	//
	// - **public**: Internet-facing endpoint. Currently, only public endpoints are supported.
	//
	// example:
	//
	// src
	EndpointType *string `json:"EndpointType,omitempty" xml:"EndpointType,omitempty"`
	// The endpoint ID, which uniquely identifies the endpoint.
	//
	// example:
	//
	// 6726
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The list of IP configurations.
	IpConfigs []*DescribeInboundEndpointResponseBodyIpConfigs `json:"IpConfigs,omitempty" xml:"IpConfigs,omitempty" type:"Repeated"`
	// The endpoint name.
	//
	// example:
	//
	// endpoint-test-name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F0FCB52A-D512-41A0-8595-40234EDCFD8B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The security group ID.
	//
	// example:
	//
	// sg-8vb3sigz86xc-group-test
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The specification version.
	//
	// - standard: Standard Edition.
	//
	// example:
	//
	// standard
	SpecVersion *string `json:"SpecVersion,omitempty" xml:"SpecVersion,omitempty"`
	// The endpoint status. Valid values:
	//
	// - SUCCESS: Normal.
	//
	// - INIT: Creating.
	//
	// - FAILED: Creation failed.
	//
	// - CHANGE_INIT: Modifying.
	//
	// - CHANGE_FAILED: Modification failed.
	//
	// - EXCEPTION: Abnormal.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The update time.
	//
	// example:
	//
	// 2018-01-24T06:35Z
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The update timestamp.
	//
	// example:
	//
	// 1516775741000
	UpdateTimestamp *int64 `json:"UpdateTimestamp,omitempty" xml:"UpdateTimestamp,omitempty"`
	// The inbound VPC ID.
	//
	// example:
	//
	// vpc-1111
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The inbound VPC name.
	//
	// example:
	//
	// daily-vpc-name
	VpcName *string `json:"VpcName,omitempty" xml:"VpcName,omitempty"`
	// The region ID of the inbound VPC.
	//
	// example:
	//
	// cn-hangzhou
	VpcRegionId *string `json:"VpcRegionId,omitempty" xml:"VpcRegionId,omitempty"`
}

func (s DescribeInboundEndpointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeInboundEndpointResponseBody) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *DescribeInboundEndpointResponseBody) GetEndpointType() *string {
	return s.EndpointType
}

func (s *DescribeInboundEndpointResponseBody) GetId() *string {
	return s.Id
}

func (s *DescribeInboundEndpointResponseBody) GetIpConfigs() []*DescribeInboundEndpointResponseBodyIpConfigs {
	return s.IpConfigs
}

func (s *DescribeInboundEndpointResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeInboundEndpointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeInboundEndpointResponseBody) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *DescribeInboundEndpointResponseBody) GetSpecVersion() *string {
	return s.SpecVersion
}

func (s *DescribeInboundEndpointResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeInboundEndpointResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *DescribeInboundEndpointResponseBody) GetUpdateTimestamp() *int64 {
	return s.UpdateTimestamp
}

func (s *DescribeInboundEndpointResponseBody) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeInboundEndpointResponseBody) GetVpcName() *string {
	return s.VpcName
}

func (s *DescribeInboundEndpointResponseBody) GetVpcRegionId() *string {
	return s.VpcRegionId
}

func (s *DescribeInboundEndpointResponseBody) SetCreateTime(v string) *DescribeInboundEndpointResponseBody {
	s.CreateTime = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetCreateTimestamp(v int64) *DescribeInboundEndpointResponseBody {
	s.CreateTimestamp = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetEndpointType(v string) *DescribeInboundEndpointResponseBody {
	s.EndpointType = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetId(v string) *DescribeInboundEndpointResponseBody {
	s.Id = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetIpConfigs(v []*DescribeInboundEndpointResponseBodyIpConfigs) *DescribeInboundEndpointResponseBody {
	s.IpConfigs = v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetName(v string) *DescribeInboundEndpointResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetRequestId(v string) *DescribeInboundEndpointResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetSecurityGroupId(v string) *DescribeInboundEndpointResponseBody {
	s.SecurityGroupId = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetSpecVersion(v string) *DescribeInboundEndpointResponseBody {
	s.SpecVersion = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetStatus(v string) *DescribeInboundEndpointResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetUpdateTime(v string) *DescribeInboundEndpointResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetUpdateTimestamp(v int64) *DescribeInboundEndpointResponseBody {
	s.UpdateTimestamp = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetVpcId(v string) *DescribeInboundEndpointResponseBody {
	s.VpcId = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetVpcName(v string) *DescribeInboundEndpointResponseBody {
	s.VpcName = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) SetVpcRegionId(v string) *DescribeInboundEndpointResponseBody {
	s.VpcRegionId = &v
	return s
}

func (s *DescribeInboundEndpointResponseBody) Validate() error {
	if s.IpConfigs != nil {
		for _, item := range s.IpConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeInboundEndpointResponseBodyIpConfigs struct {
	// The zone ID of the vSwitch.
	//
	// example:
	//
	// cn-hangzhou-a
	AzId *string `json:"AzId,omitempty" xml:"AzId,omitempty"`
	// The IPv4 CIDR block of the vSwitch.
	//
	// example:
	//
	// 172.16.0.0/24
	CidrBlock *string `json:"CidrBlock,omitempty" xml:"CidrBlock,omitempty"`
	// The IPv4 address.
	//
	// example:
	//
	// 172.16.xx.xx
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-8vbmks7hzrmk-vswitch-id
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
}

func (s DescribeInboundEndpointResponseBodyIpConfigs) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointResponseBodyIpConfigs) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) GetAzId() *string {
	return s.AzId
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) GetCidrBlock() *string {
	return s.CidrBlock
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) GetIp() *string {
	return s.Ip
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) SetAzId(v string) *DescribeInboundEndpointResponseBodyIpConfigs {
	s.AzId = &v
	return s
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) SetCidrBlock(v string) *DescribeInboundEndpointResponseBodyIpConfigs {
	s.CidrBlock = &v
	return s
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) SetIp(v string) *DescribeInboundEndpointResponseBodyIpConfigs {
	s.Ip = &v
	return s
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) SetVSwitchId(v string) *DescribeInboundEndpointResponseBodyIpConfigs {
	s.VSwitchId = &v
	return s
}

func (s *DescribeInboundEndpointResponseBodyIpConfigs) Validate() error {
	return dara.Validate(s)
}
