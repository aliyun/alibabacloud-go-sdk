// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceMetadataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *ModifyInstanceMetadataRequest
	GetInstanceId() *string
	SetInstanceName(v string) *ModifyInstanceMetadataRequest
	GetInstanceName() *string
	SetRegionId(v string) *ModifyInstanceMetadataRequest
	GetRegionId() *string
}

type ModifyInstanceMetadataRequest struct {
	// The workspace ID.
	//
	// example:
	//
	// f-cn-wwo36qj****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The new name of the workspace.
	//
	// example:
	//
	// flink-demo-workspace
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The region ID of the workspace.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyInstanceMetadataRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceMetadataRequest) GoString() string {
	return s.String()
}

func (s *ModifyInstanceMetadataRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyInstanceMetadataRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ModifyInstanceMetadataRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyInstanceMetadataRequest) SetInstanceId(v string) *ModifyInstanceMetadataRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyInstanceMetadataRequest) SetInstanceName(v string) *ModifyInstanceMetadataRequest {
	s.InstanceName = &v
	return s
}

func (s *ModifyInstanceMetadataRequest) SetRegionId(v string) *ModifyInstanceMetadataRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyInstanceMetadataRequest) Validate() error {
	return dara.Validate(s)
}
