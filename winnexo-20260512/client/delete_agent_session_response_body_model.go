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
	// 业务状态码；成功为 200，失败时为对应错误码
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 是否删除成功
	//
	// example:
	//
	// true
	Deleted *bool `json:"deleted,omitempty" xml:"deleted,omitempty"`
	// CodeAgent 返回的删除结果详情；无详情时为空
	//
	// example:
	//
	// {"success":true,"message":"Session exampleSessionId was deleted (state=Conv Idle, sandbox=sandbox-example)"}
	Detail map[string]interface{} `json:"detail,omitempty" xml:"detail,omitempty"`
	// 实际执行删除的 CodeAgent 环境标识
	//
	// example:
	//
	// prod
	Env *string `json:"env,omitempty" xml:"env,omitempty"`
	// 错误描述；成功时为空字符串
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// 请求追踪 ID，用于定位本次调用
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 已执行删除的 CodeAgent Session ID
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
