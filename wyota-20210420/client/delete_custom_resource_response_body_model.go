// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteCustomResourceResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *DeleteCustomResourceResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteCustomResourceResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteCustomResourceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteCustomResourceResponseBody
	GetSuccess() *bool
}

type DeleteCustomResourceResponseBody struct {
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
	// The request ID used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteCustomResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomResourceResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteCustomResourceResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteCustomResourceResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteCustomResourceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteCustomResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteCustomResourceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteCustomResourceResponseBody) SetCode(v string) *DeleteCustomResourceResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteCustomResourceResponseBody) SetHttpStatusCode(v int32) *DeleteCustomResourceResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteCustomResourceResponseBody) SetMessage(v string) *DeleteCustomResourceResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteCustomResourceResponseBody) SetRequestId(v string) *DeleteCustomResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteCustomResourceResponseBody) SetSuccess(v bool) *DeleteCustomResourceResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteCustomResourceResponseBody) Validate() error {
	return dara.Validate(s)
}
