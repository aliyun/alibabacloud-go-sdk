// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentByIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v int64) *GetAgentByIdRequest
	GetAgentId() *int64
	SetInstanceId(v string) *GetAgentByIdRequest
	GetInstanceId() *string
}

type GetAgentByIdRequest struct {
	// The ID of the agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	AgentId *int64 `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// Instance ID of the AICCS instance. You can obtain instance ID from the Artificial Intelligence Cloud Call Service console.
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre-cn-***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s GetAgentByIdRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentByIdRequest) GoString() string {
	return s.String()
}

func (s *GetAgentByIdRequest) GetAgentId() *int64 {
	return s.AgentId
}

func (s *GetAgentByIdRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetAgentByIdRequest) SetAgentId(v int64) *GetAgentByIdRequest {
	s.AgentId = &v
	return s
}

func (s *GetAgentByIdRequest) SetInstanceId(v string) *GetAgentByIdRequest {
	s.InstanceId = &v
	return s
}

func (s *GetAgentByIdRequest) Validate() error {
	return dara.Validate(s)
}
