// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssignedEmpId(v string) *LeadsListRequest
	GetAssignedEmpId() *string
	SetBusinessRelationType(v int32) *LeadsListRequest
	GetBusinessRelationType() *int32
	SetCustomerName(v string) *LeadsListRequest
	GetCustomerName() *string
	SetGmtCreateEnd(v int64) *LeadsListRequest
	GetGmtCreateEnd() *int64
	SetGmtCreateStart(v int64) *LeadsListRequest
	GetGmtCreateStart() *int64
	SetGmtProtectionEndEnd(v int64) *LeadsListRequest
	GetGmtProtectionEndEnd() *int64
	SetGmtProtectionEndStart(v int64) *LeadsListRequest
	GetGmtProtectionEndStart() *int64
	SetLeadsName(v string) *LeadsListRequest
	GetLeadsName() *string
	SetLeadsStatus(v int32) *LeadsListRequest
	GetLeadsStatus() *int32
	SetLeadsTag(v string) *LeadsListRequest
	GetLeadsTag() *string
	SetOrderDirection(v string) *LeadsListRequest
	GetOrderDirection() *string
	SetOrderField(v string) *LeadsListRequest
	GetOrderField() *string
	SetPageNo(v int32) *LeadsListRequest
	GetPageNo() *int32
	SetPageSize(v int32) *LeadsListRequest
	GetPageSize() *int32
}

type LeadsListRequest struct {
	// The ID of the assigned employee. Only exact match is supported.
	//
	// example:
	//
	// 234322
	AssignedEmpId *string `json:"AssignedEmpId,omitempty" xml:"AssignedEmpId,omitempty"`
	// The account association type. Valid values:
	//
	// - 1: Cloud lead
	//
	// - 2: MaaS lead
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The customer name. Fuzzy match is supported.
	//
	// example:
	//
	// XXXX有限公司
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The end of the creation time range. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1796731012000
	GmtCreateEnd *int64 `json:"GmtCreateEnd,omitempty" xml:"GmtCreateEnd,omitempty"`
	// The start of the creation time range. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1796731012000
	GmtCreateStart *int64 `json:"GmtCreateStart,omitempty" xml:"GmtCreateStart,omitempty"`
	// The end of the protection period expiration time range. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1796731012000
	GmtProtectionEndEnd *int64 `json:"GmtProtectionEndEnd,omitempty" xml:"GmtProtectionEndEnd,omitempty"`
	// The start of the protection period expiration time range. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1796731012000
	GmtProtectionEndStart *int64 `json:"GmtProtectionEndStart,omitempty" xml:"GmtProtectionEndStart,omitempty"`
	// The lead name. Fuzzy match is supported.
	//
	// example:
	//
	// MaaS-近30天在百炼有较多调用次数-企业
	LeadsName *string `json:"LeadsName,omitempty" xml:"LeadsName,omitempty"`
	// The lead status. Valid values:
	//
	// - 1: Pending
	//
	// - 2: Following up
	//
	// - 3: Not interested
	//
	// - 4: Interested
	//
	// example:
	//
	// 2
	LeadsStatus *int32 `json:"LeadsStatus,omitempty" xml:"LeadsStatus,omitempty"`
	// The lead tag. Only exact match is supported.
	//
	// example:
	//
	// Maas
	LeadsTag *string `json:"LeadsTag,omitempty" xml:"LeadsTag,omitempty"`
	// The sort order. Valid values: ASC and DESC.
	//
	// example:
	//
	// DESC
	OrderDirection *string `json:"OrderDirection,omitempty" xml:"OrderDirection,omitempty"`
	// The field used for sorting. Supported fields: gmtCreate, gmtProtectionEnd, and gmtLastOperate.
	//
	// example:
	//
	// GmtCreate
	OrderField *string `json:"OrderField,omitempty" xml:"OrderField,omitempty"`
	// The page number. Pages start from 1.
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

func (s LeadsListRequest) String() string {
	return dara.Prettify(s)
}

func (s LeadsListRequest) GoString() string {
	return s.String()
}

func (s *LeadsListRequest) GetAssignedEmpId() *string {
	return s.AssignedEmpId
}

func (s *LeadsListRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *LeadsListRequest) GetCustomerName() *string {
	return s.CustomerName
}

func (s *LeadsListRequest) GetGmtCreateEnd() *int64 {
	return s.GmtCreateEnd
}

func (s *LeadsListRequest) GetGmtCreateStart() *int64 {
	return s.GmtCreateStart
}

func (s *LeadsListRequest) GetGmtProtectionEndEnd() *int64 {
	return s.GmtProtectionEndEnd
}

func (s *LeadsListRequest) GetGmtProtectionEndStart() *int64 {
	return s.GmtProtectionEndStart
}

func (s *LeadsListRequest) GetLeadsName() *string {
	return s.LeadsName
}

func (s *LeadsListRequest) GetLeadsStatus() *int32 {
	return s.LeadsStatus
}

func (s *LeadsListRequest) GetLeadsTag() *string {
	return s.LeadsTag
}

func (s *LeadsListRequest) GetOrderDirection() *string {
	return s.OrderDirection
}

func (s *LeadsListRequest) GetOrderField() *string {
	return s.OrderField
}

func (s *LeadsListRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *LeadsListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *LeadsListRequest) SetAssignedEmpId(v string) *LeadsListRequest {
	s.AssignedEmpId = &v
	return s
}

func (s *LeadsListRequest) SetBusinessRelationType(v int32) *LeadsListRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *LeadsListRequest) SetCustomerName(v string) *LeadsListRequest {
	s.CustomerName = &v
	return s
}

func (s *LeadsListRequest) SetGmtCreateEnd(v int64) *LeadsListRequest {
	s.GmtCreateEnd = &v
	return s
}

func (s *LeadsListRequest) SetGmtCreateStart(v int64) *LeadsListRequest {
	s.GmtCreateStart = &v
	return s
}

func (s *LeadsListRequest) SetGmtProtectionEndEnd(v int64) *LeadsListRequest {
	s.GmtProtectionEndEnd = &v
	return s
}

func (s *LeadsListRequest) SetGmtProtectionEndStart(v int64) *LeadsListRequest {
	s.GmtProtectionEndStart = &v
	return s
}

func (s *LeadsListRequest) SetLeadsName(v string) *LeadsListRequest {
	s.LeadsName = &v
	return s
}

func (s *LeadsListRequest) SetLeadsStatus(v int32) *LeadsListRequest {
	s.LeadsStatus = &v
	return s
}

func (s *LeadsListRequest) SetLeadsTag(v string) *LeadsListRequest {
	s.LeadsTag = &v
	return s
}

func (s *LeadsListRequest) SetOrderDirection(v string) *LeadsListRequest {
	s.OrderDirection = &v
	return s
}

func (s *LeadsListRequest) SetOrderField(v string) *LeadsListRequest {
	s.OrderField = &v
	return s
}

func (s *LeadsListRequest) SetPageNo(v int32) *LeadsListRequest {
	s.PageNo = &v
	return s
}

func (s *LeadsListRequest) SetPageSize(v int32) *LeadsListRequest {
	s.PageSize = &v
	return s
}

func (s *LeadsListRequest) Validate() error {
	return dara.Validate(s)
}
