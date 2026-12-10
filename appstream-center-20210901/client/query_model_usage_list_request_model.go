// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryModelUsageListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizType(v int32) *QueryModelUsageListRequest
	GetBizType() *int32
	SetEndDate(v string) *QueryModelUsageListRequest
	GetEndDate() *string
	SetKeyword(v string) *QueryModelUsageListRequest
	GetKeyword() *string
	SetLanguage(v string) *QueryModelUsageListRequest
	GetLanguage() *string
	SetModelType(v string) *QueryModelUsageListRequest
	GetModelType() *string
	SetPageNumber(v int32) *QueryModelUsageListRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *QueryModelUsageListRequest
	GetPageSize() *int32
	SetSortType(v string) *QueryModelUsageListRequest
	GetSortType() *string
	SetStartDate(v string) *QueryModelUsageListRequest
	GetStartDate() *string
	SetStatDateType(v string) *QueryModelUsageListRequest
	GetStatDateType() *string
}

type QueryModelUsageListRequest struct {
	// The business type. This parameter is required and has no default value. The mapping between business types and valid values is as follows:
	//
	// - `1`: Enterprise Edition.
	//
	// - `10`: Personal Edition.
	//
	// - `20`: Commercial Edition.
	//
	// - `70`: Agentic Computer.
	//
	// **The API operation directly queries the model usage of the current account based on the specified BizType and does not automatically convert or replace the business type.*	- To query the usage of the Agentic Computer business, you must explicitly set BizType to `70`. The usage of different business types is calculated separately.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	BizType *int32 `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The end date of the custom query. The format is `yyyy-MM-dd`. The date is interpreted as a calendar day in the Asia/Shanghai (UTC+8) time zone and includes the current day. The value is a date string and does not contain hours, minutes, seconds, or a time zone suffix.
	//
	// **This parameter can be specified only when StatDateType is set to `1d`, and it must be specified or omitted together with StartDate.*	- The end date cannot be earlier than the start date. The total number of days, including the start and end dates, cannot exceed 90. If you do not use custom dates, omit these two parameters directly. Do not pass empty strings or pure whitespace.
	//
	// example:
	//
	// 2026-08-07
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The keyword for the model name or model code. After leading and trailing whitespace is removed, a case-insensitive inclusion match is performed. This is not a regular expression. If this parameter is not specified or contains only whitespace, no filtering by keyword is performed. If this parameter is specified together with ModelType, both conditions take effect simultaneously.
	//
	// The translated display names of some models do not participate in name matching. To stably locate a model, we recommend that you use the returned LlmCode as the keyword.
	//
	// example:
	//
	// qwen
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The model display language. Valid values:
	//
	// - `zh-CN`: Simplified Chinese.
	//
	// - `en-US`: English.
	//
	// - `ja-JP`: Japanese.
	//
	// - `zh-TW`: Traditional Chinese.
	//
	// If this parameter is not specified, is empty, or is an unsupported value, `zh-CN` is used. `zh_CN`, `en_US`, `ja_JP`, `zh_TW`, `en`, and `ja` are also compatible. Case and leading and trailing whitespace are ignored.
	//
	// The returned content is not guaranteed to be entirely in the selected language. Some model names and descriptions are provided in Japanese or Traditional Chinese. Other model information, brands, and capability tags use English when `ja-JP` is selected, and Simplified Chinese when `zh-TW` is selected. If the corresponding translation is missing, the existing content is retained. If the model name is missing, the model code is returned.
	//
	// example:
	//
	// zh-CN
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The model type filter condition. If this parameter is not specified or an empty string is passed, no filtering by type is performed. The value is case-insensitive:
	//
	// - `LLM`: Large language model.
	//
	// - `IMAGE`: Image model.
	//
	// - `VIDEO`: Video model.
	//
	// - `AUDIO`: Audio model.
	//
	// - `EMBEDDING`: Embedding model.
	//
	// Non-empty values do not support leading or trailing spaces. Other non-empty values besides the preceding ones cause parameter validation to fail.
	//
	// example:
	//
	// LLM
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The page number. The value starts from `1` and the default value is `1`. The value must be an integer greater than or equal to 1. This parameter is used together with PageSize for pagination. If the page number exceeds the range of the filtered results, an empty list is returned.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of models to return per page. Default value: `10`. Valid values: `1` to `100`.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sorting method. If this parameter is not specified or is empty, the default value is `CALL_COUNT_DESC`. The value is case-sensitive, and non-empty values do not support leading or trailing spaces:
	//
	// - `CALL_COUNT_DESC`: Sort by call count in descending order.
	//
	// - `POINTS_CONSUMPTION_DESC`: Sort by consumed points in descending order.
	//
	// - `SUCCESS_RATE_ASC`: Sort by call success rate in ascending order. Models with unavailable success rates are ranked last.
	//
	// - `AVG_TTFT_DESC`: Sort by average time to first token latency in descending order. Models with unavailable latencies are ranked last.
	//
	// If the sorting values are the same, the models are sorted by the model code LlmCode in ascending order. Filtering and sorting are performed before pagination. Other non-empty values besides the preceding ones cause parameter validation to fail.
	//
	// example:
	//
	// CALL_COUNT_DESC
	SortType *string `json:"SortType,omitempty" xml:"SortType,omitempty"`
	// The start date of the custom query. The format is `yyyy-MM-dd`. The date is interpreted as a calendar day in the Asia/Shanghai (UTC+8) time zone and includes the current day. The value is a date string and does not contain hours, minutes, seconds, or a time zone suffix.
	//
	// **This parameter can be specified only when StatDateType is set to `1d`, and it must be specified or omitted together with EndDate.*	- The start date cannot be later than the end date. The total number of days, including the start and end dates, must be between 1 and 90. If both parameters are omitted, the cumulative usage for today is queried. If you do not use custom dates, omit these two parameters directly. Do not pass empty strings or pure whitespace.
	//
	// example:
	//
	// 2026-08-01
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The statistical window. This parameter is required, has no default value, is case-sensitive, and does not support leading or trailing spaces. Time boundaries are calculated based on **Asia/Shanghai (UTC+8)**.
	//
	// - `24h`: The last 24 hours up to the most recent available statistical cutoff time. The cutoff time corresponds to the current hour or the previous hour.
	//
	// - `1d`: If the start and end dates are not specified, the cumulative usage for today is queried. If both StartDate and EndDate are specified, the usage for the specified calendar day range is queried.
	//
	// - `1w`: The last 7 days up to the day of the request. If the statistical results for the current day are unavailable, the results from the previous day are not used.
	//
	// - `30d`: The last 30 days up to the day of the request. If the statistical results for the current day are unavailable, the results from the previous day are not used.
	//
	// - `1y`: The statistical results for the last 365 days. If the results for the current year are unavailable, the statistical results for the previous year may be returned. The actual coverage range may be earlier than the day of the request. This API operation does not return the statistical cutoff time for this result, so you cannot use it to confirm whether the data has been updated to the current day.
	//
	// **Only `1d` supports custom date ranges**. Do not specify start and end dates for other windows.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1d
	StatDateType *string `json:"StatDateType,omitempty" xml:"StatDateType,omitempty"`
}

func (s QueryModelUsageListRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageListRequest) GoString() string {
	return s.String()
}

func (s *QueryModelUsageListRequest) GetBizType() *int32 {
	return s.BizType
}

func (s *QueryModelUsageListRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *QueryModelUsageListRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *QueryModelUsageListRequest) GetLanguage() *string {
	return s.Language
}

func (s *QueryModelUsageListRequest) GetModelType() *string {
	return s.ModelType
}

func (s *QueryModelUsageListRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *QueryModelUsageListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryModelUsageListRequest) GetSortType() *string {
	return s.SortType
}

func (s *QueryModelUsageListRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *QueryModelUsageListRequest) GetStatDateType() *string {
	return s.StatDateType
}

func (s *QueryModelUsageListRequest) SetBizType(v int32) *QueryModelUsageListRequest {
	s.BizType = &v
	return s
}

func (s *QueryModelUsageListRequest) SetEndDate(v string) *QueryModelUsageListRequest {
	s.EndDate = &v
	return s
}

func (s *QueryModelUsageListRequest) SetKeyword(v string) *QueryModelUsageListRequest {
	s.Keyword = &v
	return s
}

func (s *QueryModelUsageListRequest) SetLanguage(v string) *QueryModelUsageListRequest {
	s.Language = &v
	return s
}

func (s *QueryModelUsageListRequest) SetModelType(v string) *QueryModelUsageListRequest {
	s.ModelType = &v
	return s
}

func (s *QueryModelUsageListRequest) SetPageNumber(v int32) *QueryModelUsageListRequest {
	s.PageNumber = &v
	return s
}

func (s *QueryModelUsageListRequest) SetPageSize(v int32) *QueryModelUsageListRequest {
	s.PageSize = &v
	return s
}

func (s *QueryModelUsageListRequest) SetSortType(v string) *QueryModelUsageListRequest {
	s.SortType = &v
	return s
}

func (s *QueryModelUsageListRequest) SetStartDate(v string) *QueryModelUsageListRequest {
	s.StartDate = &v
	return s
}

func (s *QueryModelUsageListRequest) SetStatDateType(v string) *QueryModelUsageListRequest {
	s.StatDateType = &v
	return s
}

func (s *QueryModelUsageListRequest) Validate() error {
	return dara.Validate(s)
}
