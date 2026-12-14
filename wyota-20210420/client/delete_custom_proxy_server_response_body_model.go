// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomProxyServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteCustomProxyServerResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *DeleteCustomProxyServerResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteCustomProxyServerResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteCustomProxyServerResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteCustomProxyServerResponseBody
	GetSuccess() *bool
}

type DeleteCustomProxyServerResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code and the error message to troubleshoot the issue.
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
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteCustomProxyServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomProxyServerResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteCustomProxyServerResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteCustomProxyServerResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteCustomProxyServerResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteCustomProxyServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteCustomProxyServerResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteCustomProxyServerResponseBody) SetCode(v string) *DeleteCustomProxyServerResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteCustomProxyServerResponseBody) SetHttpStatusCode(v int32) *DeleteCustomProxyServerResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteCustomProxyServerResponseBody) SetMessage(v string) *DeleteCustomProxyServerResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteCustomProxyServerResponseBody) SetRequestId(v string) *DeleteCustomProxyServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteCustomProxyServerResponseBody) SetSuccess(v bool) *DeleteCustomProxyServerResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteCustomProxyServerResponseBody) Validate() error {
	return dara.Validate(s)
}
