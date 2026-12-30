// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGatewayQuotaRuleSubjectUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetGatewayQuotaRuleSubjectUsageResponseBody
	GetCode() *string
	SetData(v *GetGatewayQuotaRuleSubjectUsageResponseBodyData) *GetGatewayQuotaRuleSubjectUsageResponseBody
	GetData() *GetGatewayQuotaRuleSubjectUsageResponseBodyData
	SetMessage(v string) *GetGatewayQuotaRuleSubjectUsageResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetGatewayQuotaRuleSubjectUsageResponseBody
	GetRequestId() *string
}

type GetGatewayQuotaRuleSubjectUsageResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response data.
	//
	// example:
	//
	// {"usedAmount":500}
	Data *GetGatewayQuotaRuleSubjectUsageResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1234567890
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBody) GoString() string {
	return s.String()
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) GetData() *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	return s.Data
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) SetCode(v string) *GetGatewayQuotaRuleSubjectUsageResponseBody {
	s.Code = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) SetData(v *GetGatewayQuotaRuleSubjectUsageResponseBodyData) *GetGatewayQuotaRuleSubjectUsageResponseBody {
	s.Data = v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) SetMessage(v string) *GetGatewayQuotaRuleSubjectUsageResponseBody {
	s.Message = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) SetRequestId(v string) *GetGatewayQuotaRuleSubjectUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGatewayQuotaRuleSubjectUsageResponseBodyData struct {
	// The total consumption of cached tokens.
	//
	// example:
	//
	// 20
	CachedAmount *int64 `json:"cachedAmount,omitempty" xml:"cachedAmount,omitempty"`
	// The exact total consumption of cached tokens. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 20.5
	CachedAmountDecimal *float64 `json:"cachedAmountDecimal,omitempty" xml:"cachedAmountDecimal,omitempty"`
	// The pagination of usage details.
	//
	// example:
	//
	// {"totalSize":100}
	Details *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails `json:"details,omitempty" xml:"details,omitempty" type:"Struct"`
	// The total consumption of input tokens.
	//
	// example:
	//
	// 300
	InputAmount *int64 `json:"inputAmount,omitempty" xml:"inputAmount,omitempty"`
	// The exact total consumption of input tokens. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 300.5
	InputAmountDecimal *float64 `json:"inputAmountDecimal,omitempty" xml:"inputAmountDecimal,omitempty"`
	// The total consumption of output tokens.
	//
	// example:
	//
	// 180
	OutputAmount *int64 `json:"outputAmount,omitempty" xml:"outputAmount,omitempty"`
	// The exact total consumption of output tokens. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 180.5
	OutputAmountDecimal *float64 `json:"outputAmountDecimal,omitempty" xml:"outputAmountDecimal,omitempty"`
	// Indicates whether the limit is exceeded.
	//
	// example:
	//
	// false
	OverLimit *bool `json:"overLimit,omitempty" xml:"overLimit,omitempty"`
	// The current bound period credit usage and one-time top-up conditions. This field is not returned for token rules.
	PeriodCredit *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit `json:"periodCredit,omitempty" xml:"periodCredit,omitempty" type:"Struct"`
	// The quota dimension. Valid values: token, credit.
	//
	// example:
	//
	// token
	QuotaDimension *string `json:"quotaDimension,omitempty" xml:"quotaDimension,omitempty"`
	// The subject type. Valid values: consumer, consumer_group.
	//
	// example:
	//
	// consumer_group
	SubjectType *string `json:"subjectType,omitempty" xml:"subjectType,omitempty"`
	// The total quota of the subject.
	//
	// example:
	//
	// 1000
	TotalQuota *int64 `json:"totalQuota,omitempty" xml:"totalQuota,omitempty"`
	// The total used quota of the subject.
	//
	// example:
	//
	// 500
	UsedAmount *int64 `json:"usedAmount,omitempty" xml:"usedAmount,omitempty"`
	// The exact total used quota of the subject. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 500.5
	UsedAmountDecimal *float64 `json:"usedAmountDecimal,omitempty" xml:"usedAmountDecimal,omitempty"`
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetCachedAmount() *int64 {
	return s.CachedAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetCachedAmountDecimal() *float64 {
	return s.CachedAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetDetails() *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails {
	return s.Details
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetInputAmount() *int64 {
	return s.InputAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetInputAmountDecimal() *float64 {
	return s.InputAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetOutputAmount() *int64 {
	return s.OutputAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetOutputAmountDecimal() *float64 {
	return s.OutputAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetOverLimit() *bool {
	return s.OverLimit
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetPeriodCredit() *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	return s.PeriodCredit
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetQuotaDimension() *string {
	return s.QuotaDimension
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetSubjectType() *string {
	return s.SubjectType
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetTotalQuota() *int64 {
	return s.TotalQuota
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetUsedAmount() *int64 {
	return s.UsedAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) GetUsedAmountDecimal() *float64 {
	return s.UsedAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetCachedAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.CachedAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetCachedAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.CachedAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetDetails(v *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.Details = v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetInputAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.InputAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetInputAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.InputAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetOutputAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.OutputAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetOutputAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.OutputAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetOverLimit(v bool) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.OverLimit = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetPeriodCredit(v *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.PeriodCredit = v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetQuotaDimension(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.QuotaDimension = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetSubjectType(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.SubjectType = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetTotalQuota(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.TotalQuota = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetUsedAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.UsedAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) SetUsedAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyData {
	s.UsedAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyData) Validate() error {
	if s.Details != nil {
		if err := s.Details.Validate(); err != nil {
			return err
		}
	}
	if s.PeriodCredit != nil {
		if err := s.PeriodCredit.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails struct {
	// The list of usage details.
	//
	// example:
	//
	// [{"model":"qwen-plus","usedAmount":210}]
	Items []*GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The current page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 100
	TotalSize *int32 `json:"totalSize,omitempty" xml:"totalSize,omitempty"`
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) String() string {
	return dara.Prettify(s)
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) GoString() string {
	return s.String()
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) GetItems() []*GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	return s.Items
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) GetTotalSize() *int32 {
	return s.TotalSize
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) SetItems(v []*GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails {
	s.Items = v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) SetPageNumber(v int32) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails {
	s.PageNumber = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) SetPageSize(v int32) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails {
	s.PageSize = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) SetTotalSize(v int32) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails {
	s.TotalSize = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetails) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems struct {
	// The consumption of cached tokens.
	//
	// example:
	//
	// 10
	CachedAmount *int64 `json:"cachedAmount,omitempty" xml:"cachedAmount,omitempty"`
	// The exact consumption of cached tokens. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 10.5
	CachedAmountDecimal *float64 `json:"cachedAmountDecimal,omitempty" xml:"cachedAmountDecimal,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// consumer-a
	Consumer *string `json:"consumer,omitempty" xml:"consumer,omitempty"`
	// The consumption of input tokens.
	//
	// example:
	//
	// 120
	InputAmount *int64 `json:"inputAmount,omitempty" xml:"inputAmount,omitempty"`
	// The exact consumption of input tokens. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 120.5
	InputAmountDecimal *float64 `json:"inputAmountDecimal,omitempty" xml:"inputAmountDecimal,omitempty"`
	// The name of the model.
	//
	// example:
	//
	// qwen-plus
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// The ID of the executed model card.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The ID of the model source during execution. This field is empty for legacy records.
	//
	// example:
	//
	// ms-d00000000000000000000
	ModelSourceId *string `json:"modelSourceId,omitempty" xml:"modelSourceId,omitempty"`
	// The snapshot of the model source name during execution.
	//
	// example:
	//
	// Model Studio model source
	ModelSourceName *string `json:"modelSourceName,omitempty" xml:"modelSourceName,omitempty"`
	// The consumption of output tokens.
	//
	// example:
	//
	// 80
	OutputAmount *int64 `json:"outputAmount,omitempty" xml:"outputAmount,omitempty"`
	// The exact consumption of output tokens. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 80.5
	OutputAmountDecimal *float64 `json:"outputAmountDecimal,omitempty" xml:"outputAmountDecimal,omitempty"`
	// The request ID.
	//
	// example:
	//
	// req-123456
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the executed service.
	//
	// example:
	//
	// svc-d00000000000000000000
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
	// The consumption or request time in YYYY-MM-DD format.
	//
	// example:
	//
	// 2026-06-05
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The total consumption.
	//
	// example:
	//
	// 210
	UsedAmount *int64 `json:"usedAmount,omitempty" xml:"usedAmount,omitempty"`
	// The exact total consumption. Decimals are supported in credit scenarios.
	//
	// example:
	//
	// 210.5
	UsedAmountDecimal *float64 `json:"usedAmountDecimal,omitempty" xml:"usedAmountDecimal,omitempty"`
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) String() string {
	return dara.Prettify(s)
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GoString() string {
	return s.String()
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetCachedAmount() *int64 {
	return s.CachedAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetCachedAmountDecimal() *float64 {
	return s.CachedAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetConsumer() *string {
	return s.Consumer
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetInputAmount() *int64 {
	return s.InputAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetInputAmountDecimal() *float64 {
	return s.InputAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetModel() *string {
	return s.Model
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetModelSourceId() *string {
	return s.ModelSourceId
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetModelSourceName() *string {
	return s.ModelSourceName
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetOutputAmount() *int64 {
	return s.OutputAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetOutputAmountDecimal() *float64 {
	return s.OutputAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetServiceId() *string {
	return s.ServiceId
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetStartTime() *string {
	return s.StartTime
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetUsedAmount() *int64 {
	return s.UsedAmount
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) GetUsedAmountDecimal() *float64 {
	return s.UsedAmountDecimal
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetCachedAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.CachedAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetCachedAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.CachedAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetConsumer(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.Consumer = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetInputAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.InputAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetInputAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.InputAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetModel(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.Model = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetModelCardId(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.ModelCardId = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetModelSourceId(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.ModelSourceId = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetModelSourceName(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.ModelSourceName = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetOutputAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.OutputAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetOutputAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.OutputAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetRequestId(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.RequestId = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetServiceId(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.ServiceId = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetStartTime(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.StartTime = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetUsedAmount(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.UsedAmount = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) SetUsedAmountDecimal(v float64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems {
	s.UsedAmountDecimal = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataDetailsItems) Validate() error {
	return dara.Validate(s)
}

type GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit struct {
	// The sum of the remaining base quota and the remaining top-up package quota for this rule, in credits. This field is not returned when it cannot be confirmed. A missing value does not indicate 0.
	//
	// example:
	//
	// 11.6
	Available *string `json:"available,omitempty" xml:"available,omitempty"`
	// The base quota and its usage for the current period, excluding the usage covered by the top-up package.
	Base *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase `json:"base,omitempty" xml:"base,omitempty" type:"Struct"`
	// Indicates whether the current gateway and binding are eligible for a top-up.
	//
	// example:
	//
	// true
	CanRecharge *bool `json:"canRecharge,omitempty" xml:"canRecharge,omitempty"`
	// The configuration and usage of the top-up package for the current period. This field is not returned when there is no active package.
	PackageBalance *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance `json:"packageBalance,omitempty" xml:"packageBalance,omitempty" type:"Struct"`
	// Indicates whether the current top-up package has an accepted but unconfirmed top-up operation.
	//
	// example:
	//
	// false
	PendingRecharge *bool `json:"pendingRecharge,omitempty" xml:"pendingRecharge,omitempty"`
	// The period type. Valid values: day, week, and month.
	//
	// example:
	//
	// day
	PeriodType *string `json:"periodType,omitempty" xml:"periodType,omitempty"`
	// The verification value that identifies the current binding and metering period. Pass this value as is in the top-up request to lock the top-up target.
	//
	// example:
	//
	// opaque-window-context
	RechargeContext *string `json:"rechargeContext,omitempty" xml:"rechargeContext,omitempty"`
	// The time zone used by the rule.
	//
	// example:
	//
	// UTC+8
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
	// The total amount of credits actually consumed in the current period, including the usage covered by the base quota and the top-up package, as well as the overage.
	//
	// example:
	//
	// 88.4
	TotalUsed *string `json:"totalUsed,omitempty" xml:"totalUsed,omitempty"`
	// The usage status. If the usage data is abnormal, such as a format error, Invalid is returned. In this case, available is not returned, and canRecharge is false. This field is not returned when the usage is normal.
	//
	// example:
	//
	// Invalid
	UsageStatus *string `json:"usageStatus,omitempty" xml:"usageStatus,omitempty"`
	// The window alignment method. Valid values: calendar (natural period), epoch (custom period).
	//
	// example:
	//
	// calendar
	WindowAlignment *string `json:"windowAlignment,omitempty" xml:"windowAlignment,omitempty"`
	// The end time of the metering period. It is a UNIX timestamp in seconds. The top-up package expires at this time.
	//
	// example:
	//
	// 1797350400
	WindowEnd *int64 `json:"windowEnd,omitempty" xml:"windowEnd,omitempty"`
	// The start time of the metering period. It is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1797264000
	WindowStart *int64 `json:"windowStart,omitempty" xml:"windowStart,omitempty"`
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) String() string {
	return dara.Prettify(s)
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GoString() string {
	return s.String()
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetAvailable() *string {
	return s.Available
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetBase() *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase {
	return s.Base
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetCanRecharge() *bool {
	return s.CanRecharge
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetPackageBalance() *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	return s.PackageBalance
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetPendingRecharge() *bool {
	return s.PendingRecharge
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetPeriodType() *string {
	return s.PeriodType
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetRechargeContext() *string {
	return s.RechargeContext
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetTimezone() *string {
	return s.Timezone
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetTotalUsed() *string {
	return s.TotalUsed
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetUsageStatus() *string {
	return s.UsageStatus
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetWindowAlignment() *string {
	return s.WindowAlignment
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetWindowEnd() *int64 {
	return s.WindowEnd
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) GetWindowStart() *int64 {
	return s.WindowStart
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetAvailable(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.Available = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetBase(v *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.Base = v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetCanRecharge(v bool) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.CanRecharge = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetPackageBalance(v *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.PackageBalance = v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetPendingRecharge(v bool) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.PendingRecharge = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetPeriodType(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.PeriodType = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetRechargeContext(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.RechargeContext = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetTimezone(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.Timezone = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetTotalUsed(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.TotalUsed = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetUsageStatus(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.UsageStatus = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetWindowAlignment(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.WindowAlignment = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetWindowEnd(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.WindowEnd = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) SetWindowStart(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit {
	s.WindowStart = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCredit) Validate() error {
	if s.Base != nil {
		if err := s.Base.Validate(); err != nil {
			return err
		}
	}
	if s.PackageBalance != nil {
		if err := s.PackageBalance.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase struct {
	// The amount by which the base usage exceeds the base quota, in credits. The value is 0 if there is no overage.
	//
	// example:
	//
	// 0
	Overage *string `json:"overage,omitempty" xml:"overage,omitempty"`
	// The base quota configured for the period rule, in credits, excluding the top-up package quota.
	//
	// example:
	//
	// 50
	Quota *string `json:"quota,omitempty" xml:"quota,omitempty"`
	// The remaining amount of the base quota, in credits. The value is 0 if the quota is exhausted or exceeded.
	//
	// example:
	//
	// 0
	Remaining *string `json:"remaining,omitempty" xml:"remaining,omitempty"`
	// The actual credit usage covered by the base quota in the current period, including the overage of the base quota.
	//
	// example:
	//
	// 50
	Used *string `json:"used,omitempty" xml:"used,omitempty"`
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) String() string {
	return dara.Prettify(s)
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) GoString() string {
	return s.String()
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) GetOverage() *string {
	return s.Overage
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) GetQuota() *string {
	return s.Quota
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) GetRemaining() *string {
	return s.Remaining
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) GetUsed() *string {
	return s.Used
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) SetOverage(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase {
	s.Overage = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) SetQuota(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase {
	s.Quota = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) SetRemaining(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase {
	s.Remaining = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) SetUsed(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase {
	s.Used = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditBase) Validate() error {
	return dara.Validate(s)
}

type GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance struct {
	// The cumulative configured quota of the top-up package that has been accepted, which may include top-ups that have not yet been confirmed and delivered.
	//
	// example:
	//
	// 70
	ConfiguredQuota *string `json:"configuredQuota,omitempty" xml:"configuredQuota,omitempty"`
	// The amount by which the top-up package usage exceeds the confirmed quota, in credits. The value is 0 if there is no overage.
	//
	// example:
	//
	// 0
	Overage *string `json:"overage,omitempty" xml:"overage,omitempty"`
	// The confirmed and delivered quota of the top-up package, in credits. When a renewal top-up is pending confirmation, the previously confirmed quota is still displayed. This field may not be returned if the initial top-up or reset has not been confirmed.
	//
	// example:
	//
	// 50
	Quota *string `json:"quota,omitempty" xml:"quota,omitempty"`
	// The remaining quota of the top-up package, in credits. The value is 0 if the quota is exhausted or exceeded.
	//
	// example:
	//
	// 11.6
	Remaining *string `json:"remaining,omitempty" xml:"remaining,omitempty"`
	// The start time of the top-up package. It is a UNIX timestamp in seconds. It is recorded during the initial top-up, remains unchanged during renewal top-ups, and is updated to the reset time when the period is reset and switched.
	//
	// example:
	//
	// 1797314400
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The delivery status of the top-up package configuration. Pending indicates to be delivered, Unknown indicates the result is to be verified, and Effective indicates confirmed and delivered.
	//
	// example:
	//
	// Pending
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The actual credit usage covered by the top-up package in the current period, including the amount that exceeds the top-up package quota.
	//
	// example:
	//
	// 38.4
	Used *string `json:"used,omitempty" xml:"used,omitempty"`
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) String() string {
	return dara.Prettify(s)
}

func (s GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GoString() string {
	return s.String()
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GetConfiguredQuota() *string {
	return s.ConfiguredQuota
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GetOverage() *string {
	return s.Overage
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GetQuota() *string {
	return s.Quota
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GetRemaining() *string {
	return s.Remaining
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GetStartTime() *int64 {
	return s.StartTime
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GetStatus() *string {
	return s.Status
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) GetUsed() *string {
	return s.Used
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) SetConfiguredQuota(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	s.ConfiguredQuota = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) SetOverage(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	s.Overage = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) SetQuota(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	s.Quota = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) SetRemaining(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	s.Remaining = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) SetStartTime(v int64) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	s.StartTime = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) SetStatus(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	s.Status = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) SetUsed(v string) *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance {
	s.Used = &v
	return s
}

func (s *GetGatewayQuotaRuleSubjectUsageResponseBodyDataPeriodCreditPackageBalance) Validate() error {
	return dara.Validate(s)
}
