// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInboundEndpointsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInboundEndpoints(v *DescribeInboundEndpointsResponseBodyInboundEndpoints) *DescribeInboundEndpointsResponseBody
	GetInboundEndpoints() *DescribeInboundEndpointsResponseBodyInboundEndpoints
	SetPageNumber(v int32) *DescribeInboundEndpointsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeInboundEndpointsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeInboundEndpointsResponseBody
	GetRequestId() *string
	SetTotalItems(v int32) *DescribeInboundEndpointsResponseBody
	GetTotalItems() *int32
	SetTotalPages(v int32) *DescribeInboundEndpointsResponseBody
	GetTotalPages() *int32
}

type DescribeInboundEndpointsResponseBody struct {
	InboundEndpoints *DescribeInboundEndpointsResponseBodyInboundEndpoints `json:"InboundEndpoints,omitempty" xml:"InboundEndpoints,omitempty" type:"Struct"`
	// The current page number.
	//
	// example:
	//
	// 2
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 39CB16E5-4180-49F2-A060-23C0ECEB80D9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of items.
	//
	// example:
	//
	// 100
	TotalItems *int32 `json:"TotalItems,omitempty" xml:"TotalItems,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 1
	TotalPages *int32 `json:"TotalPages,omitempty" xml:"TotalPages,omitempty"`
}

func (s DescribeInboundEndpointsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointsResponseBody) GetInboundEndpoints() *DescribeInboundEndpointsResponseBodyInboundEndpoints {
	return s.InboundEndpoints
}

func (s *DescribeInboundEndpointsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeInboundEndpointsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeInboundEndpointsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeInboundEndpointsResponseBody) GetTotalItems() *int32 {
	return s.TotalItems
}

func (s *DescribeInboundEndpointsResponseBody) GetTotalPages() *int32 {
	return s.TotalPages
}

func (s *DescribeInboundEndpointsResponseBody) SetInboundEndpoints(v *DescribeInboundEndpointsResponseBodyInboundEndpoints) *DescribeInboundEndpointsResponseBody {
	s.InboundEndpoints = v
	return s
}

func (s *DescribeInboundEndpointsResponseBody) SetPageNumber(v int32) *DescribeInboundEndpointsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBody) SetPageSize(v int32) *DescribeInboundEndpointsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBody) SetRequestId(v string) *DescribeInboundEndpointsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBody) SetTotalItems(v int32) *DescribeInboundEndpointsResponseBody {
	s.TotalItems = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBody) SetTotalPages(v int32) *DescribeInboundEndpointsResponseBody {
	s.TotalPages = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBody) Validate() error {
	if s.InboundEndpoints != nil {
		if err := s.InboundEndpoints.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeInboundEndpointsResponseBodyInboundEndpoints struct {
	InboundEndpoint []*DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint `json:"InboundEndpoint,omitempty" xml:"InboundEndpoint,omitempty" type:"Repeated"`
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpoints) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpoints) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpoints) GetInboundEndpoint() []*DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	return s.InboundEndpoint
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpoints) SetInboundEndpoint(v []*DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) *DescribeInboundEndpointsResponseBodyInboundEndpoints {
	s.InboundEndpoint = v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpoints) Validate() error {
	if s.InboundEndpoint != nil {
		for _, item := range s.InboundEndpoint {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint struct {
	CreateTime      *string                                                                       `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	CreateTimestamp *int64                                                                        `json:"CreateTimestamp,omitempty" xml:"CreateTimestamp,omitempty"`
	EndpointType    *string                                                                       `json:"EndpointType,omitempty" xml:"EndpointType,omitempty"`
	Id              *string                                                                       `json:"Id,omitempty" xml:"Id,omitempty"`
	IpConfigs       *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs `json:"IpConfigs,omitempty" xml:"IpConfigs,omitempty" type:"Struct"`
	Name            *string                                                                       `json:"Name,omitempty" xml:"Name,omitempty"`
	SecurityGroupId *string                                                                       `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	SpecVersion     *string                                                                       `json:"SpecVersion,omitempty" xml:"SpecVersion,omitempty"`
	Status          *string                                                                       `json:"Status,omitempty" xml:"Status,omitempty"`
	UpdateTime      *string                                                                       `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	UpdateTimestamp *int64                                                                        `json:"UpdateTimestamp,omitempty" xml:"UpdateTimestamp,omitempty"`
	VpcId           *string                                                                       `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	VpcName         *string                                                                       `json:"VpcName,omitempty" xml:"VpcName,omitempty"`
	VpcRegionId     *string                                                                       `json:"VpcRegionId,omitempty" xml:"VpcRegionId,omitempty"`
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetEndpointType() *string {
	return s.EndpointType
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetId() *string {
	return s.Id
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetIpConfigs() *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs {
	return s.IpConfigs
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetName() *string {
	return s.Name
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetSpecVersion() *string {
	return s.SpecVersion
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetStatus() *string {
	return s.Status
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetUpdateTimestamp() *int64 {
	return s.UpdateTimestamp
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetVpcName() *string {
	return s.VpcName
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) GetVpcRegionId() *string {
	return s.VpcRegionId
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetCreateTime(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.CreateTime = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetCreateTimestamp(v int64) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.CreateTimestamp = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetEndpointType(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.EndpointType = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetId(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.Id = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetIpConfigs(v *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.IpConfigs = v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetName(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.Name = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetSecurityGroupId(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.SecurityGroupId = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetSpecVersion(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.SpecVersion = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetStatus(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.Status = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetUpdateTime(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.UpdateTime = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetUpdateTimestamp(v int64) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.UpdateTimestamp = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetVpcId(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.VpcId = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetVpcName(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.VpcName = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) SetVpcRegionId(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint {
	s.VpcRegionId = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpoint) Validate() error {
	if s.IpConfigs != nil {
		if err := s.IpConfigs.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs struct {
	IpConfig []*DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig `json:"IpConfig,omitempty" xml:"IpConfig,omitempty" type:"Repeated"`
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs) GetIpConfig() []*DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig {
	return s.IpConfig
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs) SetIpConfig(v []*DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs {
	s.IpConfig = v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigs) Validate() error {
	if s.IpConfig != nil {
		for _, item := range s.IpConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig struct {
	AzId      *string `json:"AzId,omitempty" xml:"AzId,omitempty"`
	CidrBlock *string `json:"CidrBlock,omitempty" xml:"CidrBlock,omitempty"`
	Ip        *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) GetAzId() *string {
	return s.AzId
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) GetCidrBlock() *string {
	return s.CidrBlock
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) GetIp() *string {
	return s.Ip
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) SetAzId(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig {
	s.AzId = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) SetCidrBlock(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig {
	s.CidrBlock = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) SetIp(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig {
	s.Ip = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) SetVSwitchId(v string) *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig {
	s.VSwitchId = &v
	return s
}

func (s *DescribeInboundEndpointsResponseBodyInboundEndpointsInboundEndpointIpConfigsIpConfig) Validate() error {
	return dara.Validate(s)
}
