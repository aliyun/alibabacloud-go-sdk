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
	// The split bill summary records on the current page. Each record corresponds to a split bill summary result at the selected daily or monthly granularity.
	Data []*ListSplitDetailSummaryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The maximum number of records returned per page for this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination cursor for the next page. An empty value indicates that the last page has been reached.
	//
	// example:
	//
	// example-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique identifier for this API request. You can provide this value when troubleshooting issues.
	//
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
	// The amount after discount. The amount after deducting the subscription-covered portion and bill discounts, which still includes the portion that can be offset by coupons.
	//
	// Amount after discount (AmountAfterDiscount) = Gross amount (GrossAmount) - Subscription deducted gross amount (SubscriptionDeductGrossAmount) - Discount amount (DiscountAmount).
	//
	// example:
	//
	// 0
	AmountAfterDiscount *string `json:"AmountAfterDiscount,omitempty" xml:"AmountAfterDiscount,omitempty"`
	// The amount after subscription deduction. The remaining pay-as-you-go costs after deducting the gross amount of the subscription-covered portion from the total gross amount.
	//
	// Amount after subscription deduction (AmountAfterSubscriptionDeduction) = Gross amount (GrossAmount) - Subscription deducted gross amount (SubscriptionDeductGrossAmount).
	//
	// In the example, the 5 CNY pay-as-you-go costs are fully covered by the savings plan, leaving 0 CNY.
	//
	// example:
	//
	// 0
	AmountAfterSubscriptionDeduction *string `json:"AmountAfterSubscriptionDeduction,omitempty" xml:"AmountAfterSubscriptionDeduction,omitempty"`
	// The billing date. The date when the customer incurred consumption by using cloud products. For daily summaries, this value is returned in the yyyy-MM-dd format. For example, August 6, 2025 is returned as 2025-08-06.
	//
	// example:
	//
	// 2025-08-06
	BillingDate *string `json:"BillingDate,omitempty" xml:"BillingDate,omitempty"`
	// The billing item code. Identifies the specific item within a commodity that incurred the cost. In the new version of bills, the billing item code for the instance type of the ecs commodity is instance_type.
	//
	// example:
	//
	// instance_type
	BillingItemCode *string `json:"BillingItemCode,omitempty" xml:"BillingItemCode,omitempty"`
	// The billing item name. Indicates the specific charge item to which this cloud resource cost belongs, such as the instance type of ECS.
	//
	// example:
	//
	// Instance type
	BillingItemName *string `json:"BillingItemName,omitempty" xml:"BillingItemName,omitempty"`
	// The billing month. The month to which the bill belongs as listed in the contract. The API returns this value in the yyyy-MM format. For example, August 2025 is returned as 2025-08.
	//
	// example:
	//
	// 2025-08
	BillingMonth *string `json:"BillingMonth,omitempty" xml:"BillingMonth,omitempty"`
	// The charge duration. The duration used for billing when purchasing or using a cloud product. If benefits such as reserved instances are used to offset the duration, the billed duration is equal to the original duration minus the offset duration.
	//
	// example:
	//
	// 1
	ChargeDuration *string `json:"ChargeDuration,omitempty" xml:"ChargeDuration,omitempty"`
	// The charge duration unit. Used to interpret the value of ChargeDuration. For example, 1 hour corresponds to the value 1 and the unit Hour.
	//
	// example:
	//
	// Hour
	ChargeDurationUnit *string `json:"ChargeDurationUnit,omitempty" xml:"ChargeDurationUnit,omitempty"`
	// The commodity code. Identifies a specific commodity sold under a cloud product. For example, the Elastic Compute Service product also includes the snapshot commodity with the code snapshot.
	//
	// example:
	//
	// ecs
	CommodityCode *string `json:"CommodityCode,omitempty" xml:"CommodityCode,omitempty"`
	// The commodity name. The name of the commodity sold, corresponding to CommodityCode. For example, when the commodity code is snapshot, the commodity name is snapshot.
	//
	// example:
	//
	// Elastic Computing Service server - Pay-as-you-go
	CommodityName *string `json:"CommodityName,omitempty" xml:"CommodityName,omitempty"`
	// The transaction type. Subscription orders can correspond to new purchases, renewals, downgrades, upgrades, unsubscriptions, or exchanges. Pay-as-you-go corresponds to postpayment. Increases or decreases to historical bills correspond to adjustments. Installment services can correspond to fixed-fee installments.
	//
	// example:
	//
	// Postpayment
	ConsumeType *string `json:"ConsumeType,omitempty" xml:"ConsumeType,omitempty"`
	// The cost category. Records the name and value of the cost category that this cost hits, returned as a string. The example indicates that this cost is classified under the "Business line" category as "Retail".
	//
	// example:
	//
	// {"Business line":"Retail"}
	CostCategories *string `json:"CostCategories,omitempty" xml:"CostCategories,omitempty"`
	// The financial unit. A cost classification unit maintained by the customer that can be used to aggregate split bill costs by department or project.
	//
	// example:
	//
	// R&D Department
	CostCenter *string `json:"CostCenter,omitempty" xml:"CostCenter,omitempty"`
	// The coupon deduction amount. The amount offset by coupons for this bill. This amount cannot be used for invoicing.
	//
	// example:
	//
	// 0
	CouponDeductionAmount *string `json:"CouponDeductionAmount,omitempty" xml:"CouponDeductionAmount,omitempty"`
	// The currency. The currency used for the list price. CNY indicates Chinese Yuan.
	//
	// example:
	//
	// CNY
	Currency *string `json:"Currency,omitempty" xml:"Currency,omitempty"`
	// The discount amount. The total amount of discounts enjoyed by this bill, including website discounts and contract discounts. The coupon deduction amount is separately listed in CouponDeductionAmount.
	//
	// example:
	//
	// 0
	DiscountAmount *string `json:"DiscountAmount,omitempty" xml:"DiscountAmount,omitempty"`
	// The gross amount. The total cost calculated based on the list price of the resource configuration selected by the customer. In the savings plan example in the documentation, 5 instances run for 1 hour each, and the list price is 1 CNY per instance per hour, resulting in a total gross amount of 5 CNY.
	//
	// example:
	//
	// 5
	GrossAmount *string `json:"GrossAmount,omitempty" xml:"GrossAmount,omitempty"`
	// The instance ID (billing granularity). The cloud product aggregates costs based on this object. The billing granularity varies across products. If the billing object is inconsistent with the resource granularity managed by the enterprise, costs can be further aggregated by attached resource.
	//
	// example:
	//
	// i-example001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The instance specification. Indicates the cloud resource specification corresponding to this billing item. For example, ecs.g6.xlarge is an instance type of ECS.
	//
	// example:
	//
	// ecs.g6.xlarge
	InstanceSpec *string `json:"InstanceSpec,omitempty" xml:"InstanceSpec,omitempty"`
	// The public IP address. The public IP address of the cloud resource corresponding to the bill.
	//
	// example:
	//
	// 203.0.113.10
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The private IP address. The private IP address of the cloud resource corresponding to the bill.
	//
	// example:
	//
	// 10.0.0.10
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The split bill summary record ID. Used to identify a record in the current daily or monthly summary results.
	//
	// example:
	//
	// example-line-001
	LineItemId *string `json:"LineItemId,omitempty" xml:"LineItemId,omitempty"`
	// The line item type. Indicates the cause of the cost. Subscription prepaid costs are incurred when paying for subscription, resource plan, or savings plan orders. Subscription postpaid costs correspond to the postpaid portion of a subscription. Subscription unsubscription costs correspond to refunds for unsubscriptions. Pay-as-you-go costs for cloud resources are incurred based on the actual usage within a billing cycle. Other types include adjustment costs, rounding costs, guaranteed minimum and capped maximum costs, and commission costs.
	//
	// example:
	//
	// Pay-as-you-go costs for cloud resources
	LineItemType *string `json:"LineItemType,omitempty" xml:"LineItemType,omitempty"`
	// The list price. The list unit price applicable to the commodity billing item. For example, when ECS is priced by instance and by hour, this field indicates the list unit price per instance per hour.
	//
	// example:
	//
	// 1
	ListPrice *string `json:"ListPrice,omitempty" xml:"ListPrice,omitempty"`
	// The price unit. The pricing unit of the list price, corresponding to the usage and duration units of the billing item.
	//
	// example:
	//
	// CNY/Instance/Hour
	ListPriceUnit *string `json:"ListPriceUnit,omitempty" xml:"ListPriceUnit,omitempty"`
	// <props="china">The payable amount (tax-inclusive): The actual amount payable by the user after enjoying subscription deductions, discounts, and coupon deductions.
	//
	// Payable amount = Gross amount (GrossAmount) - Subscription deducted gross amount (SubscriptionDeductGrossAmount) - Discount amount (DiscountAmount) - Coupon deduction amount (CouponDeductionAmount).
	//
	// <props="intl">The payable amount: The actual amount payable by the user after enjoying subscription deductions, discounts, and coupon deductions. Taxes are listed separately as an independent line item type, so the payable amount in a single bill line is tax-exclusive.
	//
	// Payable amount = Gross amount (GrossAmount) - Subscription deducted gross amount (SubscriptionDeductGrossAmount) - Discount amount (DiscountAmount) - Coupon deduction amount (CouponDeductionAmount).
	//
	// example:
	//
	// 0
	PayableAmount *string `json:"PayableAmount,omitempty" xml:"PayableAmount,omitempty"`
	// The product code. Identifies the Alibaba Cloud product that incurred the cost. Under a product, costs can also be verified by specific commodity and billing item.
	//
	// example:
	//
	// ecs
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The product name. The name of the cloud product corresponding to ProductCode.
	//
	// example:
	//
	// Elastic Compute Service
	ProductName *string `json:"ProductName,omitempty" xml:"ProductName,omitempty"`
	// The purchase configuration. Describes the configuration adopted for the current billing item, such as the vCPU and memory combination corresponding to the instance type.
	//
	// example:
	//
	// 4 vCPU 16 GiB
	PurchaseConfiguration *string `json:"PurchaseConfiguration,omitempty" xml:"PurchaseConfiguration,omitempty"`
	// The region. The region selected when placing an order for a product deployed across regions, corresponding to RegionCode.
	//
	// example:
	//
	// China (Shanghai)
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The region code. The standard code of the logical region to which the cloud resource belongs. For example, cn-beijing indicates China (Beijing), and cn-shanghai indicates China (Shanghai).
	//
	// example:
	//
	// cn-shanghai
	RegionCode *string `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	// The resource group. The group specified by the customer for the cloud resource in the Resource Management console.
	//
	// example:
	//
	// Production environment
	ResourceGroup *string `json:"ResourceGroup,omitempty" xml:"ResourceGroup,omitempty"`
	// The resource ID. The identifier used to uniquely identify the resource in the cloud product, allowing customers to verify costs by actual cloud resource.
	//
	// example:
	//
	// i-example001
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource name. The name set by the customer for the cloud resource, which can be used to identify the resource in the bill.
	//
	// example:
	//
	// web-prod-01
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
	// The resource ownership account. The name of the account that actually uses the cloud resource instance, corresponding to ResourceOwnerAccountId.
	//
	// example:
	//
	// owner@example.com
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The ID of the resource ownership account. The identity of the account that actually uses the cloud resource instance, which can be different from the ID of the account that purchased the instance.
	//
	// example:
	//
	// 1000000000000002
	ResourceOwnerAccountId *string `json:"ResourceOwnerAccountId,omitempty" xml:"ResourceOwnerAccountId,omitempty"`
	// The account that purchased the resource. The name of the Alibaba Cloud account that purchased the cloud resource instance, corresponding to ResourcePurchaseAccountId.
	//
	// example:
	//
	// purchase@example.com
	ResourcePurchaseAccount *string `json:"ResourcePurchaseAccount,omitempty" xml:"ResourcePurchaseAccount,omitempty"`
	// The ID of the account that purchased the resource. Identifies the Alibaba Cloud account that purchased the cloud resource instance.
	//
	// example:
	//
	// 1000000000000001
	ResourcePurchaseAccountId *string `json:"ResourcePurchaseAccountId,omitempty" xml:"ResourcePurchaseAccountId,omitempty"`
	// The resource tag. The key-value pair added by the customer to the cloud resource. In the example, the tag key is department and the tag value is R&D.
	//
	// example:
	//
	// {"department":"R&D"}
	ResourceTag *string `json:"ResourceTag,omitempty" xml:"ResourceTag,omitempty"`
	// The service entity. The company that provides the product or service listed in the bill. The service entity may vary for different products.
	//
	// example:
	//
	// Alibaba Cloud Computing Ltd
	ServiceEntity *string `json:"ServiceEntity,omitempty" xml:"ServiceEntity,omitempty"`
	// The ID of the attached resource. The identity of the specific object to which the cost is split. When bills are split by OSS bucket, this field returns the identity of the corresponding bucket. When bills are split by elastic IP address (EIP) under an Internet Shared Bandwidth, this field returns the identity of the corresponding EIP.
	//
	// example:
	//
	// example-bucket
	SplitItemId *string `json:"SplitItemId,omitempty" xml:"SplitItemId,omitempty"`
	// The name of the attached resource. The name of the specific object to which this cost is split. For example, when Object Storage Service (OSS) splits bills by bucket, this field returns the name of the corresponding bucket.
	//
	// example:
	//
	// example-bucket
	SplitItemName *string `json:"SplitItemName,omitempty" xml:"SplitItemName,omitempty"`
	// The subscription deducted amount. The committed spend actually consumed by the savings plan to cover pay-as-you-go costs. In the example, the 5 CNY list price is offset at a 40% rate, consuming 2 CNY of the committed spend.
	//
	// example:
	//
	// 2
	SubscriptionDeductAmount *string `json:"SubscriptionDeductAmount,omitempty" xml:"SubscriptionDeductAmount,omitempty"`
	// The subscription deducted gross amount. The pay-as-you-go resource costs covered by the savings plan are valued at the list price. In the documentation example, 5 instances run for 1 hour each, and the list price is 1 CNY per instance per hour, resulting in a total deducted gross amount of 5 CNY.
	//
	// example:
	//
	// 5
	SubscriptionDeductGrossAmount *string `json:"SubscriptionDeductGrossAmount,omitempty" xml:"SubscriptionDeductGrossAmount,omitempty"`
	// The usage. The actual quantity entered into the billing formula after purchasing or using a cloud product. When resource plans or free quotas are used to offset the usage, the billed usage is equal to the original usage minus the offset usage.
	//
	// example:
	//
	// 5
	Usage *string `json:"Usage,omitempty" xml:"Usage,omitempty"`
	// The usage unit. Used to interpret the value of Usage. The specific unit varies depending on the billing item.
	//
	// example:
	//
	// Instance
	UsageUnit *string `json:"UsageUnit,omitempty" xml:"UsageUnit,omitempty"`
	// The zone. The specific zone within the region where the cloud resource is deployed.
	//
	// example:
	//
	// Shanghai Zone B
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
