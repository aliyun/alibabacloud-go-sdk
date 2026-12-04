// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSSendRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryRCSSendRecordsResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryRCSSendRecordsResponseBody
	GetCode() *string
	SetData(v *QueryRCSSendRecordsResponseBodyData) *QueryRCSSendRecordsResponseBody
	GetData() *QueryRCSSendRecordsResponseBodyData
	SetMessage(v string) *QueryRCSSendRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryRCSSendRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryRCSSendRecordsResponseBody
	GetSuccess() *bool
}

type QueryRCSSendRecordsResponseBody struct {
	// The details of the access denial. This field is returned only when RAM authentication fails.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// {
	//
	//     "PageNo": 1,
	//
	//     "PageSize": 20,
	//
	//     "Total": 6,
	//
	//     "List": [
	//
	//       {
	//
	//         "SendTime": "2026-11-25 13:25:00",
	//
	//         "SendStatus": "SEND_FAILED",
	//
	//         "RcsTemplateCode": "SMS_467355424",
	//
	//         "RcsSize": 2,
	//
	//         "RcsTemplateFormat": "PLAIN_TEXT",
	//
	//         "SignName": "[Alibaba Cloud Communications]",
	//
	//         "ErrCode": "MK:0005",
	//
	//         "RcsId": "110000001738186_1530887_TEST_RCS_MT_013",
	//
	//         "FallbackStatus": "IN_PROGRESS",
	//
	//         "ReportTime": "2026-11-25 13:25:20",
	//
	//         "ReadStatus": "UNKNOWN",
	//
	//         "Content": "5G message test-M-failed-falling back to digital SMS",
	//
	//         "SendType": "REPLY",
	//
	//         "PhoneNumber": "13612345678",
	//
	//         "OutId": "TEST_RCS_M_20261125",
	//
	//         "FallbackType": "DIGITAL_SMS",
	//
	//         "BizId": 811720287291026913,
	//
	//         "FallbackBizId": "20261125DIGI0001",
	//
	//         "InReplyToRcsId": "110000001738186_1530887_TEST_RCS_MT_011"
	//
	//       },
	//
	//       {
	//
	//         "SendTime": "2026-11-25 13:05:00",
	//
	//         "ReadTime": "2026-11-25 13:06:00",
	//
	//         "SendStatus": "SEND_SUCCESS",
	//
	//         "RcsTemplateCode": "SMS_467355422",
	//
	//         "RcsSize": 1,
	//
	//         "RcsTemplateFormat": "RCS",
	//
	//         "SignName": "[Journey Ride-hailing]",
	//
	//         "ErrCode": "DELIVERED",
	//
	//         "RcsId": "110000001738186_1530887_TEST_RCS_MT_011",
	//
	//         "FallbackStatus": "NO_NEED",
	//
	//         "ReportTime": "2026-11-25 13:05:20",
	//
	//         "ReadStatus": "READ",
	//
	//         "Content": "5G message test-K-success-no fallback needed-read",
	//
	//         "SendType": "INPUT",
	//
	//         "PhoneNumber": "13800138000",
	//
	//         "OutId": "TEST_RCS_K_20261125",
	//
	//         "BizId": 811720287291026911
	//
	//       }
	//
	//     ]
	//
	//   }
	Data *QueryRCSSendRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 7d3f9c2a-1b2c-4d5e-8f90-123456789abc
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryRCSSendRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSSendRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRCSSendRecordsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryRCSSendRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryRCSSendRecordsResponseBody) GetData() *QueryRCSSendRecordsResponseBodyData {
	return s.Data
}

func (s *QueryRCSSendRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryRCSSendRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryRCSSendRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryRCSSendRecordsResponseBody) SetAccessDeniedDetail(v string) *QueryRCSSendRecordsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBody) SetCode(v string) *QueryRCSSendRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBody) SetData(v *QueryRCSSendRecordsResponseBodyData) *QueryRCSSendRecordsResponseBody {
	s.Data = v
	return s
}

func (s *QueryRCSSendRecordsResponseBody) SetMessage(v string) *QueryRCSSendRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBody) SetRequestId(v string) *QueryRCSSendRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBody) SetSuccess(v bool) *QueryRCSSendRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryRCSSendRecordsResponseBodyData struct {
	// The list of records.
	//
	// example:
	//
	// [
	//
	//       {
	//
	//         "SendTime": "2026-11-25 13:25:00",
	//
	//         "SendStatus": "SEND_FAILED",
	//
	//         "RcsTemplateCode": "SMS_467355424",
	//
	//         "RcsSize": 2,
	//
	//         "RcsTemplateFormat": "PLAIN_TEXT",
	//
	//         "SignName": "[Alibaba Cloud Communications]",
	//
	//         "ErrCode": "MK:0005",
	//
	//         "RcsId": "110000001738186_1530887_TEST_RCS_MT_013",
	//
	//         "FallbackStatus": "IN_PROGRESS",
	//
	//         "ReportTime": "2026-11-25 13:25:20",
	//
	//         "ReadStatus": "UNKNOWN",
	//
	//         "Content": "5G message test-M-failed-falling back to digital SMS",
	//
	//         "SendType": "REPLY",
	//
	//         "PhoneNumber": "13612345678",
	//
	//         "OutId": "TEST_RCS_M_20261125",
	//
	//         "FallbackType": "DIGITAL_SMS",
	//
	//         "BizId": 811720287291026913,
	//
	//         "FallbackBizId": "20261125DIGI0001",
	//
	//         "InReplyToRcsId": "110000001738186_1530887_TEST_RCS_MT_011"
	//
	//       },
	//
	//       {
	//
	//         "SendTime": "2026-11-25 13:05:00",
	//
	//         "ReadTime": "2026-11-25 13:06:00",
	//
	//         "SendStatus": "SEND_SUCCESS",
	//
	//         "RcsTemplateCode": "SMS_467355422",
	//
	//         "RcsSize": 1,
	//
	//         "RcsTemplateFormat": "RCS",
	//
	//         "SignName": "[Journey Ride-hailing]",
	//
	//         "ErrCode": "DELIVERED",
	//
	//         "RcsId": "110000001738186_1530887_TEST_RCS_MT_011",
	//
	//         "FallbackStatus": "NO_NEED",
	//
	//         "ReportTime": "2026-11-25 13:05:20",
	//
	//         "ReadStatus": "READ",
	//
	//         "Content": "5G message test-K-success-no fallback needed-read",
	//
	//         "SendType": "INPUT",
	//
	//         "PhoneNumber": "13800138000",
	//
	//         "OutId": "TEST_RCS_K_20261125",
	//
	//         "BizId": 811720287291026911
	//
	//       }
	//
	//     ]
	List []*QueryRCSSendRecordsResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The current page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNo *int64 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 1000
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s QueryRCSSendRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSSendRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryRCSSendRecordsResponseBodyData) GetList() []*QueryRCSSendRecordsResponseBodyDataList {
	return s.List
}

func (s *QueryRCSSendRecordsResponseBodyData) GetPageNo() *int64 {
	return s.PageNo
}

func (s *QueryRCSSendRecordsResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryRCSSendRecordsResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *QueryRCSSendRecordsResponseBodyData) SetList(v []*QueryRCSSendRecordsResponseBodyDataList) *QueryRCSSendRecordsResponseBodyData {
	s.List = v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyData) SetPageNo(v int64) *QueryRCSSendRecordsResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyData) SetPageSize(v int64) *QueryRCSSendRecordsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyData) SetTotal(v int64) *QueryRCSSendRecordsResponseBodyData {
	s.Total = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyData) Validate() error {
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryRCSSendRecordsResponseBodyDataList struct {
	// The ID of the send receipt, which is the send serial number.
	//
	// example:
	//
	// 1000000001
	BizId *int64 `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The content of the message.
	//
	// example:
	//
	// Your verification code is 123456
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The error code for send exceptions.
	//
	// example:
	//
	// OK
	ErrCode *string `json:"ErrCode,omitempty" xml:"ErrCode,omitempty"`
	// The serial number of the fallback SMS product.
	//
	// example:
	//
	// 1000000002
	FallbackBizId *string `json:"FallbackBizId,omitempty" xml:"FallbackBizId,omitempty"`
	// The fallback status. Valid values: NOT_SET, NOT_ENTERED, NO_NEED, SPECIFIC_EXCEPTION, TIMEOUT, SUCCESS, FAILED, and IN_PROGRESS.
	//
	// example:
	//
	// SUCCESS
	FallbackStatus *string `json:"FallbackStatus,omitempty" xml:"FallbackStatus,omitempty"`
	// The type of the fallback SMS product. Valid values: CARD, DIGITAL_SMS, and SMS.
	//
	// example:
	//
	// SMS
	FallbackType *string `json:"FallbackType,omitempty" xml:"FallbackType,omitempty"`
	// The ID of the 5G message being replied to. This value is NULL for proactively sent messages.
	//
	// example:
	//
	// 8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c
	InReplyToRcsId *string `json:"InReplyToRcsId,omitempty" xml:"InReplyToRcsId,omitempty"`
	// The custom serial number passed during sending.
	//
	// example:
	//
	// out-20261101-001
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The mobile phone number.
	//
	// example:
	//
	// 13500012345
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	// The globally unique ID of the 5G message.
	//
	// example:
	//
	// 8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c
	RcsId *string `json:"RcsId,omitempty" xml:"RcsId,omitempty"`
	// The number of messages. For text messages, every 210 bytes are counted as one message. For rich media messages, each request is counted as one message regardless of the content size.
	//
	// example:
	//
	// 90
	RcsSize *int64 `json:"RcsSize,omitempty" xml:"RcsSize,omitempty"`
	// The code of the template used for the message.
	//
	// example:
	//
	// SMS_123456789
	RcsTemplateCode *string `json:"RcsTemplateCode,omitempty" xml:"RcsTemplateCode,omitempty"`
	// The format of the template used for the message. Valid values: PLAIN_TEXT and MULTIMEDIA.
	//
	// example:
	//
	// PLAIN_TEXT
	RcsTemplateFormat *string `json:"RcsTemplateFormat,omitempty" xml:"RcsTemplateFormat,omitempty"`
	// The read status. Valid values: UNKNOWN and READ.
	//
	// example:
	//
	// READ
	ReadStatus *string `json:"ReadStatus,omitempty" xml:"ReadStatus,omitempty"`
	// The time when the message was read.
	//
	// example:
	//
	// 2026-11-01 10:05:00
	ReadTime *string `json:"ReadTime,omitempty" xml:"ReadTime,omitempty"`
	// The time when the delivery report was received.
	//
	// example:
	//
	// 2026-11-01 10:00:10
	ReportTime *string `json:"ReportTime,omitempty" xml:"ReportTime,omitempty"`
	// The send status. Valid values: SENDING, SEND_SUCCESS, and SEND_FAILED.
	//
	// example:
	//
	// SEND_SUCCESS
	SendStatus *string `json:"SendStatus,omitempty" xml:"SendStatus,omitempty"`
	// The time when the message was sent.
	//
	// example:
	//
	// 2026-11-01 10:00:00
	SendTime *string `json:"SendTime,omitempty" xml:"SendTime,omitempty"`
	// The type of the sent message. Valid values: INPUT and REPLY.
	//
	// example:
	//
	// INPUT
	SendType *string `json:"SendType,omitempty" xml:"SendType,omitempty"`
	// The message signature.
	//
	// example:
	//
	// [Test Signature]
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
}

func (s QueryRCSSendRecordsResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSSendRecordsResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetBizId() *int64 {
	return s.BizId
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetContent() *string {
	return s.Content
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetErrCode() *string {
	return s.ErrCode
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetFallbackBizId() *string {
	return s.FallbackBizId
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetFallbackStatus() *string {
	return s.FallbackStatus
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetFallbackType() *string {
	return s.FallbackType
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetInReplyToRcsId() *string {
	return s.InReplyToRcsId
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetOutId() *string {
	return s.OutId
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetRcsId() *string {
	return s.RcsId
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetRcsSize() *int64 {
	return s.RcsSize
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetRcsTemplateCode() *string {
	return s.RcsTemplateCode
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetRcsTemplateFormat() *string {
	return s.RcsTemplateFormat
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetReadStatus() *string {
	return s.ReadStatus
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetReadTime() *string {
	return s.ReadTime
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetReportTime() *string {
	return s.ReportTime
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetSendStatus() *string {
	return s.SendStatus
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetSendTime() *string {
	return s.SendTime
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetSendType() *string {
	return s.SendType
}

func (s *QueryRCSSendRecordsResponseBodyDataList) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetBizId(v int64) *QueryRCSSendRecordsResponseBodyDataList {
	s.BizId = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetContent(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.Content = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetErrCode(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.ErrCode = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetFallbackBizId(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.FallbackBizId = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetFallbackStatus(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.FallbackStatus = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetFallbackType(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.FallbackType = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetInReplyToRcsId(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.InReplyToRcsId = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetOutId(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.OutId = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetPhoneNumber(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.PhoneNumber = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetRcsId(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.RcsId = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetRcsSize(v int64) *QueryRCSSendRecordsResponseBodyDataList {
	s.RcsSize = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetRcsTemplateCode(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.RcsTemplateCode = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetRcsTemplateFormat(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.RcsTemplateFormat = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetReadStatus(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.ReadStatus = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetReadTime(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.ReadTime = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetReportTime(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.ReportTime = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetSendStatus(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.SendStatus = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetSendTime(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.SendTime = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetSendType(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.SendType = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) SetSignName(v string) *QueryRCSSendRecordsResponseBodyDataList {
	s.SignName = &v
	return s
}

func (s *QueryRCSSendRecordsResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}
