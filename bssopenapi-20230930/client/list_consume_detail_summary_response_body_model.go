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
	// The list of consumption bill summary records on the current page. An empty list is returned if no matching records are found within the query scope.
	Data []*ListConsumeDetailSummaryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The maximum number of records per page for this query. The actual number of returned records is determined by the number of elements in Data.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The starting token for the next page. If a non-empty value is returned, pass it to the next request. An empty value indicates that the last page has been reached.
	//
	// example:
	//
	// eyJwYWdlIjoyfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID for this API call. You can provide this ID when troubleshooting issues.
	//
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
	// The amount after discount. The amount after deducting the portion covered by the savings plan and the bill discounts. This amount still includes the portion that can be deducted by coupons.
	//
	// Amount after discount (AmountAfterDiscount) = Gross amount (GrossAmount) - Gross amount deducted by the savings plan (SubscriptionDeductGrossAmount) - Discount amount (DiscountAmount).
	//
	// example:
	//
	// 0
	AmountAfterDiscount *string `json:"AmountAfterDiscount,omitempty" xml:"AmountAfterDiscount,omitempty"`
	// The amount after savings plan deduction. The remaining pay-as-you-go fees after deducting the list price of the portion covered by the savings plan from the gross amount.
	//
	// Amount after savings plan deduction (AmountAfterSubscriptionDeduction) = Gross amount (GrossAmount) - Gross amount deducted by the savings plan (SubscriptionDeductGrossAmount).
	//
	// example:
	//
	// 0
	AmountAfterSubscriptionDeduction *string `json:"AmountAfterSubscriptionDeduction,omitempty" xml:"AmountAfterSubscriptionDeduction,omitempty"`
	// The billing date. The date when the user incurred consumption by using the cloud product. The API uses the YYYY-MM-DD format. This field may be empty when summarized by month.
	//
	// example:
	//
	// 2025-08-06
	BillingDate *string `json:"BillingDate,omitempty" xml:"BillingDate,omitempty"`
	// The billing formula. Describes how the list price of this record is calculated. The specific formula depends on the billing item.
	//
	// example:
	//
	// List price × Usage × Duration
	BillingFormula *string `json:"BillingFormula,omitempty" xml:"BillingFormula,omitempty"`
	// The billing item code, which identifies the billing item to which this cloud resource fee belongs. An example is the billing item code for the ECS instance type in the new bill.
	//
	// example:
	//
	// instance_type
	BillingItemCode *string `json:"BillingItemCode,omitempty" xml:"BillingItemCode,omitempty"`
	// The billing item name, which is the name of the billing item to which this cloud resource fee belongs in the bill.
	//
	// example:
	//
	// Instance type
	BillingItemName *string `json:"BillingItemName,omitempty" xml:"BillingItemName,omitempty"`
	// The billing month. Corresponds to the billing month listed in the contract. The API uses the YYYY-MM format.
	//
	// example:
	//
	// 2025-08
	BillingMonth *string `json:"BillingMonth,omitempty" xml:"BillingMonth,omitempty"`
	// The duration. The duration involved in billing when purchasing or using the cloud product. If duration deduction occurs, the value is the duration before deduction minus the deducted duration. This field has a value only when the billing formula includes duration.
	//
	// example:
	//
	// 1
	ChargeDuration *string `json:"ChargeDuration,omitempty" xml:"ChargeDuration,omitempty"`
	// The duration unit, which indicates the time unit used to measure ChargeDuration, such as hours or days.
	//
	// example:
	//
	// Hour
	ChargeDurationUnit *string `json:"ChargeDurationUnit,omitempty" xml:"ChargeDurationUnit,omitempty"`
	// The commodity code, used to uniquely identify the specific commodity sold under the cloud product.
	//
	// example:
	//
	// ecs
	CommodityCode *string `json:"CommodityCode,omitempty" xml:"CommodityCode,omitempty"`
	// The commodity name, which is the specific commodity name corresponding to CommodityCode under the cloud product.
	//
	// example:
	//
	// Elastic Compute Service (Pay-as-you-go)
	CommodityName *string `json:"CommodityName,omitempty" xml:"CommodityName,omitempty"`
	// The transaction type. Indicates the transaction that generated the bill, including new purchase, renewal, downgrade, upgrade, unsubscription, exchange, fixed-fee installment, pay-as-you-go, and adjustment. For example, the transaction type for pay-as-you-go products is pay-as-you-go, and a subscription order that is refunded after payment corresponds to unsubscription.
	//
	// example:
	//
	// Pay-as-you-go
	ConsumeType *string `json:"ConsumeType,omitempty" xml:"ConsumeType,omitempty"`
	// The coupon deduction amount. The amount deducted by using coupons in the bill. This portion of the amount cannot be invoiced.
	//
	// example:
	//
	// 0
	CouponDeductionAmount *string `json:"CouponDeductionAmount,omitempty" xml:"CouponDeductionAmount,omitempty"`
	// The pricing currency. The currency used for the list price. For example, CNY indicates Chinese Yuan.
	//
	// example:
	//
	// CNY
	Currency *string `json:"Currency,omitempty" xml:"Currency,omitempty"`
	// The discount amount. The total amount of discounts enjoyed by this bill, including official website discounts and contract discounts.
	//
	// example:
	//
	// 0
	DiscountAmount *string `json:"DiscountAmount,omitempty" xml:"DiscountAmount,omitempty"`
	// The gross amount. The total amount calculated based on the list price, according to the resource configuration selected by the user and the corresponding billing formula.
	//
	// example:
	//
	// 5
	GrossAmount *string `json:"GrossAmount,omitempty" xml:"GrossAmount,omitempty"`
	// The instance ID (billing granularity). Identifies the instance used by the cloud product to collect and aggregate fees. The billing granularity varies by product. If it is inconsistent with the resource management granularity, fees must be split to reconcile based on actual resources.
	//
	// example:
	//
	// i-example001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The resource name. The custom name set by the user for the cloud resource, which is displayed as Resource Name in the bill details.
	//
	// example:
	//
	// example-resource
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The specification. Describes the specification corresponding to the billing item in the bill, such as the instance type of ECS.
	//
	// example:
	//
	// ecs.g6.xlarge
	InstanceSpec *string `json:"InstanceSpec,omitempty" xml:"InstanceSpec,omitempty"`
	// The bill line item ID, used to identify the record in this summary. For examples, refer to the truncated format of the bill detail ID in the Help Center. The actual value is subject to the API response.
	//
	// example:
	//
	// 202508_0103v1_001_0c89...
	LineItemId *string `json:"LineItemId,omitempty" xml:"LineItemId,omitempty"`
	// The fee type. Indicates the cause of the fee. For example, subscription prepaid fees correspond to the subscription payment made when placing an order, subscription postpaid fees correspond to the postpaid portion of a subscription, and subscription unsubscription fees correspond to refunds. Pay-as-you-go fees for cloud resources are generated based on actual usage within the billing cycle. Adjustment fees, rounding fees, minimum commitment and capping fees, and commission fees correspond to bill adjustments, settlement differences, contract agreements, and platform commissions, respectively.
	//
	// example:
	//
	// Pay-as-you-go fee for cloud resources
	LineItemType *string `json:"LineItemType,omitempty" xml:"LineItemType,omitempty"`
	// The list price. The list unit price of the commodity, priced according to the price unit specified by ListPriceUnit.
	//
	// example:
	//
	// 1
	ListPrice *string `json:"ListPrice,omitempty" xml:"ListPrice,omitempty"`
	// The price unit. Describes the unit used to price the list price. For example, CNY/instance/hour indicates the list price for running one instance for one hour.
	//
	// example:
	//
	// CNY/instance/hour
	ListPriceUnit *string `json:"ListPriceUnit,omitempty" xml:"ListPriceUnit,omitempty"`
	// <props="china">The payable amount (tax-inclusive): the actual amount payable by the user after enjoying savings plan deductions, discounts, and coupon deductions.
	//
	// Payable amount = Gross amount (GrossAmount) - Gross amount deducted by the savings plan (SubscriptionDeductGrossAmount) - Discount amount (DiscountAmount) - Coupon deduction amount (CouponDeductionAmount).
	//
	// <props="intl">The payable amount: the actual amount payable by the user after enjoying savings plan deductions, discounts, and coupon deductions. Taxes are listed separately as an independent fee type, so the payable amount in a single bill line is tax-exclusive.
	//
	// Payable amount = Gross amount (GrossAmount) - Gross amount deducted by the savings plan (SubscriptionDeductGrossAmount) - Discount amount (DiscountAmount) - Coupon deduction amount (CouponDeductionAmount).
	//
	// example:
	//
	// 0
	PayableAmount *string `json:"PayableAmount,omitempty" xml:"PayableAmount,omitempty"`
	// The product code, used to uniquely identify the Alibaba Cloud product to which the fee belongs.
	//
	// example:
	//
	// ecs
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The product name, which is the name of the cloud product corresponding to ProductCode in the bill.
	//
	// example:
	//
	// Elastic Compute Service
	ProductName *string `json:"ProductName,omitempty" xml:"ProductName,omitempty"`
	// The purchase configuration. Describes the configuration adopted when this billing item is billed, such as the selected instance type.
	//
	// example:
	//
	// Instance type: ecs.g6.xlarge
	PurchaseConfiguration *string `json:"PurchaseConfiguration,omitempty" xml:"PurchaseConfiguration,omitempty"`
	// The region. For products deployed by region, this indicates the region selected when placing the order.
	//
	// example:
	//
	// China (Shanghai)
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The region code. The code of the logical region where the cloud resource is located. For example, the code for Beijing is cn-beijing, and the code for Shanghai is cn-shanghai.
	//
	// example:
	//
	// cn-shanghai
	RegionCode *string `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	// The resource ID. The unique identity that the cloud product or service will allocate during resource allocation for a specific resource, used to locate the actually used resource.
	//
	// example:
	//
	// i-example001
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource ownership account. The name of the account that actually uses the resource instance, which may be different from the account that purchased the resource.
	//
	// example:
	//
	// owner@example.com
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The resource ownership account ID. The identity of the account that actually uses the resource instance. The purchaser and the user can be different accounts.
	//
	// example:
	//
	// 1234567890123457
	ResourceOwnerAccountId *string `json:"ResourceOwnerAccountId,omitempty" xml:"ResourceOwnerAccountId,omitempty"`
	// The account that purchased the resource. The name of the Alibaba Cloud account used to purchase the resource instance.
	//
	// example:
	//
	// buyer@example.com
	ResourcePurchaseAccount *string `json:"ResourcePurchaseAccount,omitempty" xml:"ResourcePurchaseAccount,omitempty"`
	// The ID of the account that purchased the resource. Identifies the Alibaba Cloud account that purchased the resource instance.
	//
	// example:
	//
	// 1234567890123456
	ResourcePurchaseAccountId *string `json:"ResourcePurchaseAccountId,omitempty" xml:"ResourcePurchaseAccountId,omitempty"`
	// The service entity. The name of the company that provides the cloud product or service. Different products may be provided by different companies.
	//
	// example:
	//
	// Alibaba Cloud Computing Ltd
	ServiceEntity *string `json:"ServiceEntity,omitempty" xml:"ServiceEntity,omitempty"`
	// The savings plan deduction amount. The committed amount actually consumed by the savings plan to cover this pay-as-you-go fee, calculated based on the savings plan discount.
	//
	// example:
	//
	// 2
	SubscriptionDeductAmount *string `json:"SubscriptionDeductAmount,omitempty" xml:"SubscriptionDeductAmount,omitempty"`
	// The gross amount deducted by the savings plan. The amount of pay-as-you-go resource fees covered by the savings plan, converted based on the original list price of the resources.
	//
	// example:
	//
	// 5
	SubscriptionDeductGrossAmount *string `json:"SubscriptionDeductGrossAmount,omitempty" xml:"SubscriptionDeductGrossAmount,omitempty"`
	// The usage. The actual quantity involved in billing after purchasing or using the cloud product. If usage is deducted by using a resource plan or free quota, the value is the usage before deduction minus the deducted usage.
	//
	// example:
	//
	// 5
	Usage *string `json:"Usage,omitempty" xml:"Usage,omitempty"`
	// The usage unit, which indicates the unit of measurement used for Usage. For example, when measured by the number of instances, the unit is instance.
	//
	// example:
	//
	// Instance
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
