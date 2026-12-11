// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *UpdateAgentResponseBody
	GetAgentId() *string
	SetCode(v string) *UpdateAgentResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateAgentResponseBody
	GetRequestId() *string
	SetUpdated(v bool) *UpdateAgentResponseBody
	GetUpdated() *bool
}

type UpdateAgentResponseBody struct {
	// The ID of the digital employee. Use a decimal string.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The business execution status code. The value is 200 when the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result description.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the digital employee configuration has been saved.
	//
	// example:
	//
	// true
	Updated *bool `json:"updated,omitempty" xml:"updated,omitempty"`
}

func (s UpdateAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAgentResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAgentResponseBody) GetAgentId() *string {
	return s.AgentId
}

func (s *UpdateAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAgentResponseBody) GetUpdated() *bool {
	return s.Updated
}

func (s *UpdateAgentResponseBody) SetAgentId(v string) *UpdateAgentResponseBody {
	s.AgentId = &v
	return s
}

func (s *UpdateAgentResponseBody) SetCode(v string) *UpdateAgentResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateAgentResponseBody) SetMessage(v string) *UpdateAgentResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateAgentResponseBody) SetRequestId(v string) *UpdateAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAgentResponseBody) SetUpdated(v bool) *UpdateAgentResponseBody {
	s.Updated = &v
	return s
}

func (s *UpdateAgentResponseBody) Validate() error {
	return dara.Validate(s)
}
