// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSQLReviewOriginSQLRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOrderActionDetail(v *ListSQLReviewOriginSQLRequestOrderActionDetail) *ListSQLReviewOriginSQLRequest
	GetOrderActionDetail() *ListSQLReviewOriginSQLRequestOrderActionDetail
	SetOrderId(v int64) *ListSQLReviewOriginSQLRequest
	GetOrderId() *int64
	SetTid(v int64) *ListSQLReviewOriginSQLRequest
	GetTid() *int64
}

type ListSQLReviewOriginSQLRequest struct {
	// The ticket parameters (filter conditions).
	OrderActionDetail *ListSQLReviewOriginSQLRequestOrderActionDetail `json:"OrderActionDetail,omitempty" xml:"OrderActionDetail,omitempty" type:"Struct"`
	// The ID of the SQL review ticket. You can call the [CreateSQLReviewOrder](https://help.aliyun.com/document_detail/257777.html) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 903****
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) or [ListUserTenants](https://help.aliyun.com/document_detail/198074.html) operation to obtain this parameter.
	//
	// example:
	//
	// 233***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ListSQLReviewOriginSQLRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSQLReviewOriginSQLRequest) GoString() string {
	return s.String()
}

func (s *ListSQLReviewOriginSQLRequest) GetOrderActionDetail() *ListSQLReviewOriginSQLRequestOrderActionDetail {
	return s.OrderActionDetail
}

func (s *ListSQLReviewOriginSQLRequest) GetOrderId() *int64 {
	return s.OrderId
}

func (s *ListSQLReviewOriginSQLRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ListSQLReviewOriginSQLRequest) SetOrderActionDetail(v *ListSQLReviewOriginSQLRequestOrderActionDetail) *ListSQLReviewOriginSQLRequest {
	s.OrderActionDetail = v
	return s
}

func (s *ListSQLReviewOriginSQLRequest) SetOrderId(v int64) *ListSQLReviewOriginSQLRequest {
	s.OrderId = &v
	return s
}

func (s *ListSQLReviewOriginSQLRequest) SetTid(v int64) *ListSQLReviewOriginSQLRequest {
	s.Tid = &v
	return s
}

func (s *ListSQLReviewOriginSQLRequest) Validate() error {
	if s.OrderActionDetail != nil {
		if err := s.OrderActionDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSQLReviewOriginSQLRequestOrderActionDetail struct {
	// The check result. Valid values:
	//
	// - **new**: waiting for analysis
	//
	// - **unknown**: parsing exception
	//
	// - **check_not_pass**: check failed
	//
	// - **check_pass**: check passed
	//
	// - **force_pass**: manually approved
	//
	// - **force_not_pass**: manually rejected
	//
	// example:
	//
	// check_not_pass
	CheckStatusResult *string `json:"CheckStatusResult,omitempty" xml:"CheckStatusResult,omitempty"`
	// The ID of the reviewed file.
	//
	// example:
	//
	// 85****
	FileId *int64 `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The pagination parameters.
	Page *ListSQLReviewOriginSQLRequestOrderActionDetailPage `json:"Page,omitempty" xml:"Page,omitempty" type:"Struct"`
	// The SQL review optimization suggestions. Valid values:
	//
	// - **MUST_IMPROVE**: must be improved
	//
	// - **POTENTIAL_ISSUE**: potential issue
	//
	// - **SUGGEST_IMPROVE**: suggested improvement
	//
	// - **USE_DMS_TOOLKIT**: use lock-free structure change
	//
	// - **USE_DMS_DML_UNLOCK**: use lock-free data change
	//
	// - **TABLE_INDEX_SUGGEST**: index recommendation
	//
	// example:
	//
	// MUST_IMPROVE
	SQLReviewResult *string `json:"SQLReviewResult,omitempty" xml:"SQLReviewResult,omitempty"`
}

func (s ListSQLReviewOriginSQLRequestOrderActionDetail) String() string {
	return dara.Prettify(s)
}

func (s ListSQLReviewOriginSQLRequestOrderActionDetail) GoString() string {
	return s.String()
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) GetCheckStatusResult() *string {
	return s.CheckStatusResult
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) GetFileId() *int64 {
	return s.FileId
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) GetPage() *ListSQLReviewOriginSQLRequestOrderActionDetailPage {
	return s.Page
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) GetSQLReviewResult() *string {
	return s.SQLReviewResult
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) SetCheckStatusResult(v string) *ListSQLReviewOriginSQLRequestOrderActionDetail {
	s.CheckStatusResult = &v
	return s
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) SetFileId(v int64) *ListSQLReviewOriginSQLRequestOrderActionDetail {
	s.FileId = &v
	return s
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) SetPage(v *ListSQLReviewOriginSQLRequestOrderActionDetailPage) *ListSQLReviewOriginSQLRequestOrderActionDetail {
	s.Page = v
	return s
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) SetSQLReviewResult(v string) *ListSQLReviewOriginSQLRequestOrderActionDetail {
	s.SQLReviewResult = &v
	return s
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetail) Validate() error {
	if s.Page != nil {
		if err := s.Page.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSQLReviewOriginSQLRequestOrderActionDetailPage struct {
	// The number of the page to return.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListSQLReviewOriginSQLRequestOrderActionDetailPage) String() string {
	return dara.Prettify(s)
}

func (s ListSQLReviewOriginSQLRequestOrderActionDetailPage) GoString() string {
	return s.String()
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetailPage) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetailPage) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetailPage) SetPageNumber(v int32) *ListSQLReviewOriginSQLRequestOrderActionDetailPage {
	s.PageNumber = &v
	return s
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetailPage) SetPageSize(v int32) *ListSQLReviewOriginSQLRequestOrderActionDetailPage {
	s.PageSize = &v
	return s
}

func (s *ListSQLReviewOriginSQLRequestOrderActionDetailPage) Validate() error {
	return dara.Validate(s)
}
