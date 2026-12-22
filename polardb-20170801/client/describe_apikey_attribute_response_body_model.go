// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeApikeyAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*DescribeApikeyAttributeResponseBodyItems) *DescribeApikeyAttributeResponseBody
	GetItems() []*DescribeApikeyAttributeResponseBodyItems
	SetRequestId(v string) *DescribeApikeyAttributeResponseBody
	GetRequestId() *string
}

type DescribeApikeyAttributeResponseBody struct {
	// The list of consumer objects.
	//
	// example:
	//
	// [{"consumer":{"consumerId":"c-2ze3x6i1d7g5rto28","gwClusterId":"pg-example","name":"campaign-user-1","consumerGroupId":"cg-example","consumerTag":"campaign-user-1","apiKey":"sk-****","status":"Active","gmtCreated":"2026-12-15 10:00:00","gmtModified":"2026-12-15 10:00:00","expireTime":"2026-12-21T09:42:13Z","budgetLimit":12345,"budgetUsed":271,"budgetRemaining":12074},"usageStatistics":[{"gwClusterId":"pg-example","dimensionType":"Consumer","dimensionRefId":"c-2ze3x6i1d7g5rto28","totalInputToken":"1200","totalOutputToken":"300","totalCacheToken":"0","totalCostPoints":"271","monthlyInputToken":"1200","monthlyOutputToken":"300","monthlyCacheToken":"0","monthlyCostPoints":"271","totalToken":"1500","monthlyToken":"1500"}]}]
	Items []*DescribeApikeyAttributeResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// F3322AFE-083E-4D77-A074-421301******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeApikeyAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeApikeyAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeApikeyAttributeResponseBody) GetItems() []*DescribeApikeyAttributeResponseBodyItems {
	return s.Items
}

func (s *DescribeApikeyAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeApikeyAttributeResponseBody) SetItems(v []*DescribeApikeyAttributeResponseBodyItems) *DescribeApikeyAttributeResponseBody {
	s.Items = v
	return s
}

func (s *DescribeApikeyAttributeResponseBody) SetRequestId(v string) *DescribeApikeyAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBody) Validate() error {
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

type DescribeApikeyAttributeResponseBodyItems struct {
	// The consumer information.
	//
	// example:
	//
	// {"consumerId":"c-2ze3x6i1d7g5rto28","gwClusterId":"pg-example","name":"campaign-user-1","consumerGroupId":"cg-example","consumerTag":"campaign-user-1","apiKey":"sk-****","status":"Active","gmtCreated":"2026-12-15 10:00:00","gmtModified":"2026-12-15 10:00:00","expireTime":"2026-12-21T09:42:13Z","budgetLimit":12345,"budgetUsed":271,"budgetRemaining":12074}
	Consumer *DescribeApikeyAttributeResponseBodyItemsConsumer `json:"Consumer,omitempty" xml:"Consumer,omitempty" type:"Struct"`
	// The usage statistics records of the consumer.
	//
	// example:
	//
	// [{"gwClusterId":"pg-example","dimensionType":"Consumer","dimensionRefId":"c-2ze3x6i1d7g5rto28","totalInputToken":"1200","totalOutputToken":"300","totalCacheToken":"0","totalCostPoints":"271","monthlyInputToken":"1200","monthlyOutputToken":"300","monthlyCacheToken":"0","monthlyCostPoints":"271","totalToken":"1500","monthlyToken":"1500"}]
	UsageStatistics []*DescribeApikeyAttributeResponseBodyItemsUsageStatistics `json:"UsageStatistics,omitempty" xml:"UsageStatistics,omitempty" type:"Repeated"`
}

func (s DescribeApikeyAttributeResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeApikeyAttributeResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeApikeyAttributeResponseBodyItems) GetConsumer() *DescribeApikeyAttributeResponseBodyItemsConsumer {
	return s.Consumer
}

func (s *DescribeApikeyAttributeResponseBodyItems) GetUsageStatistics() []*DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	return s.UsageStatistics
}

func (s *DescribeApikeyAttributeResponseBodyItems) SetConsumer(v *DescribeApikeyAttributeResponseBodyItemsConsumer) *DescribeApikeyAttributeResponseBodyItems {
	s.Consumer = v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItems) SetUsageStatistics(v []*DescribeApikeyAttributeResponseBodyItemsUsageStatistics) *DescribeApikeyAttributeResponseBodyItems {
	s.UsageStatistics = v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItems) Validate() error {
	if s.Consumer != nil {
		if err := s.Consumer.Validate(); err != nil {
			return err
		}
	}
	if s.UsageStatistics != nil {
		for _, item := range s.UsageStatistics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeApikeyAttributeResponseBodyItemsConsumer struct {
	// The API key.
	//
	// example:
	//
	// 6c4b1f0317cd4fd7a5b446d3503d**
	ApiKey *string `json:"ApiKey,omitempty" xml:"ApiKey,omitempty"`
	// The total quota of the current API key, in points. This parameter is not returned if the API key does not have an independent quota or the quota cannot be queried.
	//
	// example:
	//
	// 12345
	BudgetLimit *int64 `json:"BudgetLimit,omitempty" xml:"BudgetLimit,omitempty"`
	// The remaining quota of the current API key, in points. The remaining quota is calculated by subtracting the used quota from the total quota, with a minimum value of 0. This parameter is not returned if any quota is unknown.
	//
	// example:
	//
	// 12074
	BudgetRemaining *int64 `json:"BudgetRemaining,omitempty" xml:"BudgetRemaining,omitempty"`
	// The used quota of the current API key, in points. Quota control takes effect asynchronously, so the used quota may exceed the total quota. This parameter is not returned if the quota cannot be queried.
	//
	// example:
	//
	// 271
	BudgetUsed *int64 `json:"BudgetUsed,omitempty" xml:"BudgetUsed,omitempty"`
	// The ID of the consumer group.
	//
	// example:
	//
	// cg-bq6rcdjp02vt
	ConsumerGroupId *string `json:"ConsumerGroupId,omitempty" xml:"ConsumerGroupId,omitempty"`
	// The consumer ID.
	//
	// example:
	//
	// c-71qh3pscbd3i
	ConsumerId *string `json:"ConsumerId,omitempty" xml:"ConsumerId,omitempty"`
	// The tag of the consumer.
	//
	// example:
	//
	// test
	ConsumerTag *string `json:"ConsumerTag,omitempty" xml:"ConsumerTag,omitempty"`
	// The time when the consumer was created. The time follows the ISO 8601 standard in the YYYY-MM-DDTHH:mm:ssZ format. The time is displayed in UTC.
	//
	// example:
	//
	// 2021-07-18T07:32:30Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The expiration time of the prepaid API key. The time follows the ISO 8601 standard and includes the time zone. This parameter is not returned if the expiration time is not set or cannot be queried.
	//
	// example:
	//
	// 2026-12-21T09:42:13Z
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The gateway instance ID.
	//
	// example:
	//
	// pg-2ze5n62ef4s165***
	GwClusterId *string `json:"GwClusterId,omitempty" xml:"GwClusterId,omitempty"`
	// The time when the consumer was last updated. The time follows the ISO 8601 standard in the YYYY-MM-DDTHH:mm:ssZ format. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-04-10T01:48:25Z
	ModifyTime *string `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the consumer.
	//
	// example:
	//
	// Enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeApikeyAttributeResponseBodyItemsConsumer) String() string {
	return dara.Prettify(s)
}

func (s DescribeApikeyAttributeResponseBodyItemsConsumer) GoString() string {
	return s.String()
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetApiKey() *string {
	return s.ApiKey
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetBudgetLimit() *int64 {
	return s.BudgetLimit
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetBudgetRemaining() *int64 {
	return s.BudgetRemaining
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetBudgetUsed() *int64 {
	return s.BudgetUsed
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetConsumerTag() *string {
	return s.ConsumerTag
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetGwClusterId() *string {
	return s.GwClusterId
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetModifyTime() *string {
	return s.ModifyTime
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetName() *string {
	return s.Name
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) GetStatus() *string {
	return s.Status
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetApiKey(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.ApiKey = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetBudgetLimit(v int64) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.BudgetLimit = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetBudgetRemaining(v int64) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.BudgetRemaining = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetBudgetUsed(v int64) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.BudgetUsed = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetConsumerGroupId(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.ConsumerGroupId = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetConsumerId(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.ConsumerId = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetConsumerTag(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.ConsumerTag = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetCreateTime(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.CreateTime = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetExpireTime(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.ExpireTime = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetGwClusterId(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.GwClusterId = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetModifyTime(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.ModifyTime = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetName(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.Name = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) SetStatus(v string) *DescribeApikeyAttributeResponseBodyItemsConsumer {
	s.Status = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsConsumer) Validate() error {
	return dara.Validate(s)
}

type DescribeApikeyAttributeResponseBodyItemsUsageStatistics struct {
	// The dimension reference ID, which is the consumer ID.
	//
	// example:
	//
	// c-xxxxxx
	DimensionRefId *string `json:"DimensionRefId,omitempty" xml:"DimensionRefId,omitempty"`
	// The statistical dimension, which is typically Consumer.
	//
	// example:
	//
	// Consumer
	DimensionType *string `json:"DimensionType,omitempty" xml:"DimensionType,omitempty"`
	// The gateway instance ID.
	//
	// example:
	//
	// pg-bp1ln7w98yrhzz7i2
	GwClusterId *string `json:"GwClusterId,omitempty" xml:"GwClusterId,omitempty"`
	// The number of cached tokens in the current month.
	//
	// example:
	//
	// 10
	MonthlyCacheToken *string `json:"MonthlyCacheToken,omitempty" xml:"MonthlyCacheToken,omitempty"`
	// The number of consumed points in the current month.
	//
	// example:
	//
	// 10
	MonthlyCostPoints *string `json:"MonthlyCostPoints,omitempty" xml:"MonthlyCostPoints,omitempty"`
	// The number of input tokens in the current month.
	//
	// example:
	//
	// 10
	MonthlyInputToken *string `json:"MonthlyInputToken,omitempty" xml:"MonthlyInputToken,omitempty"`
	// The number of output tokens in the current month.
	//
	// example:
	//
	// 10
	MonthlyOutputToken *string `json:"MonthlyOutputToken,omitempty" xml:"MonthlyOutputToken,omitempty"`
	// The number of tokens in the current month.
	//
	// example:
	//
	// 10
	MonthlyToken *string `json:"MonthlyToken,omitempty" xml:"MonthlyToken,omitempty"`
	// The total number of cached tokens.
	//
	// example:
	//
	// 10
	TotalCacheToken *string `json:"TotalCacheToken,omitempty" xml:"TotalCacheToken,omitempty"`
	// The total number of consumed points.
	//
	// example:
	//
	// 10
	TotalCostPoints *string `json:"TotalCostPoints,omitempty" xml:"TotalCostPoints,omitempty"`
	// The total number of input tokens.
	//
	// example:
	//
	// 10
	TotalInputToken *string `json:"TotalInputToken,omitempty" xml:"TotalInputToken,omitempty"`
	// The total number of output tokens.
	//
	// example:
	//
	// 10
	TotalOutputToken *string `json:"TotalOutputToken,omitempty" xml:"TotalOutputToken,omitempty"`
	// The total number of tokens.
	//
	// example:
	//
	// 10
	TotalToken *string `json:"TotalToken,omitempty" xml:"TotalToken,omitempty"`
}

func (s DescribeApikeyAttributeResponseBodyItemsUsageStatistics) String() string {
	return dara.Prettify(s)
}

func (s DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GoString() string {
	return s.String()
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetDimensionRefId() *string {
	return s.DimensionRefId
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetDimensionType() *string {
	return s.DimensionType
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetGwClusterId() *string {
	return s.GwClusterId
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetMonthlyCacheToken() *string {
	return s.MonthlyCacheToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetMonthlyCostPoints() *string {
	return s.MonthlyCostPoints
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetMonthlyInputToken() *string {
	return s.MonthlyInputToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetMonthlyOutputToken() *string {
	return s.MonthlyOutputToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetMonthlyToken() *string {
	return s.MonthlyToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetTotalCacheToken() *string {
	return s.TotalCacheToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetTotalCostPoints() *string {
	return s.TotalCostPoints
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetTotalInputToken() *string {
	return s.TotalInputToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetTotalOutputToken() *string {
	return s.TotalOutputToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) GetTotalToken() *string {
	return s.TotalToken
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetDimensionRefId(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.DimensionRefId = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetDimensionType(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.DimensionType = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetGwClusterId(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.GwClusterId = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetMonthlyCacheToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.MonthlyCacheToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetMonthlyCostPoints(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.MonthlyCostPoints = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetMonthlyInputToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.MonthlyInputToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetMonthlyOutputToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.MonthlyOutputToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetMonthlyToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.MonthlyToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetTotalCacheToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.TotalCacheToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetTotalCostPoints(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.TotalCostPoints = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetTotalInputToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.TotalInputToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetTotalOutputToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.TotalOutputToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) SetTotalToken(v string) *DescribeApikeyAttributeResponseBodyItemsUsageStatistics {
	s.TotalToken = &v
	return s
}

func (s *DescribeApikeyAttributeResponseBodyItemsUsageStatistics) Validate() error {
	return dara.Validate(s)
}
