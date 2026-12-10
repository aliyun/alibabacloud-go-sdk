// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryModelUsageInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *QueryModelUsageInfoResponseBodyData) *QueryModelUsageInfoResponseBody
	GetData() *QueryModelUsageInfoResponseBodyData
	SetRequestId(v string) *QueryModelUsageInfoResponseBody
	GetRequestId() *string
}

type QueryModelUsageInfoResponseBody struct {
	// The model usage summary for the selected business, statistical window, and model type. If no statistical results are available for 24h or 1d queries without specified start and end dates, each metric returns 0. If no statistical results are available for other windows or custom date ranges, no valid metric values are provided. In this case, do not treat the usage as zero.
	//
	// example:
	//
	// {"ActiveModelCount":10,"CallCount":13280,"PointsConsumption":120}
	Data *QueryModelUsageInfoResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique identifier of the request. It is used to locate and troubleshoot request issues.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s QueryModelUsageInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageInfoResponseBody) GoString() string {
	return s.String()
}

func (s *QueryModelUsageInfoResponseBody) GetData() *QueryModelUsageInfoResponseBodyData {
	return s.Data
}

func (s *QueryModelUsageInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryModelUsageInfoResponseBody) SetData(v *QueryModelUsageInfoResponseBodyData) *QueryModelUsageInfoResponseBody {
	s.Data = v
	return s
}

func (s *QueryModelUsageInfoResponseBody) SetRequestId(v string) *QueryModelUsageInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryModelUsageInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryModelUsageInfoResponseBodyData struct {
	// The number of distinct models that have been called at least once within the query range. Unit: models. The value is deduplicated by model code. It may not be equal to TotalCount in the model usage list, because the latter may also include models that have not been called within the current query range.
	//
	// example:
	//
	// 10
	ActiveModelCount *int64 `json:"ActiveModelCount,omitempty" xml:"ActiveModelCount,omitempty"`
	// The total number of model calls within the query range, including both successful and failed calls. Unit: calls.
	//
	// example:
	//
	// 13280
	CallCount *int64 `json:"CallCount,omitempty" xml:"CallCount,omitempty"`
	// The actual points consumed within the query range. Unit: points. The returned value can be displayed directly without further conversion.
	//
	// example:
	//
	// 120
	PointsConsumption *float64 `json:"PointsConsumption,omitempty" xml:"PointsConsumption,omitempty"`
}

func (s QueryModelUsageInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryModelUsageInfoResponseBodyData) GetActiveModelCount() *int64 {
	return s.ActiveModelCount
}

func (s *QueryModelUsageInfoResponseBodyData) GetCallCount() *int64 {
	return s.CallCount
}

func (s *QueryModelUsageInfoResponseBodyData) GetPointsConsumption() *float64 {
	return s.PointsConsumption
}

func (s *QueryModelUsageInfoResponseBodyData) SetActiveModelCount(v int64) *QueryModelUsageInfoResponseBodyData {
	s.ActiveModelCount = &v
	return s
}

func (s *QueryModelUsageInfoResponseBodyData) SetCallCount(v int64) *QueryModelUsageInfoResponseBodyData {
	s.CallCount = &v
	return s
}

func (s *QueryModelUsageInfoResponseBodyData) SetPointsConsumption(v float64) *QueryModelUsageInfoResponseBodyData {
	s.PointsConsumption = &v
	return s
}

func (s *QueryModelUsageInfoResponseBodyData) Validate() error {
	return dara.Validate(s)
}
