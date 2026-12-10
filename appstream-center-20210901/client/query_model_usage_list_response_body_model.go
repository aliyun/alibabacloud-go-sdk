// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryModelUsageListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*QueryModelUsageListResponseBodyData) *QueryModelUsageListResponseBody
	GetData() []*QueryModelUsageListResponseBodyData
	SetPageNumber(v int32) *QueryModelUsageListResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *QueryModelUsageListResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *QueryModelUsageListResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *QueryModelUsageListResponseBody
	GetTotalCount() *int32
}

type QueryModelUsageListResponseBody struct {
	// The model usage details on the current page. An empty list is returned if no models match or the page number exceeds the result range. An empty list is also returned for 24h or 1d queries without specified start and end dates when no statistical results are available. For other windows or custom date ranges, no valid list data is provided when no statistical results are available. The absence of statistical results does not directly indicate that no actual calls were made.
	//
	// example:
	//
	// [{"LlmCode":"qwen3-max-2026-01-23","ModelName":"Qwen3 Max","CallCount":12480,"FailureCount":180,"PointsConsumption":100,"InputPointsRate":0.739,"OutputPointsRate":0.261,"SuccessRate":0.98557692,"AvgTtftMs":620,"CacheHitRate":0.86}]
	Data []*QueryModelUsageListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The page number of this query, starting from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The page size used for this query. The actual number of returned entries may be less than this value.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The unique identifier of this request, used to locate and troubleshoot request issues.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of models used for pagination. When statistical results are available, it returns the number of models that meet the model type and keyword conditions. This may include models with 0 calls within the selected date range, so it is not necessarily equal to ActiveModelCount.
	//
	// **When no statistical results are available within the query range, this value returns 0. You cannot determine that the business has no models or no actual calls based solely on TotalCount=0.**
	//
	// example:
	//
	// 10
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s QueryModelUsageListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageListResponseBody) GoString() string {
	return s.String()
}

func (s *QueryModelUsageListResponseBody) GetData() []*QueryModelUsageListResponseBodyData {
	return s.Data
}

func (s *QueryModelUsageListResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *QueryModelUsageListResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryModelUsageListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryModelUsageListResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *QueryModelUsageListResponseBody) SetData(v []*QueryModelUsageListResponseBodyData) *QueryModelUsageListResponseBody {
	s.Data = v
	return s
}

func (s *QueryModelUsageListResponseBody) SetPageNumber(v int32) *QueryModelUsageListResponseBody {
	s.PageNumber = &v
	return s
}

func (s *QueryModelUsageListResponseBody) SetPageSize(v int32) *QueryModelUsageListResponseBody {
	s.PageSize = &v
	return s
}

func (s *QueryModelUsageListResponseBody) SetRequestId(v string) *QueryModelUsageListResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryModelUsageListResponseBody) SetTotalCount(v int32) *QueryModelUsageListResponseBody {
	s.TotalCount = &v
	return s
}

func (s *QueryModelUsageListResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryModelUsageListResponseBodyData struct {
	// The average time to first token (TTFT), which is the total duration of valid TTFT samples divided by the number of samples, in milliseconds, rounded to the nearest integer. This field is empty when no valid samples are available. It does not represent the total time taken for a complete response.
	//
	// example:
	//
	// 620
	AvgTtftMs *int64 `json:"AvgTtftMs,omitempty" xml:"AvgTtftMs,omitempty"`
	// The proportion of cached input usage to the total input usage, expressed as a decimal between 0 and 1. For example, 0.86 indicates 86%. It is not the proportion of requests that hit the cache. This field is empty when the basic usage is incomplete or the total input usage is 0. The return value is rounded to a maximum of 8 decimal places.
	//
	// example:
	//
	// 0.86
	CacheHitRate *float64 `json:"CacheHitRate,omitempty" xml:"CacheHitRate,omitempty"`
	// The total number of model calls within the query range, including both successful and failed calls.
	//
	// example:
	//
	// 12480
	CallCount *int64 `json:"CallCount,omitempty" xml:"CallCount,omitempty"`
	// The maximum context length of the model, in tokens. This field is empty when no model information is available.
	//
	// example:
	//
	// 1000000
	ContextWindow *int64 `json:"ContextWindow,omitempty" xml:"ContextWindow,omitempty"`
	// The display range of the credit consumption multiplier, in multiples. It is used to display price hints and is not used to recalculate the PointsConsumption returned by this API operation.
	//
	// - If Min and Max are equal, it indicates a fixed multiplier.
	//
	// - If Max is greater than Min, it indicates a multiplier range.
	//
	// - If Max is empty, it indicates a starting multiplier of Min.
	//
	// - If the entire object is empty, it indicates that the model does not participate in credit billing or no multiplier information is available. An empty value for this field alone cannot determine whether actual charges apply.
	//
	// example:
	//
	// {"Min":1,"Max":3}
	CreditMultiplier *QueryModelUsageListResponseBodyDataCreditMultiplier `json:"CreditMultiplier,omitempty" xml:"CreditMultiplier,omitempty" type:"Struct"`
	// The description of the model. The display language is affected by Language. This field is empty when no description is available.
	//
	// example:
	//
	// Qwen large language model
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The proportion of explicit cache creation credits to the total credits. This field is empty when it cannot be calculated.
	//
	// example:
	//
	// 0.115
	ExplicitCacheCreationPointsRate *float64 `json:"ExplicitCacheCreationPointsRate,omitempty" xml:"ExplicitCacheCreationPointsRate,omitempty"`
	// The proportion of explicit cache hit credits to the total credits. This field is empty when it cannot be calculated.
	//
	// example:
	//
	// 0.043
	ExplicitCacheHitPointsRate *float64 `json:"ExplicitCacheHitPointsRate,omitempty" xml:"ExplicitCacheHitPointsRate,omitempty"`
	// The number of failed calls within the query range, including failed calls that are throttled.
	//
	// example:
	//
	// 180
	FailureCount *int64 `json:"FailureCount,omitempty" xml:"FailureCount,omitempty"`
	// The list of model capability tags. The display language is affected by Language. Capabilities without a configured display name retain their original codes. An empty list is returned when no capability information is available. The tags are extensible, not a fixed enumeration, and do not imply that all capabilities can be called through this API operation.
	//
	// example:
	//
	// ["Text generation","Tool calling"]
	FeatureList []*string `json:"FeatureList,omitempty" xml:"FeatureList,omitempty" type:"Repeated"`
	// The URL of the model brand icon. This field is empty when no brand icon is available. The example URL only illustrates the URL format and is not a fixed download address.
	//
	// example:
	//
	// https://example.com/qwen.png
	IconUrl *string `json:"IconUrl,omitempty" xml:"IconUrl,omitempty"`
	// The proportion of implicit cache hit credits to the total credits. This field is empty when it cannot be calculated.
	//
	// example:
	//
	// 0.171
	ImplicitCacheHitPointsRate *float64 `json:"ImplicitCacheHitPointsRate,omitempty" xml:"ImplicitCacheHitPointsRate,omitempty"`
	// The proportion of input credits to the total consumed credits, expressed as a decimal between 0 and 1. For example, 0.739 indicates 73.9%. This field is provided only when the input and output credit details are complete, the values are valid, and the total credits are greater than 0. Otherwise, it is empty. The proportion is rounded to a maximum of 8 decimal places. The sum of input and output credits may be less than the total credits. Additionally, a minor rounding error may occur when adding this value to OutputPointsRate. Do not calculate other credits or verify bills based solely on the sum of the proportions.
	//
	// example:
	//
	// 0.739
	InputPointsRate *float64 `json:"InputPointsRate,omitempty" xml:"InputPointsRate,omitempty"`
	// The new model tag. The current version does not provide this tag. Ignore this field and do not use it to determine whether a model is newly released.
	//
	// example:
	//
	// false
	IsNew *bool `json:"IsNew,omitempty" xml:"IsNew,omitempty"`
	// The identifier or code of the model, used to identify the model and associate usage and model information. The return value is an open string and should not be hardcoded as an enumeration on the client side.
	//
	// example:
	//
	// qwen3-max-2026-01-23
	LlmCode *string `json:"LlmCode,omitempty" xml:"LlmCode,omitempty"`
	// The maximum output length for a single generation of the model, in tokens. This field is empty when no model information is available.
	//
	// example:
	//
	// 65536
	MaxOutput *int64 `json:"MaxOutput,omitempty" xml:"MaxOutput,omitempty"`
	// The display name of the model brand. The display language is affected by Language. This field is empty when no brand information is available.
	//
	// example:
	//
	// Qwen
	ModelBrandName *string `json:"ModelBrandName,omitempty" xml:"ModelBrandName,omitempty"`
	// The display name of the model. The display language is affected by Language. LlmCode is returned when no name is available. The name is subject to change, so the model code should be used when associating data.
	//
	// example:
	//
	// Qwen3 Max
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The proportion of normal input credits to the total credits. This field is empty when it cannot be calculated.
	//
	// example:
	//
	// 0.329
	NormalInputPointsRate *float64 `json:"NormalInputPointsRate,omitempty" xml:"NormalInputPointsRate,omitempty"`
	// The proportion of output credits to the total consumed credits, expressed as a decimal between 0 and 1. For example, 0.261 indicates 26.1%. This field is provided only when the input and output credit details are complete, the values are valid, and the total credits are greater than 0. Otherwise, it is empty. The proportion is rounded to a maximum of 8 decimal places, and a minor rounding error may occur when adding this value to InputPointsRate.
	//
	// example:
	//
	// 0.261
	OutputPointsRate *float64 `json:"OutputPointsRate,omitempty" xml:"OutputPointsRate,omitempty"`
	// The actual credits consumed within the query range. The return value can be displayed directly without further conversion. CreditMultiplier is only used to display the multiplier and should not be multiplied by this value.
	//
	// example:
	//
	// 100
	PointsConsumption *float64 `json:"PointsConsumption,omitempty" xml:"PointsConsumption,omitempty"`
	// The number of successful calls divided by the total number of calls, expressed as a decimal between 0 and 1, not a percentage. This field is empty when the number of calls is 0. Multiply this value by 100 to display it as a percentage. The return value is rounded to a maximum of 8 decimal places.
	//
	// example:
	//
	// 0.98557692
	SuccessRate *float64 `json:"SuccessRate,omitempty" xml:"SuccessRate,omitempty"`
	// The proportion of tool calling credits to the total credits. This field is empty when it cannot be calculated.
	//
	// example:
	//
	// 0
	ToolCallPointsRate *float64 `json:"ToolCallPointsRate,omitempty" xml:"ToolCallPointsRate,omitempty"`
	// The 95th percentile value of the time to first token (TTFT), in milliseconds. This field is provided only when corresponding data exists in a fixed statistical window. **It is empty when custom start and end dates are passed, even if the start and end dates are the same.*	- The value 700 in the field table is an example under a fixed statistical window and does not apply to custom date ranges.
	//
	// example:
	//
	// 700
	TtftP95Ms *int64 `json:"TtftP95Ms,omitempty" xml:"TtftP95Ms,omitempty"`
}

func (s QueryModelUsageListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageListResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryModelUsageListResponseBodyData) GetAvgTtftMs() *int64 {
	return s.AvgTtftMs
}

func (s *QueryModelUsageListResponseBodyData) GetCacheHitRate() *float64 {
	return s.CacheHitRate
}

func (s *QueryModelUsageListResponseBodyData) GetCallCount() *int64 {
	return s.CallCount
}

func (s *QueryModelUsageListResponseBodyData) GetContextWindow() *int64 {
	return s.ContextWindow
}

func (s *QueryModelUsageListResponseBodyData) GetCreditMultiplier() *QueryModelUsageListResponseBodyDataCreditMultiplier {
	return s.CreditMultiplier
}

func (s *QueryModelUsageListResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *QueryModelUsageListResponseBodyData) GetExplicitCacheCreationPointsRate() *float64 {
	return s.ExplicitCacheCreationPointsRate
}

func (s *QueryModelUsageListResponseBodyData) GetExplicitCacheHitPointsRate() *float64 {
	return s.ExplicitCacheHitPointsRate
}

func (s *QueryModelUsageListResponseBodyData) GetFailureCount() *int64 {
	return s.FailureCount
}

func (s *QueryModelUsageListResponseBodyData) GetFeatureList() []*string {
	return s.FeatureList
}

func (s *QueryModelUsageListResponseBodyData) GetIconUrl() *string {
	return s.IconUrl
}

func (s *QueryModelUsageListResponseBodyData) GetImplicitCacheHitPointsRate() *float64 {
	return s.ImplicitCacheHitPointsRate
}

func (s *QueryModelUsageListResponseBodyData) GetInputPointsRate() *float64 {
	return s.InputPointsRate
}

func (s *QueryModelUsageListResponseBodyData) GetIsNew() *bool {
	return s.IsNew
}

func (s *QueryModelUsageListResponseBodyData) GetLlmCode() *string {
	return s.LlmCode
}

func (s *QueryModelUsageListResponseBodyData) GetMaxOutput() *int64 {
	return s.MaxOutput
}

func (s *QueryModelUsageListResponseBodyData) GetModelBrandName() *string {
	return s.ModelBrandName
}

func (s *QueryModelUsageListResponseBodyData) GetModelName() *string {
	return s.ModelName
}

func (s *QueryModelUsageListResponseBodyData) GetNormalInputPointsRate() *float64 {
	return s.NormalInputPointsRate
}

func (s *QueryModelUsageListResponseBodyData) GetOutputPointsRate() *float64 {
	return s.OutputPointsRate
}

func (s *QueryModelUsageListResponseBodyData) GetPointsConsumption() *float64 {
	return s.PointsConsumption
}

func (s *QueryModelUsageListResponseBodyData) GetSuccessRate() *float64 {
	return s.SuccessRate
}

func (s *QueryModelUsageListResponseBodyData) GetToolCallPointsRate() *float64 {
	return s.ToolCallPointsRate
}

func (s *QueryModelUsageListResponseBodyData) GetTtftP95Ms() *int64 {
	return s.TtftP95Ms
}

func (s *QueryModelUsageListResponseBodyData) SetAvgTtftMs(v int64) *QueryModelUsageListResponseBodyData {
	s.AvgTtftMs = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetCacheHitRate(v float64) *QueryModelUsageListResponseBodyData {
	s.CacheHitRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetCallCount(v int64) *QueryModelUsageListResponseBodyData {
	s.CallCount = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetContextWindow(v int64) *QueryModelUsageListResponseBodyData {
	s.ContextWindow = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetCreditMultiplier(v *QueryModelUsageListResponseBodyDataCreditMultiplier) *QueryModelUsageListResponseBodyData {
	s.CreditMultiplier = v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetDescription(v string) *QueryModelUsageListResponseBodyData {
	s.Description = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetExplicitCacheCreationPointsRate(v float64) *QueryModelUsageListResponseBodyData {
	s.ExplicitCacheCreationPointsRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetExplicitCacheHitPointsRate(v float64) *QueryModelUsageListResponseBodyData {
	s.ExplicitCacheHitPointsRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetFailureCount(v int64) *QueryModelUsageListResponseBodyData {
	s.FailureCount = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetFeatureList(v []*string) *QueryModelUsageListResponseBodyData {
	s.FeatureList = v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetIconUrl(v string) *QueryModelUsageListResponseBodyData {
	s.IconUrl = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetImplicitCacheHitPointsRate(v float64) *QueryModelUsageListResponseBodyData {
	s.ImplicitCacheHitPointsRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetInputPointsRate(v float64) *QueryModelUsageListResponseBodyData {
	s.InputPointsRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetIsNew(v bool) *QueryModelUsageListResponseBodyData {
	s.IsNew = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetLlmCode(v string) *QueryModelUsageListResponseBodyData {
	s.LlmCode = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetMaxOutput(v int64) *QueryModelUsageListResponseBodyData {
	s.MaxOutput = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetModelBrandName(v string) *QueryModelUsageListResponseBodyData {
	s.ModelBrandName = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetModelName(v string) *QueryModelUsageListResponseBodyData {
	s.ModelName = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetNormalInputPointsRate(v float64) *QueryModelUsageListResponseBodyData {
	s.NormalInputPointsRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetOutputPointsRate(v float64) *QueryModelUsageListResponseBodyData {
	s.OutputPointsRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetPointsConsumption(v float64) *QueryModelUsageListResponseBodyData {
	s.PointsConsumption = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetSuccessRate(v float64) *QueryModelUsageListResponseBodyData {
	s.SuccessRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetToolCallPointsRate(v float64) *QueryModelUsageListResponseBodyData {
	s.ToolCallPointsRate = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) SetTtftP95Ms(v int64) *QueryModelUsageListResponseBodyData {
	s.TtftP95Ms = &v
	return s
}

func (s *QueryModelUsageListResponseBodyData) Validate() error {
	if s.CreditMultiplier != nil {
		if err := s.CreditMultiplier.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryModelUsageListResponseBodyDataCreditMultiplier struct {
	// The upper limit of the credit multiplier, in multiples. If it is empty, it indicates that the multiplier starts from Min without a specified upper limit.
	//
	// example:
	//
	// 3
	Max *float32 `json:"Max,omitempty" xml:"Max,omitempty"`
	// The lower limit of the credit multiplier, in multiples. If it is equal to Max, it indicates a fixed multiplier.
	//
	// example:
	//
	// 1
	Min *float32 `json:"Min,omitempty" xml:"Min,omitempty"`
}

func (s QueryModelUsageListResponseBodyDataCreditMultiplier) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageListResponseBodyDataCreditMultiplier) GoString() string {
	return s.String()
}

func (s *QueryModelUsageListResponseBodyDataCreditMultiplier) GetMax() *float32 {
	return s.Max
}

func (s *QueryModelUsageListResponseBodyDataCreditMultiplier) GetMin() *float32 {
	return s.Min
}

func (s *QueryModelUsageListResponseBodyDataCreditMultiplier) SetMax(v float32) *QueryModelUsageListResponseBodyDataCreditMultiplier {
	s.Max = &v
	return s
}

func (s *QueryModelUsageListResponseBodyDataCreditMultiplier) SetMin(v float32) *QueryModelUsageListResponseBodyDataCreditMultiplier {
	s.Min = &v
	return s
}

func (s *QueryModelUsageListResponseBodyDataCreditMultiplier) Validate() error {
	return dara.Validate(s)
}
