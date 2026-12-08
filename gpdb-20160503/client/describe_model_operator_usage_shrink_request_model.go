// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeModelOperatorUsageShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiKeyIdsShrink(v string) *DescribeModelOperatorUsageShrinkRequest
	GetApiKeyIdsShrink() *string
	SetEndTime(v string) *DescribeModelOperatorUsageShrinkRequest
	GetEndTime() *string
	SetGroupBy(v string) *DescribeModelOperatorUsageShrinkRequest
	GetGroupBy() *string
	SetKeysShrink(v string) *DescribeModelOperatorUsageShrinkRequest
	GetKeysShrink() *string
	SetModelNamesShrink(v string) *DescribeModelOperatorUsageShrinkRequest
	GetModelNamesShrink() *string
	SetPeriod(v int32) *DescribeModelOperatorUsageShrinkRequest
	GetPeriod() *int32
	SetStartTime(v string) *DescribeModelOperatorUsageShrinkRequest
	GetStartTime() *string
}

type DescribeModelOperatorUsageShrinkRequest struct {
	// The list of API key IDs. Separate multiple IDs with commas (,). If this parameter is not specified, all API key IDs under the instance ID are used by default.
	//
	// > A maximum of 50 items can be included in the list.
	ApiKeyIdsShrink *string `json:"ApiKeyIds,omitempty" xml:"ApiKeyIds,omitempty"`
	// The end time of the query. The format is <i>YYYY-MM-DDThh:mmZ</i> (UTC time).
	//
	// > The end time must be later than the start time, and the interval between the start time and the end time cannot exceed 7 days.
	//
	// example:
	//
	// 2026-06-02T00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The dimension for splitting series. Separate multiple dimensions with commas (,). The order does not matter. Valid values:
	//
	// - model (default): Splits by model.
	//
	// - api_key: Splits by API key.
	//
	// - model,api_key: Splits by model and API key.
	//
	// example:
	//
	// model
	GroupBy *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// The list of metrics. Separate multiple metrics with commas (,). Valid values:
	//
	// - request_count: The number of requests.
	//
	// - success_count: The number of successful requests.
	//
	// - error_count: The number of failed requests.
	//
	// - success_rate: The request success rate.
	//
	// - input_token: The number of input tokens.
	//
	// - output_token: The number of output tokens.
	//
	// - total_token: The total number of tokens.
	KeysShrink *string `json:"Keys,omitempty" xml:"Keys,omitempty"`
	// The list of model names. Separate multiple names with commas (,).
	ModelNamesShrink *string `json:"ModelNames,omitempty" xml:"ModelNames,omitempty"`
	// The time bucket size in seconds. Valid values: 1, 5, 15, 60, 300, and 3600.
	//
	// >
	//
	// > - 1. If Period is not specified, the default value is selected based on the following rules:
	//
	// > - - If the time window is less than or equal to 1 hour, Period is set to 1.
	//
	// > - - If the time window is less than or equal to 1 day, Period is set to 60.
	//
	// > - - If the time window is less than or equal to 7 days, Period is set to 60.
	//
	// > - 2. If Period is set to 1, the time window must be less than or equal to 1 day.
	//
	// example:
	//
	// 1
	Period *int32 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The start time of the query. The format is <i>YYYY-MM-DDThh:mmZ</i> (UTC time).
	//
	// > You can query only metrics from the last 30 days.
	//
	// example:
	//
	// 2026-06-01T00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeModelOperatorUsageShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeModelOperatorUsageShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeModelOperatorUsageShrinkRequest) GetApiKeyIdsShrink() *string {
	return s.ApiKeyIdsShrink
}

func (s *DescribeModelOperatorUsageShrinkRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeModelOperatorUsageShrinkRequest) GetGroupBy() *string {
	return s.GroupBy
}

func (s *DescribeModelOperatorUsageShrinkRequest) GetKeysShrink() *string {
	return s.KeysShrink
}

func (s *DescribeModelOperatorUsageShrinkRequest) GetModelNamesShrink() *string {
	return s.ModelNamesShrink
}

func (s *DescribeModelOperatorUsageShrinkRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *DescribeModelOperatorUsageShrinkRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeModelOperatorUsageShrinkRequest) SetApiKeyIdsShrink(v string) *DescribeModelOperatorUsageShrinkRequest {
	s.ApiKeyIdsShrink = &v
	return s
}

func (s *DescribeModelOperatorUsageShrinkRequest) SetEndTime(v string) *DescribeModelOperatorUsageShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeModelOperatorUsageShrinkRequest) SetGroupBy(v string) *DescribeModelOperatorUsageShrinkRequest {
	s.GroupBy = &v
	return s
}

func (s *DescribeModelOperatorUsageShrinkRequest) SetKeysShrink(v string) *DescribeModelOperatorUsageShrinkRequest {
	s.KeysShrink = &v
	return s
}

func (s *DescribeModelOperatorUsageShrinkRequest) SetModelNamesShrink(v string) *DescribeModelOperatorUsageShrinkRequest {
	s.ModelNamesShrink = &v
	return s
}

func (s *DescribeModelOperatorUsageShrinkRequest) SetPeriod(v int32) *DescribeModelOperatorUsageShrinkRequest {
	s.Period = &v
	return s
}

func (s *DescribeModelOperatorUsageShrinkRequest) SetStartTime(v string) *DescribeModelOperatorUsageShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeModelOperatorUsageShrinkRequest) Validate() error {
	return dara.Validate(s)
}
