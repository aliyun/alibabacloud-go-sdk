// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySmsSignResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *QuerySmsSignResponseBody
	GetCode() *string
	SetCreateDate(v string) *QuerySmsSignResponseBody
	GetCreateDate() *string
	SetMessage(v string) *QuerySmsSignResponseBody
	GetMessage() *string
	SetReason(v string) *QuerySmsSignResponseBody
	GetReason() *string
	SetRequestId(v string) *QuerySmsSignResponseBody
	GetRequestId() *string
	SetSignName(v string) *QuerySmsSignResponseBody
	GetSignName() *string
	SetSignStatus(v int32) *QuerySmsSignResponseBody
	GetSignStatus() *int32
}

type QuerySmsSignResponseBody struct {
	// The request status code.
	//
	// 	- A value of OK indicates that the request is successful.
	//
	// 	- For other error codes, see [Error codes](https://help.aliyun.com/document_detail/101346.html).
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The date and time when the SMS signature was created.
	//
	// example:
	//
	// 2019-01-08 16:44:13
	CreateDate *string `json:"CreateDate,omitempty" xml:"CreateDate,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The review remarks.
	//
	// - If the review status is **Approved*	- or **Under review**, the Reason parameter displays "No review remarks".
	//
	// - If the review status is **Rejected**, the Reason parameter displays the specific reason for the rejection.
	//
	// example:
	//
	// The file cannot prove the authenticity of the information. Upload it again
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CC89A90C-978F-46AC-B80D-54738371E7CA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The SMS signature.
	//
	// example:
	//
	// Alibaba Cloud
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The review status of the signature. Valid values:
	//
	// - **0**: Under review.
	//
	// - **1**: Approved.
	//
	// - **2**: Rejected. Check the Reason response parameter for the reason.
	//
	// - **10**: Canceled.
	//
	// example:
	//
	// 1
	SignStatus *int32 `json:"SignStatus,omitempty" xml:"SignStatus,omitempty"`
}

func (s QuerySmsSignResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QuerySmsSignResponseBody) GoString() string {
	return s.String()
}

func (s *QuerySmsSignResponseBody) GetCode() *string {
	return s.Code
}

func (s *QuerySmsSignResponseBody) GetCreateDate() *string {
	return s.CreateDate
}

func (s *QuerySmsSignResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QuerySmsSignResponseBody) GetReason() *string {
	return s.Reason
}

func (s *QuerySmsSignResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QuerySmsSignResponseBody) GetSignName() *string {
	return s.SignName
}

func (s *QuerySmsSignResponseBody) GetSignStatus() *int32 {
	return s.SignStatus
}

func (s *QuerySmsSignResponseBody) SetCode(v string) *QuerySmsSignResponseBody {
	s.Code = &v
	return s
}

func (s *QuerySmsSignResponseBody) SetCreateDate(v string) *QuerySmsSignResponseBody {
	s.CreateDate = &v
	return s
}

func (s *QuerySmsSignResponseBody) SetMessage(v string) *QuerySmsSignResponseBody {
	s.Message = &v
	return s
}

func (s *QuerySmsSignResponseBody) SetReason(v string) *QuerySmsSignResponseBody {
	s.Reason = &v
	return s
}

func (s *QuerySmsSignResponseBody) SetRequestId(v string) *QuerySmsSignResponseBody {
	s.RequestId = &v
	return s
}

func (s *QuerySmsSignResponseBody) SetSignName(v string) *QuerySmsSignResponseBody {
	s.SignName = &v
	return s
}

func (s *QuerySmsSignResponseBody) SetSignStatus(v int32) *QuerySmsSignResponseBody {
	s.SignStatus = &v
	return s
}

func (s *QuerySmsSignResponseBody) Validate() error {
	return dara.Validate(s)
}
