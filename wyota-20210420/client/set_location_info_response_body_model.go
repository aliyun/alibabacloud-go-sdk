// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLocationInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SetLocationInfoResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *SetLocationInfoResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SetLocationInfoResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetLocationInfoResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SetLocationInfoResponseBody
	GetSuccess() *bool
}

type SetLocationInfoResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can troubleshoot the issue based on this code and the error message.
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
	// The ID of the request, which is used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values: true: The call was successful. false: The call failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SetLocationInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetLocationInfoResponseBody) GoString() string {
	return s.String()
}

func (s *SetLocationInfoResponseBody) GetCode() *string {
	return s.Code
}

func (s *SetLocationInfoResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SetLocationInfoResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetLocationInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetLocationInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetLocationInfoResponseBody) SetCode(v string) *SetLocationInfoResponseBody {
	s.Code = &v
	return s
}

func (s *SetLocationInfoResponseBody) SetHttpStatusCode(v int32) *SetLocationInfoResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SetLocationInfoResponseBody) SetMessage(v string) *SetLocationInfoResponseBody {
	s.Message = &v
	return s
}

func (s *SetLocationInfoResponseBody) SetRequestId(v string) *SetLocationInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetLocationInfoResponseBody) SetSuccess(v bool) *SetLocationInfoResponseBody {
	s.Success = &v
	return s
}

func (s *SetLocationInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
