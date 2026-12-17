// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceListShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *IntelligenceListShrinkRequest
	GetAccountName() *string
	SetBusinessRelationType(v int32) *IntelligenceListShrinkRequest
	GetBusinessRelationType() *int32
	SetCustomerName(v string) *IntelligenceListShrinkRequest
	GetCustomerName() *string
	SetEmployeeAccountName(v string) *IntelligenceListShrinkRequest
	GetEmployeeAccountName() *string
	SetFollowDaysMax(v int32) *IntelligenceListShrinkRequest
	GetFollowDaysMax() *int32
	SetFollowDaysMin(v int32) *IntelligenceListShrinkRequest
	GetFollowDaysMin() *int32
	SetGmtCreateEnd(v string) *IntelligenceListShrinkRequest
	GetGmtCreateEnd() *string
	SetGmtCreateStart(v string) *IntelligenceListShrinkRequest
	GetGmtCreateStart() *string
	SetIntelligenceName(v string) *IntelligenceListShrinkRequest
	GetIntelligenceName() *string
	SetIntelligenceStatusListShrink(v string) *IntelligenceListShrinkRequest
	GetIntelligenceStatusListShrink() *string
	SetOrderDirection(v string) *IntelligenceListShrinkRequest
	GetOrderDirection() *string
	SetOrderField(v string) *IntelligenceListShrinkRequest
	GetOrderField() *string
	SetPageNo(v int32) *IntelligenceListShrinkRequest
	GetPageNo() *int32
	SetPageSize(v int32) *IntelligenceListShrinkRequest
	GetPageSize() *int32
}

type IntelligenceListShrinkRequest struct {
	// The customer logon name. Exact match is supported. The system first queries the corresponding UID based on the logon name and then filters the list based on the UID.
	//
	// example:
	//
	// tradesecond
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The account relation type filter. Valid values: 1 (Cloud relation) and 2 (MaaS relation).
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The customer name. Fuzzy match is supported.
	//
	// example:
	//
	// XXXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The account name of the follow-up employee. Exact match is supported. Returns customers directly followed up by this employee and that the caller has permission to view.
	//
	// example:
	//
	// abc
	EmployeeAccountName *string `json:"EmployeeAccountName,omitempty" xml:"EmployeeAccountName,omitempty"`
	// The maximum follow-up duration in business days. This parameter takes effect only for groups that are being followed up. Only groups with a follow-up duration less than or equal to this value are returned.
	//
	// example:
	//
	// 7
	FollowDaysMax *int32 `json:"FollowDaysMax,omitempty" xml:"FollowDaysMax,omitempty"`
	// The minimum follow-up duration in business days. This parameter takes effect only for groups that are being followed up. Only groups with a follow-up duration greater than or equal to this value are returned.
	//
	// example:
	//
	// 1
	FollowDaysMin *int32 `json:"FollowDaysMin,omitempty" xml:"FollowDaysMin,omitempty"`
	// The end time of the group creation time range. The value is inclusive. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-11-01
	GmtCreateEnd *string `json:"GmtCreateEnd,omitempty" xml:"GmtCreateEnd,omitempty"`
	// The start time of the group creation time range. The value is inclusive. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-10-01
	GmtCreateStart *string `json:"GmtCreateStart,omitempty" xml:"GmtCreateStart,omitempty"`
	// The intelligence name. Fuzzy match is supported. If any intelligence name in a group matches, the group is returned.
	//
	// example:
	//
	// Customers with insufficient MaaS-Qoder seats - Enterprise
	IntelligenceName *string `json:"IntelligenceName,omitempty" xml:"IntelligenceName,omitempty"`
	// The group status filter. Multiple values are supported and evaluated as a union. Valid values: 1 (Unprocessed), 2 (Following up), 3 (No intention), 4 (Interested), and 5 (Invalid).
	//
	// example:
	//
	// [1,2]
	IntelligenceStatusListShrink *string `json:"IntelligenceStatusList,omitempty" xml:"IntelligenceStatusList,omitempty"`
	// The sort direction. This parameter takes effect only when OrderField is set to followDays. Valid value: asc (ascending order of follow-up duration, with the shortest duration first).
	//
	// example:
	//
	// desc
	OrderDirection *string `json:"OrderDirection,omitempty" xml:"OrderDirection,omitempty"`
	// The sort field. Default value: latest (descending order of the latest intelligence time). You can also sort by follow-up duration by setting this parameter to followDays.
	//
	// example:
	//
	// followDays
	OrderField *string `json:"OrderField,omitempty" xml:"OrderField,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Default value: 20.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s IntelligenceListShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceListShrinkRequest) GoString() string {
	return s.String()
}

func (s *IntelligenceListShrinkRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *IntelligenceListShrinkRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *IntelligenceListShrinkRequest) GetCustomerName() *string {
	return s.CustomerName
}

func (s *IntelligenceListShrinkRequest) GetEmployeeAccountName() *string {
	return s.EmployeeAccountName
}

func (s *IntelligenceListShrinkRequest) GetFollowDaysMax() *int32 {
	return s.FollowDaysMax
}

func (s *IntelligenceListShrinkRequest) GetFollowDaysMin() *int32 {
	return s.FollowDaysMin
}

func (s *IntelligenceListShrinkRequest) GetGmtCreateEnd() *string {
	return s.GmtCreateEnd
}

func (s *IntelligenceListShrinkRequest) GetGmtCreateStart() *string {
	return s.GmtCreateStart
}

func (s *IntelligenceListShrinkRequest) GetIntelligenceName() *string {
	return s.IntelligenceName
}

func (s *IntelligenceListShrinkRequest) GetIntelligenceStatusListShrink() *string {
	return s.IntelligenceStatusListShrink
}

func (s *IntelligenceListShrinkRequest) GetOrderDirection() *string {
	return s.OrderDirection
}

func (s *IntelligenceListShrinkRequest) GetOrderField() *string {
	return s.OrderField
}

func (s *IntelligenceListShrinkRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *IntelligenceListShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *IntelligenceListShrinkRequest) SetAccountName(v string) *IntelligenceListShrinkRequest {
	s.AccountName = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetBusinessRelationType(v int32) *IntelligenceListShrinkRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetCustomerName(v string) *IntelligenceListShrinkRequest {
	s.CustomerName = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetEmployeeAccountName(v string) *IntelligenceListShrinkRequest {
	s.EmployeeAccountName = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetFollowDaysMax(v int32) *IntelligenceListShrinkRequest {
	s.FollowDaysMax = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetFollowDaysMin(v int32) *IntelligenceListShrinkRequest {
	s.FollowDaysMin = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetGmtCreateEnd(v string) *IntelligenceListShrinkRequest {
	s.GmtCreateEnd = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetGmtCreateStart(v string) *IntelligenceListShrinkRequest {
	s.GmtCreateStart = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetIntelligenceName(v string) *IntelligenceListShrinkRequest {
	s.IntelligenceName = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetIntelligenceStatusListShrink(v string) *IntelligenceListShrinkRequest {
	s.IntelligenceStatusListShrink = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetOrderDirection(v string) *IntelligenceListShrinkRequest {
	s.OrderDirection = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetOrderField(v string) *IntelligenceListShrinkRequest {
	s.OrderField = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetPageNo(v int32) *IntelligenceListShrinkRequest {
	s.PageNo = &v
	return s
}

func (s *IntelligenceListShrinkRequest) SetPageSize(v int32) *IntelligenceListShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *IntelligenceListShrinkRequest) Validate() error {
	return dara.Validate(s)
}
