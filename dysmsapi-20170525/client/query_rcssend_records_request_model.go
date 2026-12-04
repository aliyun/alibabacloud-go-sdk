// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSSendRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v int64) *QueryRCSSendRecordsRequest
	GetBizId() *int64
	SetCurrentPage(v int64) *QueryRCSSendRecordsRequest
	GetCurrentPage() *int64
	SetPageSize(v int64) *QueryRCSSendRecordsRequest
	GetPageSize() *int64
	SetPhoneNumber(v string) *QueryRCSSendRecordsRequest
	GetPhoneNumber() *string
	SetRcsId(v string) *QueryRCSSendRecordsRequest
	GetRcsId() *string
	SetReadStatus(v string) *QueryRCSSendRecordsRequest
	GetReadStatus() *string
	SetSendStatus(v string) *QueryRCSSendRecordsRequest
	GetSendStatus() *string
	SetSendTimeEnd(v string) *QueryRCSSendRecordsRequest
	GetSendTimeEnd() *string
	SetSendTimeStart(v string) *QueryRCSSendRecordsRequest
	GetSendTimeStart() *string
	SetSendType(v string) *QueryRCSSendRecordsRequest
	GetSendType() *string
	SetSignName(v string) *QueryRCSSendRecordsRequest
	GetSignName() *string
	SetTemplateCode(v string) *QueryRCSSendRecordsRequest
	GetTemplateCode() *string
	SetTemplateFormat(v string) *QueryRCSSendRecordsRequest
	GetTemplateFormat() *string
}

type QueryRCSSendRecordsRequest struct {
	// The ID of the sending receipt (business serial number).
	//
	// example:
	//
	// 1000000001
	BizId *int64 `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The page number. Pages start from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int64 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries per page. Valid values: 1 to 50.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The plaintext mobile phone number of the recipient. Exact match is used.
	//
	// example:
	//
	// 13900001234
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	// The unique ID of the 5G message (RcsId). Exact match is used.
	//
	// example:
	//
	// 8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c
	RcsId *string `json:"RcsId,omitempty" xml:"RcsId,omitempty"`
	// The read status. Valid values: UNKNOWN (unknown) and READ (read).
	//
	// example:
	//
	// READ
	ReadStatus *string `json:"ReadStatus,omitempty" xml:"ReadStatus,omitempty"`
	// The sending status. Valid values: SENDING, SEND_SUCCESS, and SEND_FAILED.
	//
	// example:
	//
	// SEND_SUCCESS
	SendStatus *string `json:"SendStatus,omitempty" xml:"SendStatus,omitempty"`
	// The end time of the sending time range (inclusive). The end time cannot be earlier than the start time. A single request can span a maximum of 31 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-24 23:59:59
	SendTimeEnd *string `json:"SendTimeEnd,omitempty" xml:"SendTimeEnd,omitempty"`
	// The start time of the sending time range (inclusive). The format is yyyy-MM-dd HH:mm:ss. You can query data from up to six months ago.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-01 00:00:00
	SendTimeStart *string `json:"SendTimeStart,omitempty" xml:"SendTimeStart,omitempty"`
	// The type of the sent message. Valid values: INPUT (proactive sending) and REPLY (reply message).
	//
	// example:
	//
	// INPUT
	SendType *string `json:"SendType,omitempty" xml:"SendType,omitempty"`
	// The name of the signature.
	//
	// example:
	//
	// [Test Signature]
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The code of the 5G template.
	//
	// example:
	//
	// SMS_123456789
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The format of the template. Valid values: PLAIN_TEXT (plain text) and RCS (rich media).
	//
	// example:
	//
	// PLAIN_TEXT
	TemplateFormat *string `json:"TemplateFormat,omitempty" xml:"TemplateFormat,omitempty"`
}

func (s QueryRCSSendRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSSendRecordsRequest) GoString() string {
	return s.String()
}

func (s *QueryRCSSendRecordsRequest) GetBizId() *int64 {
	return s.BizId
}

func (s *QueryRCSSendRecordsRequest) GetCurrentPage() *int64 {
	return s.CurrentPage
}

func (s *QueryRCSSendRecordsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryRCSSendRecordsRequest) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *QueryRCSSendRecordsRequest) GetRcsId() *string {
	return s.RcsId
}

func (s *QueryRCSSendRecordsRequest) GetReadStatus() *string {
	return s.ReadStatus
}

func (s *QueryRCSSendRecordsRequest) GetSendStatus() *string {
	return s.SendStatus
}

func (s *QueryRCSSendRecordsRequest) GetSendTimeEnd() *string {
	return s.SendTimeEnd
}

func (s *QueryRCSSendRecordsRequest) GetSendTimeStart() *string {
	return s.SendTimeStart
}

func (s *QueryRCSSendRecordsRequest) GetSendType() *string {
	return s.SendType
}

func (s *QueryRCSSendRecordsRequest) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSSendRecordsRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *QueryRCSSendRecordsRequest) GetTemplateFormat() *string {
	return s.TemplateFormat
}

func (s *QueryRCSSendRecordsRequest) SetBizId(v int64) *QueryRCSSendRecordsRequest {
	s.BizId = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetCurrentPage(v int64) *QueryRCSSendRecordsRequest {
	s.CurrentPage = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetPageSize(v int64) *QueryRCSSendRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetPhoneNumber(v string) *QueryRCSSendRecordsRequest {
	s.PhoneNumber = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetRcsId(v string) *QueryRCSSendRecordsRequest {
	s.RcsId = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetReadStatus(v string) *QueryRCSSendRecordsRequest {
	s.ReadStatus = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetSendStatus(v string) *QueryRCSSendRecordsRequest {
	s.SendStatus = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetSendTimeEnd(v string) *QueryRCSSendRecordsRequest {
	s.SendTimeEnd = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetSendTimeStart(v string) *QueryRCSSendRecordsRequest {
	s.SendTimeStart = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetSendType(v string) *QueryRCSSendRecordsRequest {
	s.SendType = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetSignName(v string) *QueryRCSSendRecordsRequest {
	s.SignName = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetTemplateCode(v string) *QueryRCSSendRecordsRequest {
	s.TemplateCode = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) SetTemplateFormat(v string) *QueryRCSSendRecordsRequest {
	s.TemplateFormat = &v
	return s
}

func (s *QueryRCSSendRecordsRequest) Validate() error {
	return dara.Validate(s)
}
