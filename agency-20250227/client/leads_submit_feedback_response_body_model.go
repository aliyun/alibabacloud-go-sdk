// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsSubmitFeedbackResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *LeadsSubmitFeedbackResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *LeadsSubmitFeedbackResponseBody
	GetCode() *string
	SetData(v bool) *LeadsSubmitFeedbackResponseBody
	GetData() *bool
	SetHttpStatusCode(v int32) *LeadsSubmitFeedbackResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *LeadsSubmitFeedbackResponseBody
	GetMessage() *string
	SetMsg(v string) *LeadsSubmitFeedbackResponseBody
	GetMsg() *string
	SetRequestId(v string) *LeadsSubmitFeedbackResponseBody
	GetRequestId() *string
}

type LeadsSubmitFeedbackResponseBody struct {
	// The access denied details returned when the RAM user lacks permissions.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// true
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	Msg     *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A1EC72-C4C6-5165-9934-332723462653
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s LeadsSubmitFeedbackResponseBody) String() string {
	return dara.Prettify(s)
}

func (s LeadsSubmitFeedbackResponseBody) GoString() string {
	return s.String()
}

func (s *LeadsSubmitFeedbackResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LeadsSubmitFeedbackResponseBody) GetCode() *string {
	return s.Code
}

func (s *LeadsSubmitFeedbackResponseBody) GetData() *bool {
	return s.Data
}

func (s *LeadsSubmitFeedbackResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *LeadsSubmitFeedbackResponseBody) GetMessage() *string {
	return s.Message
}

func (s *LeadsSubmitFeedbackResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *LeadsSubmitFeedbackResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *LeadsSubmitFeedbackResponseBody) SetAccessDeniedDetail(v string) *LeadsSubmitFeedbackResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LeadsSubmitFeedbackResponseBody) SetCode(v string) *LeadsSubmitFeedbackResponseBody {
	s.Code = &v
	return s
}

func (s *LeadsSubmitFeedbackResponseBody) SetData(v bool) *LeadsSubmitFeedbackResponseBody {
	s.Data = &v
	return s
}

func (s *LeadsSubmitFeedbackResponseBody) SetHttpStatusCode(v int32) *LeadsSubmitFeedbackResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *LeadsSubmitFeedbackResponseBody) SetMessage(v string) *LeadsSubmitFeedbackResponseBody {
	s.Message = &v
	return s
}

func (s *LeadsSubmitFeedbackResponseBody) SetMsg(v string) *LeadsSubmitFeedbackResponseBody {
	s.Msg = &v
	return s
}

func (s *LeadsSubmitFeedbackResponseBody) SetRequestId(v string) *LeadsSubmitFeedbackResponseBody {
	s.RequestId = &v
	return s
}

func (s *LeadsSubmitFeedbackResponseBody) Validate() error {
	return dara.Validate(s)
}
