// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetachResourceFromVpcEndpointServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DetachResourceFromVpcEndpointServiceRequest
	GetClientToken() *string
	SetDryRun(v bool) *DetachResourceFromVpcEndpointServiceRequest
	GetDryRun() *bool
	SetRegionId(v string) *DetachResourceFromVpcEndpointServiceRequest
	GetRegionId() *string
	SetResourceId(v string) *DetachResourceFromVpcEndpointServiceRequest
	GetResourceId() *string
	SetResourceType(v string) *DetachResourceFromVpcEndpointServiceRequest
	GetResourceType() *string
	SetServiceId(v string) *DetachResourceFromVpcEndpointServiceRequest
	GetServiceId() *string
	SetZoneId(v string) *DetachResourceFromVpcEndpointServiceRequest
	GetZoneId() *string
}

type DetachResourceFromVpcEndpointServiceRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the token, but you must make sure that the token is unique among different requests. **ClientToken*	- supports only ASCII characters.
	//
	// example:
	//
	// 0c593ea1-3bea-11e9-b96b-88e9fe637760
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run without removing the service resource. The system checks the required parameters, request syntax, and business restrictions. If the check fails, the corresponding error is returned. If the check succeeds, the error code `DryRunOperation` is returned.
	//
	// - **false*	- (default): performs a dry run and sends the request. If the check succeeds, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The region ID of the endpoint service from which you want to remove a service resource. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/120468.html) operation to query the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The service resource ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// lb-hp32z1wp5peaoox2q****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The type of the service resource. Valid values:
	//
	// - **slb**: Classic Load Balancer (CLB).
	//
	// - **alb**: Application Load Balancer (ALB).
	//
	// - **nlb**: Network Load Balancer (NLB).
	//
	// - **gwlb**: Gateway Load Balancer (GWLB).
	//
	// example:
	//
	// slb
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The ID of the endpoint service from which you want to remove a service resource.
	//
	// This parameter is required.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
	// The zone of the endpoint service from which you want to remove a service resource. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/120468.html) operation to query the region ID. ZoneId is required when the service resource type is ALB, NLB, or GWLB.
	//
	// example:
	//
	// cn-hangzhou-c
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DetachResourceFromVpcEndpointServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s DetachResourceFromVpcEndpointServiceRequest) GoString() string {
	return s.String()
}

func (s *DetachResourceFromVpcEndpointServiceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DetachResourceFromVpcEndpointServiceRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DetachResourceFromVpcEndpointServiceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DetachResourceFromVpcEndpointServiceRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *DetachResourceFromVpcEndpointServiceRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *DetachResourceFromVpcEndpointServiceRequest) GetServiceId() *string {
	return s.ServiceId
}

func (s *DetachResourceFromVpcEndpointServiceRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DetachResourceFromVpcEndpointServiceRequest) SetClientToken(v string) *DetachResourceFromVpcEndpointServiceRequest {
	s.ClientToken = &v
	return s
}

func (s *DetachResourceFromVpcEndpointServiceRequest) SetDryRun(v bool) *DetachResourceFromVpcEndpointServiceRequest {
	s.DryRun = &v
	return s
}

func (s *DetachResourceFromVpcEndpointServiceRequest) SetRegionId(v string) *DetachResourceFromVpcEndpointServiceRequest {
	s.RegionId = &v
	return s
}

func (s *DetachResourceFromVpcEndpointServiceRequest) SetResourceId(v string) *DetachResourceFromVpcEndpointServiceRequest {
	s.ResourceId = &v
	return s
}

func (s *DetachResourceFromVpcEndpointServiceRequest) SetResourceType(v string) *DetachResourceFromVpcEndpointServiceRequest {
	s.ResourceType = &v
	return s
}

func (s *DetachResourceFromVpcEndpointServiceRequest) SetServiceId(v string) *DetachResourceFromVpcEndpointServiceRequest {
	s.ServiceId = &v
	return s
}

func (s *DetachResourceFromVpcEndpointServiceRequest) SetZoneId(v string) *DetachResourceFromVpcEndpointServiceRequest {
	s.ZoneId = &v
	return s
}

func (s *DetachResourceFromVpcEndpointServiceRequest) Validate() error {
	return dara.Validate(s)
}
