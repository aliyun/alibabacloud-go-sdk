// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloseFeedbackIssueResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CloseFeedbackIssueResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *CloseFeedbackIssueResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CloseFeedbackIssueResponseBody
	GetMessage() *string
	SetRequestId(v string) *CloseFeedbackIssueResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CloseFeedbackIssueResponseBody
	GetSuccess() *bool
}

type CloseFeedbackIssueResponseBody struct {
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

func (s CloseFeedbackIssueResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CloseFeedbackIssueResponseBody) GoString() string {
	return s.String()
}

func (s *CloseFeedbackIssueResponseBody) GetCode() *string {
	return s.Code
}

func (s *CloseFeedbackIssueResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CloseFeedbackIssueResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CloseFeedbackIssueResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CloseFeedbackIssueResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CloseFeedbackIssueResponseBody) SetCode(v string) *CloseFeedbackIssueResponseBody {
	s.Code = &v
	return s
}

func (s *CloseFeedbackIssueResponseBody) SetHttpStatusCode(v int32) *CloseFeedbackIssueResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CloseFeedbackIssueResponseBody) SetMessage(v string) *CloseFeedbackIssueResponseBody {
	s.Message = &v
	return s
}

func (s *CloseFeedbackIssueResponseBody) SetRequestId(v string) *CloseFeedbackIssueResponseBody {
	s.RequestId = &v
	return s
}

func (s *CloseFeedbackIssueResponseBody) SetSuccess(v bool) *CloseFeedbackIssueResponseBody {
	s.Success = &v
	return s
}

func (s *CloseFeedbackIssueResponseBody) Validate() error {
	return dara.Validate(s)
}
