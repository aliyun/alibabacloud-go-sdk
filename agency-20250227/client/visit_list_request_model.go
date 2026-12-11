// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVisitListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreatorName(v string) *VisitListRequest
	GetCreatorName() *string
	SetCustomerName(v string) *VisitListRequest
	GetCustomerName() *string
	SetCustomerUid(v int64) *VisitListRequest
	GetCustomerUid() *int64
	SetPageNum(v int32) *VisitListRequest
	GetPageNum() *int32
	SetPageSize(v int32) *VisitListRequest
	GetPageSize() *int32
	SetStatus(v int32) *VisitListRequest
	GetStatus() *int32
	SetVisitBeginDate(v string) *VisitListRequest
	GetVisitBeginDate() *string
	SetVisitEndDate(v string) *VisitListRequest
	GetVisitEndDate() *string
	SetVisitId(v int64) *VisitListRequest
	GetVisitId() *int64
}

type VisitListRequest struct {
	// The name of the visitor.
	//
	// example:
	//
	// abc
	CreatorName *string `json:"CreatorName,omitempty" xml:"CreatorName,omitempty"`
	// The customer name. Fuzzy match is supported. This parameter is optional.
	//
	// example:
	//
	// XXXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The customer UID. This parameter is optional.
	//
	// example:
	//
	// 5625862916391497
	CustomerUid *int64 `json:"CustomerUid,omitempty" xml:"CustomerUid,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries per page. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The status of the visit note.
	//
	// - 2: No note recorded.
	//
	// - 3: Note recorded.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The lower limit of the visit plan start date. Format: yyyy-MM-dd. This parameter is optional.
	//
	// example:
	//
	// 2026-01-01
	VisitBeginDate *string `json:"VisitBeginDate,omitempty" xml:"VisitBeginDate,omitempty"`
	// The upper limit of the visit plan start date. Format: yyyy-MM-dd. This parameter is optional.
	//
	// example:
	//
	// 2026-10-01
	VisitEndDate *string `json:"VisitEndDate,omitempty" xml:"VisitEndDate,omitempty"`
	// The visit ID. Exact match is supported. This parameter is optional.
	//
	// example:
	//
	// 1234
	VisitId *int64 `json:"VisitId,omitempty" xml:"VisitId,omitempty"`
}

func (s VisitListRequest) String() string {
	return dara.Prettify(s)
}

func (s VisitListRequest) GoString() string {
	return s.String()
}

func (s *VisitListRequest) GetCreatorName() *string {
	return s.CreatorName
}

func (s *VisitListRequest) GetCustomerName() *string {
	return s.CustomerName
}

func (s *VisitListRequest) GetCustomerUid() *int64 {
	return s.CustomerUid
}

func (s *VisitListRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *VisitListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *VisitListRequest) GetStatus() *int32 {
	return s.Status
}

func (s *VisitListRequest) GetVisitBeginDate() *string {
	return s.VisitBeginDate
}

func (s *VisitListRequest) GetVisitEndDate() *string {
	return s.VisitEndDate
}

func (s *VisitListRequest) GetVisitId() *int64 {
	return s.VisitId
}

func (s *VisitListRequest) SetCreatorName(v string) *VisitListRequest {
	s.CreatorName = &v
	return s
}

func (s *VisitListRequest) SetCustomerName(v string) *VisitListRequest {
	s.CustomerName = &v
	return s
}

func (s *VisitListRequest) SetCustomerUid(v int64) *VisitListRequest {
	s.CustomerUid = &v
	return s
}

func (s *VisitListRequest) SetPageNum(v int32) *VisitListRequest {
	s.PageNum = &v
	return s
}

func (s *VisitListRequest) SetPageSize(v int32) *VisitListRequest {
	s.PageSize = &v
	return s
}

func (s *VisitListRequest) SetStatus(v int32) *VisitListRequest {
	s.Status = &v
	return s
}

func (s *VisitListRequest) SetVisitBeginDate(v string) *VisitListRequest {
	s.VisitBeginDate = &v
	return s
}

func (s *VisitListRequest) SetVisitEndDate(v string) *VisitListRequest {
	s.VisitEndDate = &v
	return s
}

func (s *VisitListRequest) SetVisitId(v int64) *VisitListRequest {
	s.VisitId = &v
	return s
}

func (s *VisitListRequest) Validate() error {
	return dara.Validate(s)
}
