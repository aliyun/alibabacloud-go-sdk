// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTerminateHybridInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *TerminateHybridInstanceRequest
	GetInstanceId() *string
	SetRegion(v string) *TerminateHybridInstanceRequest
	GetRegion() *string
}

type TerminateHybridInstanceRequest struct {
	// The instance ID of the primary order.
	//
	// This parameter is required.
	//
	// example:
	//
	// f-cn-xxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the region where the instance resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
}

func (s TerminateHybridInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s TerminateHybridInstanceRequest) GoString() string {
	return s.String()
}

func (s *TerminateHybridInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *TerminateHybridInstanceRequest) GetRegion() *string {
	return s.Region
}

func (s *TerminateHybridInstanceRequest) SetInstanceId(v string) *TerminateHybridInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *TerminateHybridInstanceRequest) SetRegion(v string) *TerminateHybridInstanceRequest {
	s.Region = &v
	return s
}

func (s *TerminateHybridInstanceRequest) Validate() error {
	return dara.Validate(s)
}
