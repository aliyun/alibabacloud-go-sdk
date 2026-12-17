// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceFeedbackResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *IntelligenceFeedbackResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *IntelligenceFeedbackResponseBody
	GetCode() *string
	SetData(v bool) *IntelligenceFeedbackResponseBody
	GetData() *bool
	SetHttpStatusCode(v int32) *IntelligenceFeedbackResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *IntelligenceFeedbackResponseBody
	GetMessage() *string
	SetMsg(v string) *IntelligenceFeedbackResponseBody
	GetMsg() *string
	SetRequestId(v string) *IntelligenceFeedbackResponseBody
	GetRequestId() *string
}

type IntelligenceFeedbackResponseBody struct {
	// The access denial details returned when the RAM user lacks the required permissions.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The result code.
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
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	Msg     *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A1FBD7-3A63-5572-80F4-16B2DDC89E8E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s IntelligenceFeedbackResponseBody) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceFeedbackResponseBody) GoString() string {
	return s.String()
}

func (s *IntelligenceFeedbackResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *IntelligenceFeedbackResponseBody) GetCode() *string {
	return s.Code
}

func (s *IntelligenceFeedbackResponseBody) GetData() *bool {
	return s.Data
}

func (s *IntelligenceFeedbackResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *IntelligenceFeedbackResponseBody) GetMessage() *string {
	return s.Message
}

func (s *IntelligenceFeedbackResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *IntelligenceFeedbackResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *IntelligenceFeedbackResponseBody) SetAccessDeniedDetail(v string) *IntelligenceFeedbackResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *IntelligenceFeedbackResponseBody) SetCode(v string) *IntelligenceFeedbackResponseBody {
	s.Code = &v
	return s
}

func (s *IntelligenceFeedbackResponseBody) SetData(v bool) *IntelligenceFeedbackResponseBody {
	s.Data = &v
	return s
}

func (s *IntelligenceFeedbackResponseBody) SetHttpStatusCode(v int32) *IntelligenceFeedbackResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *IntelligenceFeedbackResponseBody) SetMessage(v string) *IntelligenceFeedbackResponseBody {
	s.Message = &v
	return s
}

func (s *IntelligenceFeedbackResponseBody) SetMsg(v string) *IntelligenceFeedbackResponseBody {
	s.Msg = &v
	return s
}

func (s *IntelligenceFeedbackResponseBody) SetRequestId(v string) *IntelligenceFeedbackResponseBody {
	s.RequestId = &v
	return s
}

func (s *IntelligenceFeedbackResponseBody) Validate() error {
	return dara.Validate(s)
}
