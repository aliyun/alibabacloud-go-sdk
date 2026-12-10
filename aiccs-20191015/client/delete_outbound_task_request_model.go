// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteOutboundTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DeleteOutboundTaskRequest
	GetInstanceId() *string
	SetOutboundTaskId(v int64) *DeleteOutboundTaskRequest
	GetOutboundTaskId() *int64
}

type DeleteOutboundTaskRequest struct {
	// Instance ID of the Artificial Intelligence Cloud Call Service (AICCS) instance. You can obtain instance ID from the AICCS console.
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the outbound task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 120001
	OutboundTaskId *int64 `json:"OutboundTaskId,omitempty" xml:"OutboundTaskId,omitempty"`
}

func (s DeleteOutboundTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteOutboundTaskRequest) GoString() string {
	return s.String()
}

func (s *DeleteOutboundTaskRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DeleteOutboundTaskRequest) GetOutboundTaskId() *int64 {
	return s.OutboundTaskId
}

func (s *DeleteOutboundTaskRequest) SetInstanceId(v string) *DeleteOutboundTaskRequest {
	s.InstanceId = &v
	return s
}

func (s *DeleteOutboundTaskRequest) SetOutboundTaskId(v int64) *DeleteOutboundTaskRequest {
	s.OutboundTaskId = &v
	return s
}

func (s *DeleteOutboundTaskRequest) Validate() error {
	return dara.Validate(s)
}
