// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackSurfaceBillingStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndDate(v int64) *GetAttackSurfaceBillingStatisticsRequest
	GetEndDate() *int64
	SetScene(v []*string) *GetAttackSurfaceBillingStatisticsRequest
	GetScene() []*string
	SetStartDate(v int64) *GetAttackSurfaceBillingStatisticsRequest
	GetStartDate() *int64
}

type GetAttackSurfaceBillingStatisticsRequest struct {
	// The end date for the trend query. The value is a millisecond timestamp that corresponds to 00:00:00 on the specified day. The interval is closed. The default value varies by scenario: yesterday for PostPaidTrendLicense, and today for PostPaidTrendCredits.
	//
	// example:
	//
	// 1798473600000
	EndDate *int64 `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The list of query scenarios. You can specify multiple scenarios at a time. Valid values:
	//
	// - **AssetTotal**: The total number of assets and billable assets.
	//
	// - **PostPaidTrendLicense**: The daily trend of excess usage calculated by asset count.
	//
	// - **PostPaidTrendCredits**: The daily trend of excess usage calculated by credit quota.
	//
	// This parameter is required.
	Scene []*string `json:"Scene,omitempty" xml:"Scene,omitempty" type:"Repeated"`
	// The start date for the trend query. The value is a millisecond timestamp that corresponds to 00:00:00 on the specified day. The interval is closed. Default value: 30 days before today. The maximum time span between StartDate and EndDate is 30 days. If the time span exceeds 30 days, the start date is automatically truncated to 30 days before the end date.
	//
	// example:
	//
	// 1796054400000
	StartDate *int64 `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
}

func (s GetAttackSurfaceBillingStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttackSurfaceBillingStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetAttackSurfaceBillingStatisticsRequest) GetEndDate() *int64 {
	return s.EndDate
}

func (s *GetAttackSurfaceBillingStatisticsRequest) GetScene() []*string {
	return s.Scene
}

func (s *GetAttackSurfaceBillingStatisticsRequest) GetStartDate() *int64 {
	return s.StartDate
}

func (s *GetAttackSurfaceBillingStatisticsRequest) SetEndDate(v int64) *GetAttackSurfaceBillingStatisticsRequest {
	s.EndDate = &v
	return s
}

func (s *GetAttackSurfaceBillingStatisticsRequest) SetScene(v []*string) *GetAttackSurfaceBillingStatisticsRequest {
	s.Scene = v
	return s
}

func (s *GetAttackSurfaceBillingStatisticsRequest) SetStartDate(v int64) *GetAttackSurfaceBillingStatisticsRequest {
	s.StartDate = &v
	return s
}

func (s *GetAttackSurfaceBillingStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
