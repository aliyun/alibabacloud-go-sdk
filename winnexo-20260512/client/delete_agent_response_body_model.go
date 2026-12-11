// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *DeleteAgentResponseBody
	GetAgentId() *string
	SetCode(v string) *DeleteAgentResponseBody
	GetCode() *string
	SetDeleted(v bool) *DeleteAgentResponseBody
	GetDeleted() *bool
	SetMessage(v string) *DeleteAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteAgentResponseBody
	GetRequestId() *string
}

type DeleteAgentResponseBody struct {
	// The digital employee ID. Use a decimal string.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The business execution status code. The value is 200 if the operation is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Indicates whether the digital employee and the exclusive associations are deleted.
	//
	// example:
	//
	// true
	Deleted *bool `json:"deleted,omitempty" xml:"deleted,omitempty"`
	// The business result description. It contains error details if the operation fails.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The tracking ID of the request.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAgentResponseBody) GetAgentId() *string {
	return s.AgentId
}

func (s *DeleteAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteAgentResponseBody) GetDeleted() *bool {
	return s.Deleted
}

func (s *DeleteAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAgentResponseBody) SetAgentId(v string) *DeleteAgentResponseBody {
	s.AgentId = &v
	return s
}

func (s *DeleteAgentResponseBody) SetCode(v string) *DeleteAgentResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteAgentResponseBody) SetDeleted(v bool) *DeleteAgentResponseBody {
	s.Deleted = &v
	return s
}

func (s *DeleteAgentResponseBody) SetMessage(v string) *DeleteAgentResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteAgentResponseBody) SetRequestId(v string) *DeleteAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAgentResponseBody) Validate() error {
	return dara.Validate(s)
}
