// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteAgentSessionResponseBody
	GetCode() *string
	SetDeleted(v bool) *DeleteAgentSessionResponseBody
	GetDeleted() *bool
	SetDetail(v map[string]interface{}) *DeleteAgentSessionResponseBody
	GetDetail() map[string]interface{}
	SetEnv(v string) *DeleteAgentSessionResponseBody
	GetEnv() *string
	SetMessage(v string) *DeleteAgentSessionResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteAgentSessionResponseBody
	GetRequestId() *string
	SetSessionId(v string) *DeleteAgentSessionResponseBody
	GetSessionId() *string
}

type DeleteAgentSessionResponseBody struct {
	// The POP response code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Indicates whether the CodeAgent sandbox session was successfully deleted.
	//
	// example:
	//
	// true
	Deleted *bool `json:"deleted,omitempty" xml:"deleted,omitempty"`
	// The details of the deletion result returned by CodeAgent.
	//
	// example:
	//
	// {"success":true,"message":"Session exampleSessionId was deleted (state=Conv Idle, sandbox=sandbox-example)"}
	Detail map[string]interface{} `json:"detail,omitempty" xml:"detail,omitempty"`
	// The identifier of the CodeAgent environment where the delete operation was actually performed.
	//
	// example:
	//
	// prod
	Env *string `json:"env,omitempty" xml:"env,omitempty"`
	// The response message. The value is success if the request is successful, or an error description if the request fails.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID, used for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the session for which the delete operation was performed.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
}

func (s DeleteAgentSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentSessionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAgentSessionResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteAgentSessionResponseBody) GetDeleted() *bool {
	return s.Deleted
}

func (s *DeleteAgentSessionResponseBody) GetDetail() map[string]interface{} {
	return s.Detail
}

func (s *DeleteAgentSessionResponseBody) GetEnv() *string {
	return s.Env
}

func (s *DeleteAgentSessionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteAgentSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAgentSessionResponseBody) GetSessionId() *string {
	return s.SessionId
}

func (s *DeleteAgentSessionResponseBody) SetCode(v string) *DeleteAgentSessionResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteAgentSessionResponseBody) SetDeleted(v bool) *DeleteAgentSessionResponseBody {
	s.Deleted = &v
	return s
}

func (s *DeleteAgentSessionResponseBody) SetDetail(v map[string]interface{}) *DeleteAgentSessionResponseBody {
	s.Detail = v
	return s
}

func (s *DeleteAgentSessionResponseBody) SetEnv(v string) *DeleteAgentSessionResponseBody {
	s.Env = &v
	return s
}

func (s *DeleteAgentSessionResponseBody) SetMessage(v string) *DeleteAgentSessionResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteAgentSessionResponseBody) SetRequestId(v string) *DeleteAgentSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAgentSessionResponseBody) SetSessionId(v string) *DeleteAgentSessionResponseBody {
	s.SessionId = &v
	return s
}

func (s *DeleteAgentSessionResponseBody) Validate() error {
	return dara.Validate(s)
}
