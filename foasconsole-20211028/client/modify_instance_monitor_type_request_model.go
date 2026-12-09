// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceMonitorTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *ModifyInstanceMonitorTypeRequest
	GetInstanceId() *string
	SetMonitorType(v string) *ModifyInstanceMonitorTypeRequest
	GetMonitorType() *string
	SetRegionId(v string) *ModifyInstanceMonitorTypeRequest
	GetRegionId() *string
	SetUid(v string) *ModifyInstanceMonitorTypeRequest
	GetUid() *string
}

type ModifyInstanceMonitorTypeRequest struct {
	// The workspace ID.
	//
	// example:
	//
	// f-cn-wwo36qj****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The monitoring and alerting feature type.
	//
	// example:
	//
	// ARMS
	MonitorType *string `json:"MonitorType,omitempty" xml:"MonitorType,omitempty"`
	// The region ID of the workspace.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The Alibaba Cloud account ID.
	//
	// example:
	//
	// 123456789012****
	Uid *string `json:"Uid,omitempty" xml:"Uid,omitempty"`
}

func (s ModifyInstanceMonitorTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceMonitorTypeRequest) GoString() string {
	return s.String()
}

func (s *ModifyInstanceMonitorTypeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyInstanceMonitorTypeRequest) GetMonitorType() *string {
	return s.MonitorType
}

func (s *ModifyInstanceMonitorTypeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyInstanceMonitorTypeRequest) GetUid() *string {
	return s.Uid
}

func (s *ModifyInstanceMonitorTypeRequest) SetInstanceId(v string) *ModifyInstanceMonitorTypeRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyInstanceMonitorTypeRequest) SetMonitorType(v string) *ModifyInstanceMonitorTypeRequest {
	s.MonitorType = &v
	return s
}

func (s *ModifyInstanceMonitorTypeRequest) SetRegionId(v string) *ModifyInstanceMonitorTypeRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyInstanceMonitorTypeRequest) SetUid(v string) *ModifyInstanceMonitorTypeRequest {
	s.Uid = &v
	return s
}

func (s *ModifyInstanceMonitorTypeRequest) Validate() error {
	return dara.Validate(s)
}
