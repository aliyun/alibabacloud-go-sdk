// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTerminalGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteTerminalGroupResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *DeleteTerminalGroupResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteTerminalGroupResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteTerminalGroupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteTerminalGroupResponseBody
	GetSuccess() *bool
}

type DeleteTerminalGroupResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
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
	// The ID of the request, which is used to locate the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteTerminalGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteTerminalGroupResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteTerminalGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteTerminalGroupResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteTerminalGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteTerminalGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteTerminalGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteTerminalGroupResponseBody) SetCode(v string) *DeleteTerminalGroupResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteTerminalGroupResponseBody) SetHttpStatusCode(v int32) *DeleteTerminalGroupResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteTerminalGroupResponseBody) SetMessage(v string) *DeleteTerminalGroupResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteTerminalGroupResponseBody) SetRequestId(v string) *DeleteTerminalGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteTerminalGroupResponseBody) SetSuccess(v bool) *DeleteTerminalGroupResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteTerminalGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
