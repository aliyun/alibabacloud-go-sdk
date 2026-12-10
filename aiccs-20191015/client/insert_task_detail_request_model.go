// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInsertTaskDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallInfos(v string) *InsertTaskDetailRequest
	GetCallInfos() *string
	SetInstanceId(v string) *InsertTaskDetailRequest
	GetInstanceId() *string
	SetOutboundTaskId(v int64) *InsertTaskDetailRequest
	GetOutboundTaskId() *int64
}

type InsertTaskDetailRequest struct {
	// The outbound call information.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"dnis":"1","memberId":1133,"memberName":"Test member","priority":10}]
	CallInfos *string `json:"CallInfos,omitempty" xml:"CallInfos,omitempty"`
	// Instance ID of the AICCS instance. You can obtain instance ID from the Artificial Intelligence Cloud Call Service console.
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

func (s InsertTaskDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s InsertTaskDetailRequest) GoString() string {
	return s.String()
}

func (s *InsertTaskDetailRequest) GetCallInfos() *string {
	return s.CallInfos
}

func (s *InsertTaskDetailRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *InsertTaskDetailRequest) GetOutboundTaskId() *int64 {
	return s.OutboundTaskId
}

func (s *InsertTaskDetailRequest) SetCallInfos(v string) *InsertTaskDetailRequest {
	s.CallInfos = &v
	return s
}

func (s *InsertTaskDetailRequest) SetInstanceId(v string) *InsertTaskDetailRequest {
	s.InstanceId = &v
	return s
}

func (s *InsertTaskDetailRequest) SetOutboundTaskId(v int64) *InsertTaskDetailRequest {
	s.OutboundTaskId = &v
	return s
}

func (s *InsertTaskDetailRequest) Validate() error {
	return dara.Validate(s)
}
