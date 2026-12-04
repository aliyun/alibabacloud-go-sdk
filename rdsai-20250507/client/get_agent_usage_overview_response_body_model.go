// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentUsageOverviewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAgentUsageOverviewResponseBodyData) *GetAgentUsageOverviewResponseBody
	GetData() *GetAgentUsageOverviewResponseBodyData
	SetRequestId(v string) *GetAgentUsageOverviewResponseBody
	GetRequestId() *string
}

type GetAgentUsageOverviewResponseBody struct {
	// The total settled Credit usage and daily trends for the specified month. Credit values are returned as strings with one decimal place.
	Data *GetAgentUsageOverviewResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 20B57C06-AB61-4A87-9F43-D3AD4399319F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAgentUsageOverviewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageOverviewResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentUsageOverviewResponseBody) GetData() *GetAgentUsageOverviewResponseBodyData {
	return s.Data
}

func (s *GetAgentUsageOverviewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentUsageOverviewResponseBody) SetData(v *GetAgentUsageOverviewResponseBodyData) *GetAgentUsageOverviewResponseBody {
	s.Data = v
	return s
}

func (s *GetAgentUsageOverviewResponseBody) SetRequestId(v string) *GetAgentUsageOverviewResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentUsageOverviewResponseBodyData struct {
	// The grouping dimension for usage trends. Valid values: source (source), model (model), or usage_type (usage type).
	//
	// example:
	//
	// source
	GroupBy *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// The month to which the usage belongs in YYYY-MM format.
	//
	// example:
	//
	// 2026-12
	Month *string `json:"Month,omitempty" xml:"Month,omitempty"`
	// The usage records grouped by day and the specified dimension.
	Series []*GetAgentUsageOverviewResponseBodyDataSeries `json:"Series,omitempty" xml:"Series,omitempty" type:"Repeated"`
	// The sum of free, pay-as-you-go, and plan-included usage for the specified month, measured in Credits.
	//
	// example:
	//
	// 248.8
	TotalCredits *string `json:"TotalCredits,omitempty" xml:"TotalCredits,omitempty"`
	// The Credits aggregated by usage type for the specified month.
	Totals *GetAgentUsageOverviewResponseBodyDataTotals `json:"Totals,omitempty" xml:"Totals,omitempty" type:"Struct"`
}

func (s GetAgentUsageOverviewResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageOverviewResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAgentUsageOverviewResponseBodyData) GetGroupBy() *string {
	return s.GroupBy
}

func (s *GetAgentUsageOverviewResponseBodyData) GetMonth() *string {
	return s.Month
}

func (s *GetAgentUsageOverviewResponseBodyData) GetSeries() []*GetAgentUsageOverviewResponseBodyDataSeries {
	return s.Series
}

func (s *GetAgentUsageOverviewResponseBodyData) GetTotalCredits() *string {
	return s.TotalCredits
}

func (s *GetAgentUsageOverviewResponseBodyData) GetTotals() *GetAgentUsageOverviewResponseBodyDataTotals {
	return s.Totals
}

func (s *GetAgentUsageOverviewResponseBodyData) SetGroupBy(v string) *GetAgentUsageOverviewResponseBodyData {
	s.GroupBy = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyData) SetMonth(v string) *GetAgentUsageOverviewResponseBodyData {
	s.Month = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyData) SetSeries(v []*GetAgentUsageOverviewResponseBodyDataSeries) *GetAgentUsageOverviewResponseBodyData {
	s.Series = v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyData) SetTotalCredits(v string) *GetAgentUsageOverviewResponseBodyData {
	s.TotalCredits = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyData) SetTotals(v *GetAgentUsageOverviewResponseBodyDataTotals) *GetAgentUsageOverviewResponseBodyData {
	s.Totals = v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyData) Validate() error {
	if s.Series != nil {
		for _, item := range s.Series {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Totals != nil {
		if err := s.Totals.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentUsageOverviewResponseBodyDataSeries struct {
	// The settled usage for the grouping item on the specified day, measured in Credits.
	//
	// example:
	//
	// 48.5
	Credits *string `json:"Credits,omitempty" xml:"Credits,omitempty"`
	// The date to which the usage belongs in YYYY-MM-DD format.
	//
	// example:
	//
	// 2026-12-02
	Day *string `json:"Day,omitempty" xml:"Day,omitempty"`
	// The grouping item. The value is determined by GroupBy. For example, when grouped by source, chat indicates a regular conversation.
	//
	// example:
	//
	// chat
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
}

func (s GetAgentUsageOverviewResponseBodyDataSeries) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageOverviewResponseBodyDataSeries) GoString() string {
	return s.String()
}

func (s *GetAgentUsageOverviewResponseBodyDataSeries) GetCredits() *string {
	return s.Credits
}

func (s *GetAgentUsageOverviewResponseBodyDataSeries) GetDay() *string {
	return s.Day
}

func (s *GetAgentUsageOverviewResponseBodyDataSeries) GetKey() *string {
	return s.Key
}

func (s *GetAgentUsageOverviewResponseBodyDataSeries) SetCredits(v string) *GetAgentUsageOverviewResponseBodyDataSeries {
	s.Credits = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyDataSeries) SetDay(v string) *GetAgentUsageOverviewResponseBodyDataSeries {
	s.Day = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyDataSeries) SetKey(v string) *GetAgentUsageOverviewResponseBodyDataSeries {
	s.Key = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyDataSeries) Validate() error {
	return dara.Validate(s)
}

type GetAgentUsageOverviewResponseBodyDataTotals struct {
	// The free quota deducted for the specified month, measured in Credits.
	//
	// example:
	//
	// 162.4
	Free *string `json:"Free,omitempty" xml:"Free,omitempty"`
	// The settled plan-included usage for the specified month, measured in Credits.
	//
	// example:
	//
	// 0.0
	Included *string `json:"Included,omitempty" xml:"Included,omitempty"`
	// The settled pay-as-you-go usage for the specified month, measured in Credits.
	//
	// example:
	//
	// 86.4
	Postpay *string `json:"Postpay,omitempty" xml:"Postpay,omitempty"`
}

func (s GetAgentUsageOverviewResponseBodyDataTotals) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageOverviewResponseBodyDataTotals) GoString() string {
	return s.String()
}

func (s *GetAgentUsageOverviewResponseBodyDataTotals) GetFree() *string {
	return s.Free
}

func (s *GetAgentUsageOverviewResponseBodyDataTotals) GetIncluded() *string {
	return s.Included
}

func (s *GetAgentUsageOverviewResponseBodyDataTotals) GetPostpay() *string {
	return s.Postpay
}

func (s *GetAgentUsageOverviewResponseBodyDataTotals) SetFree(v string) *GetAgentUsageOverviewResponseBodyDataTotals {
	s.Free = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyDataTotals) SetIncluded(v string) *GetAgentUsageOverviewResponseBodyDataTotals {
	s.Included = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyDataTotals) SetPostpay(v string) *GetAgentUsageOverviewResponseBodyDataTotals {
	s.Postpay = &v
	return s
}

func (s *GetAgentUsageOverviewResponseBodyDataTotals) Validate() error {
	return dara.Validate(s)
}
