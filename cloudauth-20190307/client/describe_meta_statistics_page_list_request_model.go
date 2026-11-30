// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetaStatisticsPageListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApi(v string) *DescribeMetaStatisticsPageListRequest
	GetApi() *string
	SetCurrentPage(v int32) *DescribeMetaStatisticsPageListRequest
	GetCurrentPage() *int32
	SetEndDate(v int64) *DescribeMetaStatisticsPageListRequest
	GetEndDate() *int64
	SetPageSize(v int32) *DescribeMetaStatisticsPageListRequest
	GetPageSize() *int32
	SetStartDate(v int64) *DescribeMetaStatisticsPageListRequest
	GetStartDate() *int64
}

type DescribeMetaStatisticsPageListRequest struct {
	// The product API. Valid values:
	//
	// - **ID_CARD_2_META**: Two-element verification for ID cards.
	//
	// - **ID_PERIOD**: Validity period verification for ID cards.
	//
	// - **MOBILE_ONLINE_LENGTH**: Mobile number in-network duration.
	//
	// - **MOBILE_ONLINE_STATUS**: Mobile number in-network status.
	//
	// - **MOBILE_3_META_SIMPLE**: Simplified three-element verification for mobile numbers.
	//
	// - **MOBILE_3_META**: Detailed three-element verification for mobile numbers.
	//
	// - **MOBILE_2_META**: Two-element verification for mobile numbers.
	//
	// - **BANK_CARD_N_META**: Detailed verification for bank cards.
	//
	// - **MOBILE_DETECT**: Mobile number detection.
	//
	// - **VEHICLE_N_META**: Enhanced element verification for vehicles.
	//
	// - **VEHICLE_PENTA_INFO**: Five-element information recognition for vehicles.
	//
	// - **VEHICLE_LICENSE_INFO**: Vehicle information recognition.
	//
	// - **VEHICLE_INSURE_DATE**: Vehicle insurance date query.
	//
	// - **VEHICLE_CHECK**: Element verification for vehicles.
	//
	// This parameter is required.
	//
	// example:
	//
	// ID_PERIOD
	Api *string `json:"Api,omitempty" xml:"Api,omitempty"`
	// The current page number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time of the query. The value is a UNIX timestamp.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1737561599999
	EndDate *int64 `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The number of entries per page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the query. The timestamp is in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1760112000000
	StartDate *int64 `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
}

func (s DescribeMetaStatisticsPageListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetaStatisticsPageListRequest) GoString() string {
	return s.String()
}

func (s *DescribeMetaStatisticsPageListRequest) GetApi() *string {
	return s.Api
}

func (s *DescribeMetaStatisticsPageListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeMetaStatisticsPageListRequest) GetEndDate() *int64 {
	return s.EndDate
}

func (s *DescribeMetaStatisticsPageListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeMetaStatisticsPageListRequest) GetStartDate() *int64 {
	return s.StartDate
}

func (s *DescribeMetaStatisticsPageListRequest) SetApi(v string) *DescribeMetaStatisticsPageListRequest {
	s.Api = &v
	return s
}

func (s *DescribeMetaStatisticsPageListRequest) SetCurrentPage(v int32) *DescribeMetaStatisticsPageListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeMetaStatisticsPageListRequest) SetEndDate(v int64) *DescribeMetaStatisticsPageListRequest {
	s.EndDate = &v
	return s
}

func (s *DescribeMetaStatisticsPageListRequest) SetPageSize(v int32) *DescribeMetaStatisticsPageListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeMetaStatisticsPageListRequest) SetStartDate(v int64) *DescribeMetaStatisticsPageListRequest {
	s.StartDate = &v
	return s
}

func (s *DescribeMetaStatisticsPageListRequest) Validate() error {
	return dara.Validate(s)
}
