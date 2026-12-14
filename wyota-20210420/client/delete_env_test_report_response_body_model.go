// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEnvTestReportResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteEnvTestReportResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *DeleteEnvTestReportResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteEnvTestReportResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteEnvTestReportResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteEnvTestReportResponseBody
	GetSuccess() *bool
}

type DeleteEnvTestReportResponseBody struct {
	// The status code that indicates the business processing result. You can use this code along with the error message to troubleshoot failures.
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
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteEnvTestReportResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteEnvTestReportResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteEnvTestReportResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteEnvTestReportResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteEnvTestReportResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteEnvTestReportResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteEnvTestReportResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteEnvTestReportResponseBody) SetCode(v string) *DeleteEnvTestReportResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteEnvTestReportResponseBody) SetHttpStatusCode(v int32) *DeleteEnvTestReportResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteEnvTestReportResponseBody) SetMessage(v string) *DeleteEnvTestReportResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteEnvTestReportResponseBody) SetRequestId(v string) *DeleteEnvTestReportResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteEnvTestReportResponseBody) SetSuccess(v bool) *DeleteEnvTestReportResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteEnvTestReportResponseBody) Validate() error {
	return dara.Validate(s)
}
