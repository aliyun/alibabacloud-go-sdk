// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerReportListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplyType(v int32) *GetCustomerReportListRequest
	GetApplyType() *int32
	SetBusinessRelationType(v int32) *GetCustomerReportListRequest
	GetBusinessRelationType() *int32
	SetCustomerAccount(v string) *GetCustomerReportListRequest
	GetCustomerAccount() *string
	SetCustomerPk(v int64) *GetCustomerReportListRequest
	GetCustomerPk() *int64
	SetPageNum(v int32) *GetCustomerReportListRequest
	GetPageNum() *int32
	SetPageSize(v int32) *GetCustomerReportListRequest
	GetPageSize() *int32
	SetReportInvalidTimeEnd(v int64) *GetCustomerReportListRequest
	GetReportInvalidTimeEnd() *int64
	SetReportInvalidTimeStart(v int64) *GetCustomerReportListRequest
	GetReportInvalidTimeStart() *int64
	SetReportName(v string) *GetCustomerReportListRequest
	GetReportName() *string
	SetReportStatus(v int32) *GetCustomerReportListRequest
	GetReportStatus() *int32
	SetReportTimeEnd(v int64) *GetCustomerReportListRequest
	GetReportTimeEnd() *int64
	SetReportTimeStart(v int64) *GetCustomerReportListRequest
	GetReportTimeStart() *int64
	SetSceneType(v int32) *GetCustomerReportListRequest
	GetSceneType() *int32
	SetSubmittedByAccount(v string) *GetCustomerReportListRequest
	GetSubmittedByAccount() *string
	SetSubmittedByName(v string) *GetCustomerReportListRequest
	GetSubmittedByName() *string
}

type GetCustomerReportListRequest struct {
	// The application type. Valid values:
	//
	// - 1: Customer registration.
	//
	// - 2: Multi-account association.
	//
	// - 3: QR code registration.
	//
	// example:
	//
	// 1
	ApplyType *int32 `json:"ApplyType,omitempty" xml:"ApplyType,omitempty"`
	// The account association type. Valid values:
	//
	// - 1: Cloud association.
	//
	// - 2: MaaS association.
	//
	// - 3: Cloud and MaaS association.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The customer account.
	//
	// example:
	//
	// test_123
	CustomerAccount *string `json:"CustomerAccount,omitempty" xml:"CustomerAccount,omitempty"`
	// The account ID (customer UID).
	//
	// example:
	//
	// 123456
	CustomerPk *int64 `json:"CustomerPk,omitempty" xml:"CustomerPk,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 20.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The end time of the registration invalidation. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1741008566000
	ReportInvalidTimeEnd *int64 `json:"ReportInvalidTimeEnd,omitempty" xml:"ReportInvalidTimeEnd,omitempty"`
	// The start time of the registration invalidation. The value is a millisecond timestamp and cannot be later than the end time.
	//
	// example:
	//
	// 1727789348000
	ReportInvalidTimeStart *int64 `json:"ReportInvalidTimeStart,omitempty" xml:"ReportInvalidTimeStart,omitempty"`
	// The name of the registration.
	//
	// example:
	//
	// Zhang San customer registration
	ReportName *string `json:"ReportName,omitempty" xml:"ReportName,omitempty"`
	// The registration status. Valid values:
	//
	// - 1: Applied.
	//
	// - 2: Invalidated.
	//
	// - 3: Associated.
	//
	// - 4: Registered.
	//
	// example:
	//
	// 1
	ReportStatus *int32 `json:"ReportStatus,omitempty" xml:"ReportStatus,omitempty"`
	// The end time of the registration. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1741008566000
	ReportTimeEnd *int64 `json:"ReportTimeEnd,omitempty" xml:"ReportTimeEnd,omitempty"`
	// The start time of the registration. The value is a millisecond timestamp and cannot be later than the end time.
	//
	// example:
	//
	// 1727789348000
	ReportTimeStart *int64 `json:"ReportTimeStart,omitempty" xml:"ReportTimeStart,omitempty"`
	// The registration type. Valid values:
	//
	// - 1: Purely new (for cloud association or MaaS association).
	//
	// - 2: Public pool without consumption (for cloud association) or customer with an existing account (for MaaS association).
	//
	// - 3: Public pool with consumption (for cloud association).
	//
	// example:
	//
	// 1
	SceneType *int32 `json:"SceneType,omitempty" xml:"SceneType,omitempty"`
	// The account of the submitter. Exact match is supported.
	//
	// example:
	//
	// test_123
	SubmittedByAccount *string `json:"SubmittedByAccount,omitempty" xml:"SubmittedByAccount,omitempty"`
	// The name of the submitter. Fuzzy match is supported.
	//
	// example:
	//
	// Zhang San
	SubmittedByName *string `json:"SubmittedByName,omitempty" xml:"SubmittedByName,omitempty"`
}

func (s GetCustomerReportListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerReportListRequest) GoString() string {
	return s.String()
}

func (s *GetCustomerReportListRequest) GetApplyType() *int32 {
	return s.ApplyType
}

func (s *GetCustomerReportListRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetCustomerReportListRequest) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetCustomerReportListRequest) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetCustomerReportListRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetCustomerReportListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetCustomerReportListRequest) GetReportInvalidTimeEnd() *int64 {
	return s.ReportInvalidTimeEnd
}

func (s *GetCustomerReportListRequest) GetReportInvalidTimeStart() *int64 {
	return s.ReportInvalidTimeStart
}

func (s *GetCustomerReportListRequest) GetReportName() *string {
	return s.ReportName
}

func (s *GetCustomerReportListRequest) GetReportStatus() *int32 {
	return s.ReportStatus
}

func (s *GetCustomerReportListRequest) GetReportTimeEnd() *int64 {
	return s.ReportTimeEnd
}

func (s *GetCustomerReportListRequest) GetReportTimeStart() *int64 {
	return s.ReportTimeStart
}

func (s *GetCustomerReportListRequest) GetSceneType() *int32 {
	return s.SceneType
}

func (s *GetCustomerReportListRequest) GetSubmittedByAccount() *string {
	return s.SubmittedByAccount
}

func (s *GetCustomerReportListRequest) GetSubmittedByName() *string {
	return s.SubmittedByName
}

func (s *GetCustomerReportListRequest) SetApplyType(v int32) *GetCustomerReportListRequest {
	s.ApplyType = &v
	return s
}

func (s *GetCustomerReportListRequest) SetBusinessRelationType(v int32) *GetCustomerReportListRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *GetCustomerReportListRequest) SetCustomerAccount(v string) *GetCustomerReportListRequest {
	s.CustomerAccount = &v
	return s
}

func (s *GetCustomerReportListRequest) SetCustomerPk(v int64) *GetCustomerReportListRequest {
	s.CustomerPk = &v
	return s
}

func (s *GetCustomerReportListRequest) SetPageNum(v int32) *GetCustomerReportListRequest {
	s.PageNum = &v
	return s
}

func (s *GetCustomerReportListRequest) SetPageSize(v int32) *GetCustomerReportListRequest {
	s.PageSize = &v
	return s
}

func (s *GetCustomerReportListRequest) SetReportInvalidTimeEnd(v int64) *GetCustomerReportListRequest {
	s.ReportInvalidTimeEnd = &v
	return s
}

func (s *GetCustomerReportListRequest) SetReportInvalidTimeStart(v int64) *GetCustomerReportListRequest {
	s.ReportInvalidTimeStart = &v
	return s
}

func (s *GetCustomerReportListRequest) SetReportName(v string) *GetCustomerReportListRequest {
	s.ReportName = &v
	return s
}

func (s *GetCustomerReportListRequest) SetReportStatus(v int32) *GetCustomerReportListRequest {
	s.ReportStatus = &v
	return s
}

func (s *GetCustomerReportListRequest) SetReportTimeEnd(v int64) *GetCustomerReportListRequest {
	s.ReportTimeEnd = &v
	return s
}

func (s *GetCustomerReportListRequest) SetReportTimeStart(v int64) *GetCustomerReportListRequest {
	s.ReportTimeStart = &v
	return s
}

func (s *GetCustomerReportListRequest) SetSceneType(v int32) *GetCustomerReportListRequest {
	s.SceneType = &v
	return s
}

func (s *GetCustomerReportListRequest) SetSubmittedByAccount(v string) *GetCustomerReportListRequest {
	s.SubmittedByAccount = &v
	return s
}

func (s *GetCustomerReportListRequest) SetSubmittedByName(v string) *GetCustomerReportListRequest {
	s.SubmittedByName = &v
	return s
}

func (s *GetCustomerReportListRequest) Validate() error {
	return dara.Validate(s)
}
