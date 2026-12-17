// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *IntelligenceListRequest
	GetAccountName() *string
	SetBusinessRelationType(v int32) *IntelligenceListRequest
	GetBusinessRelationType() *int32
	SetCustomerName(v string) *IntelligenceListRequest
	GetCustomerName() *string
	SetEmployeeAccountName(v string) *IntelligenceListRequest
	GetEmployeeAccountName() *string
	SetFollowDaysMax(v int32) *IntelligenceListRequest
	GetFollowDaysMax() *int32
	SetFollowDaysMin(v int32) *IntelligenceListRequest
	GetFollowDaysMin() *int32
	SetGmtCreateEnd(v string) *IntelligenceListRequest
	GetGmtCreateEnd() *string
	SetGmtCreateStart(v string) *IntelligenceListRequest
	GetGmtCreateStart() *string
	SetIntelligenceName(v string) *IntelligenceListRequest
	GetIntelligenceName() *string
	SetIntelligenceStatusList(v []*int32) *IntelligenceListRequest
	GetIntelligenceStatusList() []*int32
	SetOrderDirection(v string) *IntelligenceListRequest
	GetOrderDirection() *string
	SetOrderField(v string) *IntelligenceListRequest
	GetOrderField() *string
	SetPageNo(v int32) *IntelligenceListRequest
	GetPageNo() *int32
	SetPageSize(v int32) *IntelligenceListRequest
	GetPageSize() *int32
}

type IntelligenceListRequest struct {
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
	IntelligenceStatusList []*int32 `json:"IntelligenceStatusList,omitempty" xml:"IntelligenceStatusList,omitempty" type:"Repeated"`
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

func (s IntelligenceListRequest) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceListRequest) GoString() string {
	return s.String()
}

func (s *IntelligenceListRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *IntelligenceListRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *IntelligenceListRequest) GetCustomerName() *string {
	return s.CustomerName
}

func (s *IntelligenceListRequest) GetEmployeeAccountName() *string {
	return s.EmployeeAccountName
}

func (s *IntelligenceListRequest) GetFollowDaysMax() *int32 {
	return s.FollowDaysMax
}

func (s *IntelligenceListRequest) GetFollowDaysMin() *int32 {
	return s.FollowDaysMin
}

func (s *IntelligenceListRequest) GetGmtCreateEnd() *string {
	return s.GmtCreateEnd
}

func (s *IntelligenceListRequest) GetGmtCreateStart() *string {
	return s.GmtCreateStart
}

func (s *IntelligenceListRequest) GetIntelligenceName() *string {
	return s.IntelligenceName
}

func (s *IntelligenceListRequest) GetIntelligenceStatusList() []*int32 {
	return s.IntelligenceStatusList
}

func (s *IntelligenceListRequest) GetOrderDirection() *string {
	return s.OrderDirection
}

func (s *IntelligenceListRequest) GetOrderField() *string {
	return s.OrderField
}

func (s *IntelligenceListRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *IntelligenceListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *IntelligenceListRequest) SetAccountName(v string) *IntelligenceListRequest {
	s.AccountName = &v
	return s
}

func (s *IntelligenceListRequest) SetBusinessRelationType(v int32) *IntelligenceListRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *IntelligenceListRequest) SetCustomerName(v string) *IntelligenceListRequest {
	s.CustomerName = &v
	return s
}

func (s *IntelligenceListRequest) SetEmployeeAccountName(v string) *IntelligenceListRequest {
	s.EmployeeAccountName = &v
	return s
}

func (s *IntelligenceListRequest) SetFollowDaysMax(v int32) *IntelligenceListRequest {
	s.FollowDaysMax = &v
	return s
}

func (s *IntelligenceListRequest) SetFollowDaysMin(v int32) *IntelligenceListRequest {
	s.FollowDaysMin = &v
	return s
}

func (s *IntelligenceListRequest) SetGmtCreateEnd(v string) *IntelligenceListRequest {
	s.GmtCreateEnd = &v
	return s
}

func (s *IntelligenceListRequest) SetGmtCreateStart(v string) *IntelligenceListRequest {
	s.GmtCreateStart = &v
	return s
}

func (s *IntelligenceListRequest) SetIntelligenceName(v string) *IntelligenceListRequest {
	s.IntelligenceName = &v
	return s
}

func (s *IntelligenceListRequest) SetIntelligenceStatusList(v []*int32) *IntelligenceListRequest {
	s.IntelligenceStatusList = v
	return s
}

func (s *IntelligenceListRequest) SetOrderDirection(v string) *IntelligenceListRequest {
	s.OrderDirection = &v
	return s
}

func (s *IntelligenceListRequest) SetOrderField(v string) *IntelligenceListRequest {
	s.OrderField = &v
	return s
}

func (s *IntelligenceListRequest) SetPageNo(v int32) *IntelligenceListRequest {
	s.PageNo = &v
	return s
}

func (s *IntelligenceListRequest) SetPageSize(v int32) *IntelligenceListRequest {
	s.PageSize = &v
	return s
}

func (s *IntelligenceListRequest) Validate() error {
	return dara.Validate(s)
}
