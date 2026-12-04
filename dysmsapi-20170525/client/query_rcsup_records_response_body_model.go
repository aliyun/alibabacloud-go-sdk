// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSUpRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryRCSUpRecordsResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryRCSUpRecordsResponseBody
	GetCode() *string
	SetData(v *QueryRCSUpRecordsResponseBodyData) *QueryRCSUpRecordsResponseBody
	GetData() *QueryRCSUpRecordsResponseBodyData
	SetMessage(v string) *QueryRCSUpRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryRCSUpRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryRCSUpRecordsResponseBody
	GetSuccess() *bool
}

type QueryRCSUpRecordsResponseBody struct {
	// The system parameter.
	//
	// example:
	//
	// NONE
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The response data.
	//
	// example:
	//
	// {
	//
	//     "PageNo": 1,
	//
	//     "PageSize": 20,
	//
	//     "Total": 1,
	//
	//     "List": [
	//
	//       {
	//
	//         "PhoneNumber": "13500012345",
	//
	//         "SignName": "[Test signature]",
	//
	//         "TemplateCode": "SMS_123456789",
	//
	//         "SendTime": "2026-11-01 10:00:10",
	//
	//         "UpType": "INPUT",
	//
	//         "Content": "Hello",
	//
	//         "RcsId": "8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c",
	//
	//         "InReplyToRcsId": "8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c"
	//
	//       }
	//
	//     ]
	//
	//   }
	Data *QueryRCSUpRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryRCSUpRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSUpRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRCSUpRecordsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryRCSUpRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryRCSUpRecordsResponseBody) GetData() *QueryRCSUpRecordsResponseBodyData {
	return s.Data
}

func (s *QueryRCSUpRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryRCSUpRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryRCSUpRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryRCSUpRecordsResponseBody) SetAccessDeniedDetail(v string) *QueryRCSUpRecordsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBody) SetCode(v string) *QueryRCSUpRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBody) SetData(v *QueryRCSUpRecordsResponseBodyData) *QueryRCSUpRecordsResponseBody {
	s.Data = v
	return s
}

func (s *QueryRCSUpRecordsResponseBody) SetMessage(v string) *QueryRCSUpRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBody) SetRequestId(v string) *QueryRCSUpRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBody) SetSuccess(v bool) *QueryRCSUpRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryRCSUpRecordsResponseBodyData struct {
	// The list of records.
	//
	// example:
	//
	// [
	//
	//       {
	//
	//         "PhoneNumber": "13500012345",
	//
	//         "SignName": "[Test signature]",
	//
	//         "TemplateCode": "SMS_123456789",
	//
	//         "SendTime": "2026-11-01 10:00:10",
	//
	//         "UpType": "INPUT",
	//
	//         "Content": "Hello",
	//
	//         "RcsId": "8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c",
	//
	//         "InReplyToRcsId": "8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c"
	//
	//       }
	//
	//     ]
	List []*QueryRCSUpRecordsResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The current page number, starting from 1.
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

func (s QueryRCSUpRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSUpRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryRCSUpRecordsResponseBodyData) GetList() []*QueryRCSUpRecordsResponseBodyDataList {
	return s.List
}

func (s *QueryRCSUpRecordsResponseBodyData) GetPageNo() *int64 {
	return s.PageNo
}

func (s *QueryRCSUpRecordsResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryRCSUpRecordsResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *QueryRCSUpRecordsResponseBodyData) SetList(v []*QueryRCSUpRecordsResponseBodyDataList) *QueryRCSUpRecordsResponseBodyData {
	s.List = v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyData) SetPageNo(v int64) *QueryRCSUpRecordsResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyData) SetPageSize(v int64) *QueryRCSUpRecordsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyData) SetTotal(v int64) *QueryRCSUpRecordsResponseBodyData {
	s.Total = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyData) Validate() error {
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

type QueryRCSUpRecordsResponseBodyDataList struct {
	// The message content.
	//
	// example:
	//
	// Hello
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The ID of the replied 5G message. The value is null for proactively sent messages.
	//
	// example:
	//
	// 8f3a1c2e-5b7d-4e9a-9c1f-2d3e4f5a6b7c
	InReplyToRcsId *string `json:"InReplyToRcsId,omitempty" xml:"InReplyToRcsId,omitempty"`
	// The phone number.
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
	// The time when the upstream message is sent from the terminal.
	//
	// example:
	//
	// 2026-11-01 10:00:10
	SendTime *string `json:"SendTime,omitempty" xml:"SendTime,omitempty"`
	// The signature content.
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

func (s QueryRCSUpRecordsResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSUpRecordsResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetContent() *string {
	return s.Content
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetInReplyToRcsId() *string {
	return s.InReplyToRcsId
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetRcsId() *string {
	return s.RcsId
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetSendTime() *string {
	return s.SendTime
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *QueryRCSUpRecordsResponseBodyDataList) GetUpType() *string {
	return s.UpType
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetContent(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.Content = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetInReplyToRcsId(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.InReplyToRcsId = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetPhoneNumber(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.PhoneNumber = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetRcsId(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.RcsId = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetSendTime(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.SendTime = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetSignName(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.SignName = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetTemplateCode(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.TemplateCode = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) SetUpType(v string) *QueryRCSUpRecordsResponseBodyDataList {
	s.UpType = &v
	return s
}

func (s *QueryRCSUpRecordsResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}
