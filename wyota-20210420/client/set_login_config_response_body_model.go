// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLoginConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SetLoginConfigResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *SetLoginConfigResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SetLoginConfigResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetLoginConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SetLoginConfigResponseBody
	GetSuccess() *bool
}

type SetLoginConfigResponseBody struct {
	// The status code that indicates the processing result. If the call fails, you can use this code and the error message for troubleshooting.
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
	// The request ID, which is used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SetLoginConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetLoginConfigResponseBody) GoString() string {
	return s.String()
}

func (s *SetLoginConfigResponseBody) GetCode() *string {
	return s.Code
}

func (s *SetLoginConfigResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SetLoginConfigResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetLoginConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetLoginConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetLoginConfigResponseBody) SetCode(v string) *SetLoginConfigResponseBody {
	s.Code = &v
	return s
}

func (s *SetLoginConfigResponseBody) SetHttpStatusCode(v int32) *SetLoginConfigResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SetLoginConfigResponseBody) SetMessage(v string) *SetLoginConfigResponseBody {
	s.Message = &v
	return s
}

func (s *SetLoginConfigResponseBody) SetRequestId(v string) *SetLoginConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetLoginConfigResponseBody) SetSuccess(v bool) *SetLoginConfigResponseBody {
	s.Success = &v
	return s
}

func (s *SetLoginConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
