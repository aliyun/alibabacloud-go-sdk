// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOutboundQueryRecordListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallStatus(v int32) *OutboundQueryRecordListRequest
	GetCallStatus() *int32
	SetCallTimeEnd(v string) *OutboundQueryRecordListRequest
	GetCallTimeEnd() *string
	SetCallTimeStart(v string) *OutboundQueryRecordListRequest
	GetCallTimeStart() *string
	SetCallerName(v string) *OutboundQueryRecordListRequest
	GetCallerName() *string
	SetCustomerName(v string) *OutboundQueryRecordListRequest
	GetCustomerName() *string
	SetLanguage(v string) *OutboundQueryRecordListRequest
	GetLanguage() *string
	SetLeadName(v string) *OutboundQueryRecordListRequest
	GetLeadName() *string
	SetPageNum(v int32) *OutboundQueryRecordListRequest
	GetPageNum() *int32
	SetPageSize(v int32) *OutboundQueryRecordListRequest
	GetPageSize() *int32
	SetPhoneLast4(v string) *OutboundQueryRecordListRequest
	GetPhoneLast4() *string
	SetSortField(v string) *OutboundQueryRecordListRequest
	GetSortField() *string
	SetSortOrder(v string) *OutboundQueryRecordListRequest
	GetSortOrder() *string
	SetViewPartnerUid(v int64) *OutboundQueryRecordListRequest
	GetViewPartnerUid() *int64
	SetViewRamUid(v int64) *OutboundQueryRecordListRequest
	GetViewRamUid() *int64
}

type OutboundQueryRecordListRequest struct {
	// The call status filter. Valid values:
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
	// The end time of the outbound call, which is the record creation time. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-11-18 23:59:59
	CallTimeEnd *string `json:"CallTimeEnd,omitempty" xml:"CallTimeEnd,omitempty"`
	// The start time of the outbound call, which is the record creation time. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-11-18 00:00:00
	CallTimeStart *string `json:"CallTimeStart,omitempty" xml:"CallTimeStart,omitempty"`
	// The caller name for exact search.
	//
	// example:
	//
	// Li Si
	CallerName *string `json:"CallerName,omitempty" xml:"CallerName,omitempty"`
	// The customer name for fuzzy search.
	//
	// example:
	//
	// Example Technology Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The language code for display.
	//
	// example:
	//
	// zh
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The lead name for fuzzy search.
	//
	// example:
	//
	// Cloud server purchase intention
	LeadName *string `json:"LeadName,omitempty" xml:"LeadName,omitempty"`
	// The page number. Pages start from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries per page. Minimum value: 1. Maximum value: 100. Default value: 50.
	//
	// This parameter is required.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The last four digits of the phone number.
	//
	// example:
	//
	// 8000
	PhoneLast4 *string `json:"PhoneLast4,omitempty" xml:"PhoneLast4,omitempty"`
	// The field used for sorting. Valid value: callStartTime.
	//
	// example:
	//
	// callStartTime
	SortField *string `json:"SortField,omitempty" xml:"SortField,omitempty"`
	// The sort order. Valid values: asc, desc.
	//
	// example:
	//
	// desc
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
	// The UID of the partner whose records you want to view. This parameter takes effect only when called by a primary account and must be consistent with the partner to which the caller belongs. Otherwise, the query is performed based on the caller identity.
	//
	// example:
	//
	// 1234567890123456
	ViewPartnerUid *int64 `json:"ViewPartnerUid,omitempty" xml:"ViewPartnerUid,omitempty"`
	// The UID of the RAM user whose records you want to view. This parameter takes effect only when called by a RAM user and must be consistent with the caller. Otherwise, the query is performed based on the caller identity.
	//
	// example:
	//
	// 1234567890123456
	ViewRamUid *int64 `json:"ViewRamUid,omitempty" xml:"ViewRamUid,omitempty"`
}

func (s OutboundQueryRecordListRequest) String() string {
	return dara.Prettify(s)
}

func (s OutboundQueryRecordListRequest) GoString() string {
	return s.String()
}

func (s *OutboundQueryRecordListRequest) GetCallStatus() *int32 {
	return s.CallStatus
}

func (s *OutboundQueryRecordListRequest) GetCallTimeEnd() *string {
	return s.CallTimeEnd
}

func (s *OutboundQueryRecordListRequest) GetCallTimeStart() *string {
	return s.CallTimeStart
}

func (s *OutboundQueryRecordListRequest) GetCallerName() *string {
	return s.CallerName
}

func (s *OutboundQueryRecordListRequest) GetCustomerName() *string {
	return s.CustomerName
}

func (s *OutboundQueryRecordListRequest) GetLanguage() *string {
	return s.Language
}

func (s *OutboundQueryRecordListRequest) GetLeadName() *string {
	return s.LeadName
}

func (s *OutboundQueryRecordListRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *OutboundQueryRecordListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *OutboundQueryRecordListRequest) GetPhoneLast4() *string {
	return s.PhoneLast4
}

func (s *OutboundQueryRecordListRequest) GetSortField() *string {
	return s.SortField
}

func (s *OutboundQueryRecordListRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *OutboundQueryRecordListRequest) GetViewPartnerUid() *int64 {
	return s.ViewPartnerUid
}

func (s *OutboundQueryRecordListRequest) GetViewRamUid() *int64 {
	return s.ViewRamUid
}

func (s *OutboundQueryRecordListRequest) SetCallStatus(v int32) *OutboundQueryRecordListRequest {
	s.CallStatus = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetCallTimeEnd(v string) *OutboundQueryRecordListRequest {
	s.CallTimeEnd = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetCallTimeStart(v string) *OutboundQueryRecordListRequest {
	s.CallTimeStart = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetCallerName(v string) *OutboundQueryRecordListRequest {
	s.CallerName = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetCustomerName(v string) *OutboundQueryRecordListRequest {
	s.CustomerName = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetLanguage(v string) *OutboundQueryRecordListRequest {
	s.Language = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetLeadName(v string) *OutboundQueryRecordListRequest {
	s.LeadName = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetPageNum(v int32) *OutboundQueryRecordListRequest {
	s.PageNum = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetPageSize(v int32) *OutboundQueryRecordListRequest {
	s.PageSize = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetPhoneLast4(v string) *OutboundQueryRecordListRequest {
	s.PhoneLast4 = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetSortField(v string) *OutboundQueryRecordListRequest {
	s.SortField = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetSortOrder(v string) *OutboundQueryRecordListRequest {
	s.SortOrder = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetViewPartnerUid(v int64) *OutboundQueryRecordListRequest {
	s.ViewPartnerUid = &v
	return s
}

func (s *OutboundQueryRecordListRequest) SetViewRamUid(v int64) *OutboundQueryRecordListRequest {
	s.ViewRamUid = &v
	return s
}

func (s *OutboundQueryRecordListRequest) Validate() error {
	return dara.Validate(s)
}
