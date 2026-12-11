// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *CreateAgentResponseBody
	GetAgentId() *string
	SetCode(v string) *CreateAgentResponseBody
	GetCode() *string
	SetMessage(v string) *CreateAgentResponseBody
	GetMessage() *string
	SetOperatingObjectName(v string) *CreateAgentResponseBody
	GetOperatingObjectName() *string
	SetRequestId(v string) *CreateAgentResponseBody
	GetRequestId() *string
}

type CreateAgentResponseBody struct {
	// The ID of the digital employee, represented as a decimal string.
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
	// The description of the business result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The technical name of the digital employee.
	//
	// example:
	//
	// sales_assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAgentResponseBody) GetAgentId() *string {
	return s.AgentId
}

func (s *CreateAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAgentResponseBody) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreateAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAgentResponseBody) SetAgentId(v string) *CreateAgentResponseBody {
	s.AgentId = &v
	return s
}

func (s *CreateAgentResponseBody) SetCode(v string) *CreateAgentResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAgentResponseBody) SetMessage(v string) *CreateAgentResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAgentResponseBody) SetOperatingObjectName(v string) *CreateAgentResponseBody {
	s.OperatingObjectName = &v
	return s
}

func (s *CreateAgentResponseBody) SetRequestId(v string) *CreateAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAgentResponseBody) Validate() error {
	return dara.Validate(s)
}
