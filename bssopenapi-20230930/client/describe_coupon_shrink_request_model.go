// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCouponShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCouponId(v int64) *DescribeCouponShrinkRequest
	GetCouponId() *int64
	SetCouponNo(v string) *DescribeCouponShrinkRequest
	GetCouponNo() *string
	SetCouponTemplateIdListShrink(v string) *DescribeCouponShrinkRequest
	GetCouponTemplateIdListShrink() *string
	SetCouponType(v string) *DescribeCouponShrinkRequest
	GetCouponType() *string
	SetCurrentPage(v int32) *DescribeCouponShrinkRequest
	GetCurrentPage() *int32
	SetEcIdAccountIdsShrink(v string) *DescribeCouponShrinkRequest
	GetEcIdAccountIdsShrink() *string
	SetEffectiveEndTime(v int64) *DescribeCouponShrinkRequest
	GetEffectiveEndTime() *int64
	SetEffectiveStartTime(v int64) *DescribeCouponShrinkRequest
	GetEffectiveStartTime() *int64
	SetExpireEndDate(v int64) *DescribeCouponShrinkRequest
	GetExpireEndDate() *int64
	SetExpireStartDate(v int64) *DescribeCouponShrinkRequest
	GetExpireStartDate() *int64
	SetIncludeShare(v bool) *DescribeCouponShrinkRequest
	GetIncludeShare() *bool
	SetMaxResults(v int32) *DescribeCouponShrinkRequest
	GetMaxResults() *int32
	SetNbid(v string) *DescribeCouponShrinkRequest
	GetNbid() *string
	SetNextToken(v string) *DescribeCouponShrinkRequest
	GetNextToken() *string
	SetPageSize(v int32) *DescribeCouponShrinkRequest
	GetPageSize() *int32
	SetProductCode(v string) *DescribeCouponShrinkRequest
	GetProductCode() *string
	SetStatus(v string) *DescribeCouponShrinkRequest
	GetStatus() *string
}

type DescribeCouponShrinkRequest struct {
	// The coupon ID.
	//
	// example:
	//
	// 351430260343
	CouponId *int64 `json:"CouponId,omitempty" xml:"CouponId,omitempty"`
	// The coupon code.
	//
	// example:
	//
	// 554863270150
	CouponNo *string `json:"CouponNo,omitempty" xml:"CouponNo,omitempty"`
	// The list of coupon template IDs.
	CouponTemplateIdListShrink *string `json:"CouponTemplateIdList,omitempty" xml:"CouponTemplateIdList,omitempty"`
	// The coupon type.
	//
	// example:
	//
	// CERTAIN
	CouponType *string `json:"CouponType,omitempty" xml:"CouponType,omitempty"`
	// The current page number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The list of enterprises and accounts. If this parameter is left empty, the coupons of the current account are queried.
	EcIdAccountIdsShrink *string `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty"`
	// The effective end time, specified as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1708423156000
	EffectiveEndTime *int64 `json:"EffectiveEndTime,omitempty" xml:"EffectiveEndTime,omitempty"`
	// The effective start time, specified as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1684750028000
	EffectiveStartTime *int64 `json:"EffectiveStartTime,omitempty" xml:"EffectiveStartTime,omitempty"`
	// The expiration end time, specified as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1708423156000
	ExpireEndDate *int64 `json:"ExpireEndDate,omitempty" xml:"ExpireEndDate,omitempty"`
	// The expiration start time, specified as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1684750028000
	ExpireStartDate *int64 `json:"ExpireStartDate,omitempty" xml:"ExpireStartDate,omitempty"`
	// Specifies whether to include shared coupons.
	IncludeShare *bool `json:"IncludeShare,omitempty" xml:"IncludeShare,omitempty"`
	// The maximum number of entries to return for a single query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The level-1 site information.
	//
	// example:
	//
	// 2684201000001
	Nbid *string `json:"Nbid,omitempty" xml:"Nbid,omitempty"`
	// The token used to start the next query. If this parameter is left empty, no more pages exist.
	//
	// example:
	//
	// 1
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of items per page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The product code.
	//
	// example:
	//
	// sfm
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The status.
	//
	// example:
	//
	// AVAILABLE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeCouponShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCouponShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeCouponShrinkRequest) GetCouponId() *int64 {
	return s.CouponId
}

func (s *DescribeCouponShrinkRequest) GetCouponNo() *string {
	return s.CouponNo
}

func (s *DescribeCouponShrinkRequest) GetCouponTemplateIdListShrink() *string {
	return s.CouponTemplateIdListShrink
}

func (s *DescribeCouponShrinkRequest) GetCouponType() *string {
	return s.CouponType
}

func (s *DescribeCouponShrinkRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeCouponShrinkRequest) GetEcIdAccountIdsShrink() *string {
	return s.EcIdAccountIdsShrink
}

func (s *DescribeCouponShrinkRequest) GetEffectiveEndTime() *int64 {
	return s.EffectiveEndTime
}

func (s *DescribeCouponShrinkRequest) GetEffectiveStartTime() *int64 {
	return s.EffectiveStartTime
}

func (s *DescribeCouponShrinkRequest) GetExpireEndDate() *int64 {
	return s.ExpireEndDate
}

func (s *DescribeCouponShrinkRequest) GetExpireStartDate() *int64 {
	return s.ExpireStartDate
}

func (s *DescribeCouponShrinkRequest) GetIncludeShare() *bool {
	return s.IncludeShare
}

func (s *DescribeCouponShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeCouponShrinkRequest) GetNbid() *string {
	return s.Nbid
}

func (s *DescribeCouponShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeCouponShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeCouponShrinkRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *DescribeCouponShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeCouponShrinkRequest) SetCouponId(v int64) *DescribeCouponShrinkRequest {
	s.CouponId = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetCouponNo(v string) *DescribeCouponShrinkRequest {
	s.CouponNo = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetCouponTemplateIdListShrink(v string) *DescribeCouponShrinkRequest {
	s.CouponTemplateIdListShrink = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetCouponType(v string) *DescribeCouponShrinkRequest {
	s.CouponType = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetCurrentPage(v int32) *DescribeCouponShrinkRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetEcIdAccountIdsShrink(v string) *DescribeCouponShrinkRequest {
	s.EcIdAccountIdsShrink = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetEffectiveEndTime(v int64) *DescribeCouponShrinkRequest {
	s.EffectiveEndTime = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetEffectiveStartTime(v int64) *DescribeCouponShrinkRequest {
	s.EffectiveStartTime = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetExpireEndDate(v int64) *DescribeCouponShrinkRequest {
	s.ExpireEndDate = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetExpireStartDate(v int64) *DescribeCouponShrinkRequest {
	s.ExpireStartDate = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetIncludeShare(v bool) *DescribeCouponShrinkRequest {
	s.IncludeShare = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetMaxResults(v int32) *DescribeCouponShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetNbid(v string) *DescribeCouponShrinkRequest {
	s.Nbid = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetNextToken(v string) *DescribeCouponShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetPageSize(v int32) *DescribeCouponShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetProductCode(v string) *DescribeCouponShrinkRequest {
	s.ProductCode = &v
	return s
}

func (s *DescribeCouponShrinkRequest) SetStatus(v string) *DescribeCouponShrinkRequest {
	s.Status = &v
	return s
}

func (s *DescribeCouponShrinkRequest) Validate() error {
	return dara.Validate(s)
}
