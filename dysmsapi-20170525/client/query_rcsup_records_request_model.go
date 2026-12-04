// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSUpRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int64) *QueryRCSUpRecordsRequest
	GetCurrentPage() *int64
	SetInReplyToRcsId(v string) *QueryRCSUpRecordsRequest
	GetInReplyToRcsId() *string
	SetPageSize(v int64) *QueryRCSUpRecordsRequest
	GetPageSize() *int64
	SetPhoneNumber(v string) *QueryRCSUpRecordsRequest
	GetPhoneNumber() *string
	SetSendTimeEnd(v string) *QueryRCSUpRecordsRequest
	GetSendTimeEnd() *string
	SetSendTimeStart(v string) *QueryRCSUpRecordsRequest
	GetSendTimeStart() *string
	SetSignName(v string) *QueryRCSUpRecordsRequest
	GetSignName() *string
	SetTemplateCode(v string) *QueryRCSUpRecordsRequest
	GetTemplateCode() *string
	SetUpType(v string) *QueryRCSUpRecordsRequest
	GetUpType() *string
}

type QueryRCSUpRecordsRequest struct {
	// The page number, starting from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int64 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The unique ID of the replied 5G message. This field may not be present for upstream messages.
	//
	// example:
	//
	// 8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c
	InReplyToRcsId *string `json:"InReplyToRcsId,omitempty" xml:"InReplyToRcsId,omitempty"`
	// The number of entries per page. Valid values: 1 to 50.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The phone number. Exact match is supported.
	//
	// example:
	//
	// 13900001234
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	// The end time of the time range during which upstream messages are sent. The time range is a closed interval. The end time cannot be earlier than the start time. The maximum time span for a single request is 31 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-24 23:59:59
	SendTimeEnd *string `json:"SendTimeEnd,omitempty" xml:"SendTimeEnd,omitempty"`
	// The start time of the time range during which upstream messages are sent. The time range is a closed interval. Specify the time in the yyyy-MM-dd HH:mm:ss format. You can query records from up to six months ago.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-01 00:00:00
	SendTimeStart *string `json:"SendTimeStart,omitempty" xml:"SendTimeStart,omitempty"`
	// The chatbot signature.
	//
	// example:
	//
	// [Test signature]
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The template code corresponding to the InReplyToRcsId of the upstream record, if applicable.
	//
	// example:
	//
	// SMS_123456789
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The upstream type. Valid values: INPUT (user-initiated input), REPLY (quick reply by the user), and ACTION (user click interaction).
	//
	// example:
	//
	// INPUT
	UpType *string `json:"UpType,omitempty" xml:"UpType,omitempty"`
}

func (s QueryRCSUpRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSUpRecordsRequest) GoString() string {
	return s.String()
}

func (s *QueryRCSUpRecordsRequest) GetCurrentPage() *int64 {
	return s.CurrentPage
}

func (s *QueryRCSUpRecordsRequest) GetInReplyToRcsId() *string {
	return s.InReplyToRcsId
}

func (s *QueryRCSUpRecordsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryRCSUpRecordsRequest) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *QueryRCSUpRecordsRequest) GetSendTimeEnd() *string {
	return s.SendTimeEnd
}

func (s *QueryRCSUpRecordsRequest) GetSendTimeStart() *string {
	return s.SendTimeStart
}

func (s *QueryRCSUpRecordsRequest) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSUpRecordsRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *QueryRCSUpRecordsRequest) GetUpType() *string {
	return s.UpType
}

func (s *QueryRCSUpRecordsRequest) SetCurrentPage(v int64) *QueryRCSUpRecordsRequest {
	s.CurrentPage = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetInReplyToRcsId(v string) *QueryRCSUpRecordsRequest {
	s.InReplyToRcsId = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetPageSize(v int64) *QueryRCSUpRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetPhoneNumber(v string) *QueryRCSUpRecordsRequest {
	s.PhoneNumber = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetSendTimeEnd(v string) *QueryRCSUpRecordsRequest {
	s.SendTimeEnd = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetSendTimeStart(v string) *QueryRCSUpRecordsRequest {
	s.SendTimeStart = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetSignName(v string) *QueryRCSUpRecordsRequest {
	s.SignName = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetTemplateCode(v string) *QueryRCSUpRecordsRequest {
	s.TemplateCode = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) SetUpType(v string) *QueryRCSUpRecordsRequest {
	s.UpType = &v
	return s
}

func (s *QueryRCSUpRecordsRequest) Validate() error {
	return dara.Validate(s)
}
