// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMonitorGroupInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *DeleteMonitorGroupInstancesRequest
	GetCategory() *string
	SetClientToken(v string) *DeleteMonitorGroupInstancesRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteMonitorGroupInstancesRequest
	GetDryRun() *bool
	SetGroupId(v int64) *DeleteMonitorGroupInstancesRequest
	GetGroupId() *int64
	SetInstanceIdList(v string) *DeleteMonitorGroupInstancesRequest
	GetInstanceIdList() *string
	SetRegionId(v string) *DeleteMonitorGroupInstancesRequest
	GetRegionId() *string
}

type DeleteMonitorGroupInstancesRequest struct {
	// The abbreviation of the Alibaba Cloud service name.
	//
	// > For more information about how to obtain the abbreviation of the Alibaba Cloud service name, see the `metricCategory` field in the `Labels` response parameter of the [DescribeProjectMeta](https://help.aliyun.com/document_detail/114916.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// ecs
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// example:
	//
	// 6868E9A1-56E6-5FD7-9684-E2963BBAFB5F
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: sends a check request without deleting the VPN connection. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the check, the corresponding error is returned. If the request passes the check, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the check, the VPN connection is deleted.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the application group.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The instances to delete. Separate multiple instance IDs with commas (,). You can delete up to 20 instances at a time.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-a2d5q7pm3f912****,i-a2d5q7pm3f222****
	InstanceIdList *string `json:"InstanceIdList,omitempty" xml:"InstanceIdList,omitempty"`
	RegionId       *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DeleteMonitorGroupInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMonitorGroupInstancesRequest) GoString() string {
	return s.String()
}

func (s *DeleteMonitorGroupInstancesRequest) GetCategory() *string {
	return s.Category
}

func (s *DeleteMonitorGroupInstancesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteMonitorGroupInstancesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteMonitorGroupInstancesRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *DeleteMonitorGroupInstancesRequest) GetInstanceIdList() *string {
	return s.InstanceIdList
}

func (s *DeleteMonitorGroupInstancesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteMonitorGroupInstancesRequest) SetCategory(v string) *DeleteMonitorGroupInstancesRequest {
	s.Category = &v
	return s
}

func (s *DeleteMonitorGroupInstancesRequest) SetClientToken(v string) *DeleteMonitorGroupInstancesRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteMonitorGroupInstancesRequest) SetDryRun(v bool) *DeleteMonitorGroupInstancesRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteMonitorGroupInstancesRequest) SetGroupId(v int64) *DeleteMonitorGroupInstancesRequest {
	s.GroupId = &v
	return s
}

func (s *DeleteMonitorGroupInstancesRequest) SetInstanceIdList(v string) *DeleteMonitorGroupInstancesRequest {
	s.InstanceIdList = &v
	return s
}

func (s *DeleteMonitorGroupInstancesRequest) SetRegionId(v string) *DeleteMonitorGroupInstancesRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteMonitorGroupInstancesRequest) Validate() error {
	return dara.Validate(s)
}
