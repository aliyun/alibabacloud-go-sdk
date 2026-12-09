// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConsumeDetailSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListConsumeDetailSummaryResponseBodyData) *ListConsumeDetailSummaryResponseBody
	GetData() []*ListConsumeDetailSummaryResponseBodyData
	SetMaxResults(v int32) *ListConsumeDetailSummaryResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListConsumeDetailSummaryResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListConsumeDetailSummaryResponseBody
	GetRequestId() *string
}

type ListConsumeDetailSummaryResponseBody struct {
	Data []*ListConsumeDetailSummaryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// example:
	//
	// eyJwYWdlIjoyfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// example:
	//
	// 12345678-1234-4ABC-8DEF-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListConsumeDetailSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryResponseBody) GetData() []*ListConsumeDetailSummaryResponseBodyData {
	return s.Data
}

func (s *ListConsumeDetailSummaryResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListConsumeDetailSummaryResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListConsumeDetailSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListConsumeDetailSummaryResponseBody) SetData(v []*ListConsumeDetailSummaryResponseBodyData) *ListConsumeDetailSummaryResponseBody {
	s.Data = v
	return s
}

func (s *ListConsumeDetailSummaryResponseBody) SetMaxResults(v int32) *ListConsumeDetailSummaryResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBody) SetNextToken(v string) *ListConsumeDetailSummaryResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBody) SetRequestId(v string) *ListConsumeDetailSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBody) Validate() error {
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

type ListConsumeDetailSummaryResponseBodyData struct {
	// example:
	//
	// 0
	AmountAfterDiscount *string `json:"AmountAfterDiscount,omitempty" xml:"AmountAfterDiscount,omitempty"`
	// example:
	//
	// 0
	AmountAfterSubscriptionDeduction *string `json:"AmountAfterSubscriptionDeduction,omitempty" xml:"AmountAfterSubscriptionDeduction,omitempty"`
	// example:
	//
	// 2025-08-06
	BillingDate *string `json:"BillingDate,omitempty" xml:"BillingDate,omitempty"`
	// example:
	//
	// 官网目录价 × 用量 × 时长
	BillingFormula *string `json:"BillingFormula,omitempty" xml:"BillingFormula,omitempty"`
	// example:
	//
	// instance_type
	BillingItemCode *string `json:"BillingItemCode,omitempty" xml:"BillingItemCode,omitempty"`
	// example:
	//
	// 实例规格
	BillingItemName *string `json:"BillingItemName,omitempty" xml:"BillingItemName,omitempty"`
	// example:
	//
	// 2025-08
	BillingMonth *string `json:"BillingMonth,omitempty" xml:"BillingMonth,omitempty"`
	// example:
	//
	// 1
	ChargeDuration *string `json:"ChargeDuration,omitempty" xml:"ChargeDuration,omitempty"`
	// example:
	//
	// 小时
	ChargeDurationUnit *string `json:"ChargeDurationUnit,omitempty" xml:"ChargeDurationUnit,omitempty"`
	// example:
	//
	// ecs
	CommodityCode *string `json:"CommodityCode,omitempty" xml:"CommodityCode,omitempty"`
	// example:
	//
	// 云服务器（按量付费）
	CommodityName *string `json:"CommodityName,omitempty" xml:"CommodityName,omitempty"`
	// example:
	//
	// 后付费
	ConsumeType *string `json:"ConsumeType,omitempty" xml:"ConsumeType,omitempty"`
	// example:
	//
	// 0
	CouponDeductionAmount *string `json:"CouponDeductionAmount,omitempty" xml:"CouponDeductionAmount,omitempty"`
	// example:
	//
	// CNY
	Currency *string `json:"Currency,omitempty" xml:"Currency,omitempty"`
	// example:
	//
	// 0
	DiscountAmount *string `json:"DiscountAmount,omitempty" xml:"DiscountAmount,omitempty"`
	// example:
	//
	// 5
	GrossAmount *string `json:"GrossAmount,omitempty" xml:"GrossAmount,omitempty"`
	// example:
	//
	// i-example001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// example:
	//
	// example-resource
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// example:
	//
	// ecs.g6.xlarge
	InstanceSpec *string `json:"InstanceSpec,omitempty" xml:"InstanceSpec,omitempty"`
	// example:
	//
	// 202508_0103v1_001_0c89...
	LineItemId *string `json:"LineItemId,omitempty" xml:"LineItemId,omitempty"`
	// example:
	//
	// 云资源按量费用
	LineItemType *string `json:"LineItemType,omitempty" xml:"LineItemType,omitempty"`
	// example:
	//
	// 1
	ListPrice *string `json:"ListPrice,omitempty" xml:"ListPrice,omitempty"`
	// example:
	//
	// 元/台/小时
	ListPriceUnit *string `json:"ListPriceUnit,omitempty" xml:"ListPriceUnit,omitempty"`
	// example:
	//
	// 0
	PayableAmount *string `json:"PayableAmount,omitempty" xml:"PayableAmount,omitempty"`
	// example:
	//
	// ecs
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// example:
	//
	// 云服务器 ECS
	ProductName *string `json:"ProductName,omitempty" xml:"ProductName,omitempty"`
	// example:
	//
	// 实例规格：ecs.g6.xlarge
	PurchaseConfiguration *string `json:"PurchaseConfiguration,omitempty" xml:"PurchaseConfiguration,omitempty"`
	// example:
	//
	// 华东2（上海）
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// example:
	//
	// cn-shanghai
	RegionCode *string `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	// example:
	//
	// i-example001
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// example:
	//
	// owner@example.com
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// example:
	//
	// 1234567890123457
	ResourceOwnerAccountId *string `json:"ResourceOwnerAccountId,omitempty" xml:"ResourceOwnerAccountId,omitempty"`
	// example:
	//
	// buyer@example.com
	ResourcePurchaseAccount *string `json:"ResourcePurchaseAccount,omitempty" xml:"ResourcePurchaseAccount,omitempty"`
	// example:
	//
	// 1234567890123456
	ResourcePurchaseAccountId *string `json:"ResourcePurchaseAccountId,omitempty" xml:"ResourcePurchaseAccountId,omitempty"`
	// example:
	//
	// 阿里云计算有限公司
	ServiceEntity *string `json:"ServiceEntity,omitempty" xml:"ServiceEntity,omitempty"`
	// example:
	//
	// 2
	SubscriptionDeductAmount *string `json:"SubscriptionDeductAmount,omitempty" xml:"SubscriptionDeductAmount,omitempty"`
	// example:
	//
	// 5
	SubscriptionDeductGrossAmount *string `json:"SubscriptionDeductGrossAmount,omitempty" xml:"SubscriptionDeductGrossAmount,omitempty"`
	// example:
	//
	// 5
	Usage *string `json:"Usage,omitempty" xml:"Usage,omitempty"`
	// example:
	//
	// 台
	UsageUnit *string `json:"UsageUnit,omitempty" xml:"UsageUnit,omitempty"`
}

func (s ListConsumeDetailSummaryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetAmountAfterDiscount() *string {
	return s.AmountAfterDiscount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetAmountAfterSubscriptionDeduction() *string {
	return s.AmountAfterSubscriptionDeduction
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetBillingDate() *string {
	return s.BillingDate
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetBillingFormula() *string {
	return s.BillingFormula
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetBillingItemCode() *string {
	return s.BillingItemCode
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetBillingItemName() *string {
	return s.BillingItemName
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetBillingMonth() *string {
	return s.BillingMonth
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetChargeDuration() *string {
	return s.ChargeDuration
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetChargeDurationUnit() *string {
	return s.ChargeDurationUnit
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetCommodityName() *string {
	return s.CommodityName
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetConsumeType() *string {
	return s.ConsumeType
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetCouponDeductionAmount() *string {
	return s.CouponDeductionAmount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetCurrency() *string {
	return s.Currency
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetDiscountAmount() *string {
	return s.DiscountAmount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetGrossAmount() *string {
	return s.GrossAmount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetInstanceSpec() *string {
	return s.InstanceSpec
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetLineItemId() *string {
	return s.LineItemId
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetLineItemType() *string {
	return s.LineItemType
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetListPrice() *string {
	return s.ListPrice
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetListPriceUnit() *string {
	return s.ListPriceUnit
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetPayableAmount() *string {
	return s.PayableAmount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetProductName() *string {
	return s.ProductName
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetPurchaseConfiguration() *string {
	return s.PurchaseConfiguration
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetResourceOwnerAccountId() *string {
	return s.ResourceOwnerAccountId
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetResourcePurchaseAccount() *string {
	return s.ResourcePurchaseAccount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetResourcePurchaseAccountId() *string {
	return s.ResourcePurchaseAccountId
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetServiceEntity() *string {
	return s.ServiceEntity
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetSubscriptionDeductAmount() *string {
	return s.SubscriptionDeductAmount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetSubscriptionDeductGrossAmount() *string {
	return s.SubscriptionDeductGrossAmount
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetUsage() *string {
	return s.Usage
}

func (s *ListConsumeDetailSummaryResponseBodyData) GetUsageUnit() *string {
	return s.UsageUnit
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetAmountAfterDiscount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.AmountAfterDiscount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetAmountAfterSubscriptionDeduction(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.AmountAfterSubscriptionDeduction = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetBillingDate(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.BillingDate = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetBillingFormula(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.BillingFormula = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetBillingItemCode(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.BillingItemCode = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetBillingItemName(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.BillingItemName = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetBillingMonth(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.BillingMonth = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetChargeDuration(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ChargeDuration = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetChargeDurationUnit(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ChargeDurationUnit = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetCommodityCode(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.CommodityCode = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetCommodityName(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.CommodityName = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetConsumeType(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ConsumeType = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetCouponDeductionAmount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.CouponDeductionAmount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetCurrency(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.Currency = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetDiscountAmount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.DiscountAmount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetGrossAmount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.GrossAmount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetInstanceId(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetInstanceName(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.InstanceName = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetInstanceSpec(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.InstanceSpec = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetLineItemId(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.LineItemId = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetLineItemType(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.LineItemType = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetListPrice(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ListPrice = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetListPriceUnit(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ListPriceUnit = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetPayableAmount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.PayableAmount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetProductCode(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ProductCode = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetProductName(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ProductName = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetPurchaseConfiguration(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.PurchaseConfiguration = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetRegion(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.Region = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetRegionCode(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.RegionCode = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetResourceId(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ResourceId = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetResourceOwnerAccount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetResourceOwnerAccountId(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ResourceOwnerAccountId = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetResourcePurchaseAccount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ResourcePurchaseAccount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetResourcePurchaseAccountId(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ResourcePurchaseAccountId = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetServiceEntity(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.ServiceEntity = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetSubscriptionDeductAmount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.SubscriptionDeductAmount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetSubscriptionDeductGrossAmount(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.SubscriptionDeductGrossAmount = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetUsage(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.Usage = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) SetUsageUnit(v string) *ListConsumeDetailSummaryResponseBodyData {
	s.UsageUnit = &v
	return s
}

func (s *ListConsumeDetailSummaryResponseBodyData) Validate() error {
	return dara.Validate(s)
}
