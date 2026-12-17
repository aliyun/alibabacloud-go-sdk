// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOutboundQueryRecordListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *OutboundQueryRecordListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *OutboundQueryRecordListResponseBody
	GetCode() *string
	SetData(v *OutboundQueryRecordListResponseBodyData) *OutboundQueryRecordListResponseBody
	GetData() *OutboundQueryRecordListResponseBodyData
	SetHttpStatusCode(v int32) *OutboundQueryRecordListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OutboundQueryRecordListResponseBody
	GetMessage() *string
	SetMsg(v string) *OutboundQueryRecordListResponseBody
	GetMsg() *string
	SetRequestId(v string) *OutboundQueryRecordListResponseBody
	GetRequestId() *string
}

type OutboundQueryRecordListResponseBody struct {
	// The detailed information about access denial returned when the RAM user does not have the required permissions in the POP API response.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated result of outbound call records.
	Data *OutboundQueryRecordListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code used in the response of the POP API.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message. This is a compatibility field.
	//
	// example:
	//
	// SUCCESS
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The message.
	//
	// example:
	//
	// SUCCESS
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-0006
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OutboundQueryRecordListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OutboundQueryRecordListResponseBody) GoString() string {
	return s.String()
}

func (s *OutboundQueryRecordListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *OutboundQueryRecordListResponseBody) GetCode() *string {
	return s.Code
}

func (s *OutboundQueryRecordListResponseBody) GetData() *OutboundQueryRecordListResponseBodyData {
	return s.Data
}

func (s *OutboundQueryRecordListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OutboundQueryRecordListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OutboundQueryRecordListResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *OutboundQueryRecordListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OutboundQueryRecordListResponseBody) SetAccessDeniedDetail(v string) *OutboundQueryRecordListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *OutboundQueryRecordListResponseBody) SetCode(v string) *OutboundQueryRecordListResponseBody {
	s.Code = &v
	return s
}

func (s *OutboundQueryRecordListResponseBody) SetData(v *OutboundQueryRecordListResponseBodyData) *OutboundQueryRecordListResponseBody {
	s.Data = v
	return s
}

func (s *OutboundQueryRecordListResponseBody) SetHttpStatusCode(v int32) *OutboundQueryRecordListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OutboundQueryRecordListResponseBody) SetMessage(v string) *OutboundQueryRecordListResponseBody {
	s.Message = &v
	return s
}

func (s *OutboundQueryRecordListResponseBody) SetMsg(v string) *OutboundQueryRecordListResponseBody {
	s.Msg = &v
	return s
}

func (s *OutboundQueryRecordListResponseBody) SetRequestId(v string) *OutboundQueryRecordListResponseBody {
	s.RequestId = &v
	return s
}

func (s *OutboundQueryRecordListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OutboundQueryRecordListResponseBodyData struct {
	// The detailed information about access denial returned when the RAM user does not have the required permissions in the POP API response.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of outbound call records.
	Data []*OutboundQueryRecordListResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code used in the response of the POP API.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message. This is a compatibility field.
	//
	// example:
	//
	// SUCCESS
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The message.
	//
	// example:
	//
	// SUCCESS
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The pagination information compatible with the legacy fenxiao-service API.
	PageInfo *OutboundQueryRecordListResponseBodyDataPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-0006
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 1
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s OutboundQueryRecordListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OutboundQueryRecordListResponseBodyData) GoString() string {
	return s.String()
}

func (s *OutboundQueryRecordListResponseBodyData) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *OutboundQueryRecordListResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *OutboundQueryRecordListResponseBodyData) GetData() []*OutboundQueryRecordListResponseBodyDataData {
	return s.Data
}

func (s *OutboundQueryRecordListResponseBodyData) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OutboundQueryRecordListResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *OutboundQueryRecordListResponseBodyData) GetMsg() *string {
	return s.Msg
}

func (s *OutboundQueryRecordListResponseBodyData) GetPageInfo() *OutboundQueryRecordListResponseBodyDataPageInfo {
	return s.PageInfo
}

func (s *OutboundQueryRecordListResponseBodyData) GetPageNo() *int32 {
	return s.PageNo
}

func (s *OutboundQueryRecordListResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *OutboundQueryRecordListResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *OutboundQueryRecordListResponseBodyData) GetTotal() *int32 {
	return s.Total
}

func (s *OutboundQueryRecordListResponseBodyData) SetAccessDeniedDetail(v string) *OutboundQueryRecordListResponseBodyData {
	s.AccessDeniedDetail = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetCode(v string) *OutboundQueryRecordListResponseBodyData {
	s.Code = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetData(v []*OutboundQueryRecordListResponseBodyDataData) *OutboundQueryRecordListResponseBodyData {
	s.Data = v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetHttpStatusCode(v int32) *OutboundQueryRecordListResponseBodyData {
	s.HttpStatusCode = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetMessage(v string) *OutboundQueryRecordListResponseBodyData {
	s.Message = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetMsg(v string) *OutboundQueryRecordListResponseBodyData {
	s.Msg = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetPageInfo(v *OutboundQueryRecordListResponseBodyDataPageInfo) *OutboundQueryRecordListResponseBodyData {
	s.PageInfo = v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetPageNo(v int32) *OutboundQueryRecordListResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetPageSize(v int32) *OutboundQueryRecordListResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetRequestId(v string) *OutboundQueryRecordListResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) SetTotal(v int32) *OutboundQueryRecordListResponseBodyData {
	s.Total = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyData) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OutboundQueryRecordListResponseBodyDataData struct {
	// The content of the ASR transcript.
	//
	// example:
	//
	// The customer expressed a purchase intention recently..
	AsrText *string `json:"AsrText,omitempty" xml:"AsrText,omitempty"`
	// The display content of the ASR transcript. It is a JSON array string concatenated sentence by sentence according to the speaker, such as ["Partner: xxx", "Customer: yyy"].
	//
	// example:
	//
	// ["Partner: Hello, is this Example Technology Co., Ltd.?", "Customer: Yes, please go ahead."]
	AsrTextShow *string `json:"AsrTextShow,omitempty" xml:"AsrTextShow,omitempty"`
	// The duration of the call, in seconds.
	//
	// example:
	//
	// 340
	CallDuration *int64 `json:"CallDuration,omitempty" xml:"CallDuration,omitempty"`
	// The end time of the call. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-11-18 10:26:10
	CallEndTime *string `json:"CallEndTime,omitempty" xml:"CallEndTime,omitempty"`
	// The start time of the call. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-11-18 10:20:30
	CallStartTime *string `json:"CallStartTime,omitempty" xml:"CallStartTime,omitempty"`
	// The call status. Valid values:
	//
	// - 1: Waiting for answer.
	//
	// - 2: Connecting.
	//
	// - 3: Call completed.
	//
	// - 4: No answer.
	//
	// - 5: Rejected.
	//
	// - 6: Call failed.
	//
	// - 7: Canceled by agent.
	//
	// example:
	//
	// 3
	CallStatus *int32 `json:"CallStatus,omitempty" xml:"CallStatus,omitempty"`
	// The Chinese name of the call status.
	//
	// example:
	//
	// 通话完成
	CallStatusName *string `json:"CallStatusName,omitempty" xml:"CallStatusName,omitempty"`
	// The name of the caller.
	//
	// example:
	//
	// Li Si
	CallerName *string `json:"CallerName,omitempty" xml:"CallerName,omitempty"`
	// The name of the contact. The name is masked by retaining the first character and replacing the remaining characters with asterisks (*).
	//
	// example:
	//
	// Z*
	ContactName *string `json:"ContactName,omitempty" xml:"ContactName,omitempty"`
	// The contact phone number. The phone number is masked by retaining only the last four digits.
	//
	// example:
	//
	// ****8000
	ContactPhone *string `json:"ContactPhone,omitempty" xml:"ContactPhone,omitempty"`
	// The unique identifier of the CTI call.
	//
	// example:
	//
	// cti-20261118-0001
	CtiId *string `json:"CtiId,omitempty" xml:"CtiId,omitempty"`
	// The name of the customer account. The name is masked by retaining only the last four characters.
	//
	// example:
	//
	// ***	- Co., Ltd
	CustomerAccountName *string `json:"CustomerAccountName,omitempty" xml:"CustomerAccountName,omitempty"`
	// The name of the customer.
	//
	// example:
	//
	// Example Technology Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The UID of the customer. The UID is masked by retaining only the last four digits.
	//
	// example:
	//
	// ****7890
	CustomerUid *string `json:"CustomerUid,omitempty" xml:"CustomerUid,omitempty"`
	// The time when the record was created. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-11-18 10:20:30
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// Indicates whether an ASR transcript is available.
	HasAsrText *bool `json:"HasAsrText,omitempty" xml:"HasAsrText,omitempty"`
	// Indicates whether a recording is available.
	HasRecording *bool `json:"HasRecording,omitempty" xml:"HasRecording,omitempty"`
	// The name of the lead.
	//
	// example:
	//
	// Cloud server purchase intention, database upgrade requirement
	LeadName *string `json:"LeadName,omitempty" xml:"LeadName,omitempty"`
	// The signed URL for recording playback. The URL is valid for 2 hours.
	//
	// example:
	//
	// https://oss.example.com/record/cti-20261118-0001.wav?sign=xxx
	RecordingUrl *string `json:"RecordingUrl,omitempty" xml:"RecordingUrl,omitempty"`
	// The summary of the call.
	//
	// example:
	//
	// The customer has an intention to purchase cloud servers and agreed to further communicate next week
	Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
}

func (s OutboundQueryRecordListResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s OutboundQueryRecordListResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetAsrText() *string {
	return s.AsrText
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetAsrTextShow() *string {
	return s.AsrTextShow
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCallDuration() *int64 {
	return s.CallDuration
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCallEndTime() *string {
	return s.CallEndTime
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCallStartTime() *string {
	return s.CallStartTime
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCallStatus() *int32 {
	return s.CallStatus
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCallStatusName() *string {
	return s.CallStatusName
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCallerName() *string {
	return s.CallerName
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetContactName() *string {
	return s.ContactName
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetContactPhone() *string {
	return s.ContactPhone
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCtiId() *string {
	return s.CtiId
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCustomerAccountName() *string {
	return s.CustomerAccountName
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCustomerName() *string {
	return s.CustomerName
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetCustomerUid() *string {
	return s.CustomerUid
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetHasAsrText() *bool {
	return s.HasAsrText
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetHasRecording() *bool {
	return s.HasRecording
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetLeadName() *string {
	return s.LeadName
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetRecordingUrl() *string {
	return s.RecordingUrl
}

func (s *OutboundQueryRecordListResponseBodyDataData) GetSummary() *string {
	return s.Summary
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetAsrText(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.AsrText = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetAsrTextShow(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.AsrTextShow = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCallDuration(v int64) *OutboundQueryRecordListResponseBodyDataData {
	s.CallDuration = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCallEndTime(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CallEndTime = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCallStartTime(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CallStartTime = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCallStatus(v int32) *OutboundQueryRecordListResponseBodyDataData {
	s.CallStatus = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCallStatusName(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CallStatusName = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCallerName(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CallerName = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetContactName(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.ContactName = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetContactPhone(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.ContactPhone = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCtiId(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CtiId = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCustomerAccountName(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CustomerAccountName = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCustomerName(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CustomerName = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetCustomerUid(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.CustomerUid = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetGmtCreate(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.GmtCreate = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetHasAsrText(v bool) *OutboundQueryRecordListResponseBodyDataData {
	s.HasAsrText = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetHasRecording(v bool) *OutboundQueryRecordListResponseBodyDataData {
	s.HasRecording = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetLeadName(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.LeadName = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetRecordingUrl(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.RecordingUrl = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) SetSummary(v string) *OutboundQueryRecordListResponseBodyDataData {
	s.Summary = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataData) Validate() error {
	return dara.Validate(s)
}

type OutboundQueryRecordListResponseBodyDataPageInfo struct {
	// The current page number.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s OutboundQueryRecordListResponseBodyDataPageInfo) String() string {
	return dara.Prettify(s)
}

func (s OutboundQueryRecordListResponseBodyDataPageInfo) GoString() string {
	return s.String()
}

func (s *OutboundQueryRecordListResponseBodyDataPageInfo) GetPage() *int32 {
	return s.Page
}

func (s *OutboundQueryRecordListResponseBodyDataPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *OutboundQueryRecordListResponseBodyDataPageInfo) GetTotal() *int32 {
	return s.Total
}

func (s *OutboundQueryRecordListResponseBodyDataPageInfo) SetPage(v int32) *OutboundQueryRecordListResponseBodyDataPageInfo {
	s.Page = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataPageInfo) SetPageSize(v int32) *OutboundQueryRecordListResponseBodyDataPageInfo {
	s.PageSize = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataPageInfo) SetTotal(v int32) *OutboundQueryRecordListResponseBodyDataPageInfo {
	s.Total = &v
	return s
}

func (s *OutboundQueryRecordListResponseBodyDataPageInfo) Validate() error {
	return dara.Validate(s)
}
