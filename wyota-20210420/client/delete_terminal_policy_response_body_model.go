// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTerminalPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteTerminalPolicyResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *DeleteTerminalPolicyResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteTerminalPolicyResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteTerminalPolicyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteTerminalPolicyResponseBody
	GetSuccess() *bool
}

type DeleteTerminalPolicyResponseBody struct {
	// The status code that indicates the processing result. If the call fails, you can troubleshoot the issue based on this code and the error message.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID, which is used to identify the request.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteTerminalPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteTerminalPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteTerminalPolicyResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteTerminalPolicyResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteTerminalPolicyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteTerminalPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteTerminalPolicyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteTerminalPolicyResponseBody) SetCode(v string) *DeleteTerminalPolicyResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteTerminalPolicyResponseBody) SetHttpStatusCode(v int32) *DeleteTerminalPolicyResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteTerminalPolicyResponseBody) SetMessage(v string) *DeleteTerminalPolicyResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteTerminalPolicyResponseBody) SetRequestId(v string) *DeleteTerminalPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteTerminalPolicyResponseBody) SetSuccess(v bool) *DeleteTerminalPolicyResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteTerminalPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
