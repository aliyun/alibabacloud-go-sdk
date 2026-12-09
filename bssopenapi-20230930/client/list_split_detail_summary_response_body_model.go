// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSplitDetailSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListSplitDetailSummaryResponseBodyData) *ListSplitDetailSummaryResponseBody
	GetData() []*ListSplitDetailSummaryResponseBodyData
	SetMaxResults(v int32) *ListSplitDetailSummaryResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListSplitDetailSummaryResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListSplitDetailSummaryResponseBody
	GetRequestId() *string
}

type ListSplitDetailSummaryResponseBody struct {
	Data []*ListSplitDetailSummaryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// example:
	//
	// example-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListSplitDetailSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryResponseBody) GetData() []*ListSplitDetailSummaryResponseBodyData {
	return s.Data
}

func (s *ListSplitDetailSummaryResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSplitDetailSummaryResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSplitDetailSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSplitDetailSummaryResponseBody) SetData(v []*ListSplitDetailSummaryResponseBodyData) *ListSplitDetailSummaryResponseBody {
	s.Data = v
	return s
}

func (s *ListSplitDetailSummaryResponseBody) SetMaxResults(v int32) *ListSplitDetailSummaryResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBody) SetNextToken(v string) *ListSplitDetailSummaryResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBody) SetRequestId(v string) *ListSplitDetailSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBody) Validate() error {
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

type ListSplitDetailSummaryResponseBodyData struct {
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
	// 云服务器ECS-按量付费
	CommodityName *string `json:"CommodityName,omitempty" xml:"CommodityName,omitempty"`
	// example:
	//
	// 后付费
	ConsumeType *string `json:"ConsumeType,omitempty" xml:"ConsumeType,omitempty"`
	// example:
	//
	// {"业务线":"零售"}
	CostCategories *string `json:"CostCategories,omitempty" xml:"CostCategories,omitempty"`
	// example:
	//
	// 研发部
	CostCenter *string `json:"CostCenter,omitempty" xml:"CostCenter,omitempty"`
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
	// ecs.g6.xlarge
	InstanceSpec *string `json:"InstanceSpec,omitempty" xml:"InstanceSpec,omitempty"`
	// example:
	//
	// 203.0.113.10
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// example:
	//
	// 10.0.0.10
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// example:
	//
	// example-line-001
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
	// 4 vCPU 16 GiB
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
	// 生产环境
	ResourceGroup *string `json:"ResourceGroup,omitempty" xml:"ResourceGroup,omitempty"`
	// example:
	//
	// i-example001
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// example:
	//
	// web-prod-01
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
	// example:
	//
	// owner@example.com
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// example:
	//
	// 1000000000000002
	ResourceOwnerAccountId *string `json:"ResourceOwnerAccountId,omitempty" xml:"ResourceOwnerAccountId,omitempty"`
	// example:
	//
	// purchase@example.com
	ResourcePurchaseAccount *string `json:"ResourcePurchaseAccount,omitempty" xml:"ResourcePurchaseAccount,omitempty"`
	// example:
	//
	// 1000000000000001
	ResourcePurchaseAccountId *string `json:"ResourcePurchaseAccountId,omitempty" xml:"ResourcePurchaseAccountId,omitempty"`
	// example:
	//
	// {"department":"研发"}
	ResourceTag *string `json:"ResourceTag,omitempty" xml:"ResourceTag,omitempty"`
	// example:
	//
	// 阿里云计算有限公司
	ServiceEntity *string `json:"ServiceEntity,omitempty" xml:"ServiceEntity,omitempty"`
	// example:
	//
	// example-bucket
	SplitItemId *string `json:"SplitItemId,omitempty" xml:"SplitItemId,omitempty"`
	// example:
	//
	// example-bucket
	SplitItemName *string `json:"SplitItemName,omitempty" xml:"SplitItemName,omitempty"`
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
	// example:
	//
	// 上海可用区 B
	Zone *string `json:"Zone,omitempty" xml:"Zone,omitempty"`
}

func (s ListSplitDetailSummaryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryResponseBodyData) GetAmountAfterDiscount() *string {
	return s.AmountAfterDiscount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetAmountAfterSubscriptionDeduction() *string {
	return s.AmountAfterSubscriptionDeduction
}

func (s *ListSplitDetailSummaryResponseBodyData) GetBillingDate() *string {
	return s.BillingDate
}

func (s *ListSplitDetailSummaryResponseBodyData) GetBillingItemCode() *string {
	return s.BillingItemCode
}

func (s *ListSplitDetailSummaryResponseBodyData) GetBillingItemName() *string {
	return s.BillingItemName
}

func (s *ListSplitDetailSummaryResponseBodyData) GetBillingMonth() *string {
	return s.BillingMonth
}

func (s *ListSplitDetailSummaryResponseBodyData) GetChargeDuration() *string {
	return s.ChargeDuration
}

func (s *ListSplitDetailSummaryResponseBodyData) GetChargeDurationUnit() *string {
	return s.ChargeDurationUnit
}

func (s *ListSplitDetailSummaryResponseBodyData) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *ListSplitDetailSummaryResponseBodyData) GetCommodityName() *string {
	return s.CommodityName
}

func (s *ListSplitDetailSummaryResponseBodyData) GetConsumeType() *string {
	return s.ConsumeType
}

func (s *ListSplitDetailSummaryResponseBodyData) GetCostCategories() *string {
	return s.CostCategories
}

func (s *ListSplitDetailSummaryResponseBodyData) GetCostCenter() *string {
	return s.CostCenter
}

func (s *ListSplitDetailSummaryResponseBodyData) GetCouponDeductionAmount() *string {
	return s.CouponDeductionAmount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetCurrency() *string {
	return s.Currency
}

func (s *ListSplitDetailSummaryResponseBodyData) GetDiscountAmount() *string {
	return s.DiscountAmount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetGrossAmount() *string {
	return s.GrossAmount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListSplitDetailSummaryResponseBodyData) GetInstanceSpec() *string {
	return s.InstanceSpec
}

func (s *ListSplitDetailSummaryResponseBodyData) GetInternetIp() *string {
	return s.InternetIp
}

func (s *ListSplitDetailSummaryResponseBodyData) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *ListSplitDetailSummaryResponseBodyData) GetLineItemId() *string {
	return s.LineItemId
}

func (s *ListSplitDetailSummaryResponseBodyData) GetLineItemType() *string {
	return s.LineItemType
}

func (s *ListSplitDetailSummaryResponseBodyData) GetListPrice() *string {
	return s.ListPrice
}

func (s *ListSplitDetailSummaryResponseBodyData) GetListPriceUnit() *string {
	return s.ListPriceUnit
}

func (s *ListSplitDetailSummaryResponseBodyData) GetPayableAmount() *string {
	return s.PayableAmount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListSplitDetailSummaryResponseBodyData) GetProductName() *string {
	return s.ProductName
}

func (s *ListSplitDetailSummaryResponseBodyData) GetPurchaseConfiguration() *string {
	return s.PurchaseConfiguration
}

func (s *ListSplitDetailSummaryResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *ListSplitDetailSummaryResponseBodyData) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourceGroup() *string {
	return s.ResourceGroup
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourceName() *string {
	return s.ResourceName
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourceOwnerAccountId() *string {
	return s.ResourceOwnerAccountId
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourcePurchaseAccount() *string {
	return s.ResourcePurchaseAccount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourcePurchaseAccountId() *string {
	return s.ResourcePurchaseAccountId
}

func (s *ListSplitDetailSummaryResponseBodyData) GetResourceTag() *string {
	return s.ResourceTag
}

func (s *ListSplitDetailSummaryResponseBodyData) GetServiceEntity() *string {
	return s.ServiceEntity
}

func (s *ListSplitDetailSummaryResponseBodyData) GetSplitItemId() *string {
	return s.SplitItemId
}

func (s *ListSplitDetailSummaryResponseBodyData) GetSplitItemName() *string {
	return s.SplitItemName
}

func (s *ListSplitDetailSummaryResponseBodyData) GetSubscriptionDeductAmount() *string {
	return s.SubscriptionDeductAmount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetSubscriptionDeductGrossAmount() *string {
	return s.SubscriptionDeductGrossAmount
}

func (s *ListSplitDetailSummaryResponseBodyData) GetUsage() *string {
	return s.Usage
}

func (s *ListSplitDetailSummaryResponseBodyData) GetUsageUnit() *string {
	return s.UsageUnit
}

func (s *ListSplitDetailSummaryResponseBodyData) GetZone() *string {
	return s.Zone
}

func (s *ListSplitDetailSummaryResponseBodyData) SetAmountAfterDiscount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.AmountAfterDiscount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetAmountAfterSubscriptionDeduction(v string) *ListSplitDetailSummaryResponseBodyData {
	s.AmountAfterSubscriptionDeduction = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetBillingDate(v string) *ListSplitDetailSummaryResponseBodyData {
	s.BillingDate = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetBillingItemCode(v string) *ListSplitDetailSummaryResponseBodyData {
	s.BillingItemCode = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetBillingItemName(v string) *ListSplitDetailSummaryResponseBodyData {
	s.BillingItemName = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetBillingMonth(v string) *ListSplitDetailSummaryResponseBodyData {
	s.BillingMonth = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetChargeDuration(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ChargeDuration = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetChargeDurationUnit(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ChargeDurationUnit = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetCommodityCode(v string) *ListSplitDetailSummaryResponseBodyData {
	s.CommodityCode = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetCommodityName(v string) *ListSplitDetailSummaryResponseBodyData {
	s.CommodityName = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetConsumeType(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ConsumeType = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetCostCategories(v string) *ListSplitDetailSummaryResponseBodyData {
	s.CostCategories = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetCostCenter(v string) *ListSplitDetailSummaryResponseBodyData {
	s.CostCenter = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetCouponDeductionAmount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.CouponDeductionAmount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetCurrency(v string) *ListSplitDetailSummaryResponseBodyData {
	s.Currency = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetDiscountAmount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.DiscountAmount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetGrossAmount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.GrossAmount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetInstanceId(v string) *ListSplitDetailSummaryResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetInstanceSpec(v string) *ListSplitDetailSummaryResponseBodyData {
	s.InstanceSpec = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetInternetIp(v string) *ListSplitDetailSummaryResponseBodyData {
	s.InternetIp = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetIntranetIp(v string) *ListSplitDetailSummaryResponseBodyData {
	s.IntranetIp = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetLineItemId(v string) *ListSplitDetailSummaryResponseBodyData {
	s.LineItemId = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetLineItemType(v string) *ListSplitDetailSummaryResponseBodyData {
	s.LineItemType = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetListPrice(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ListPrice = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetListPriceUnit(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ListPriceUnit = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetPayableAmount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.PayableAmount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetProductCode(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ProductCode = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetProductName(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ProductName = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetPurchaseConfiguration(v string) *ListSplitDetailSummaryResponseBodyData {
	s.PurchaseConfiguration = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetRegion(v string) *ListSplitDetailSummaryResponseBodyData {
	s.Region = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetRegionCode(v string) *ListSplitDetailSummaryResponseBodyData {
	s.RegionCode = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourceGroup(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourceGroup = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourceId(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourceId = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourceName(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourceName = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourceOwnerAccount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourceOwnerAccountId(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourceOwnerAccountId = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourcePurchaseAccount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourcePurchaseAccount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourcePurchaseAccountId(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourcePurchaseAccountId = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetResourceTag(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ResourceTag = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetServiceEntity(v string) *ListSplitDetailSummaryResponseBodyData {
	s.ServiceEntity = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetSplitItemId(v string) *ListSplitDetailSummaryResponseBodyData {
	s.SplitItemId = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetSplitItemName(v string) *ListSplitDetailSummaryResponseBodyData {
	s.SplitItemName = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetSubscriptionDeductAmount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.SubscriptionDeductAmount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetSubscriptionDeductGrossAmount(v string) *ListSplitDetailSummaryResponseBodyData {
	s.SubscriptionDeductGrossAmount = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetUsage(v string) *ListSplitDetailSummaryResponseBodyData {
	s.Usage = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetUsageUnit(v string) *ListSplitDetailSummaryResponseBodyData {
	s.UsageUnit = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) SetZone(v string) *ListSplitDetailSummaryResponseBodyData {
	s.Zone = &v
	return s
}

func (s *ListSplitDetailSummaryResponseBodyData) Validate() error {
	return dara.Validate(s)
}
