// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstanceInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceInfo(v *DescribeInstanceInfoResponseBodyInstanceInfo) *DescribeInstanceInfoResponseBody
	GetInstanceInfo() *DescribeInstanceInfoResponseBodyInstanceInfo
	SetRequestId(v string) *DescribeInstanceInfoResponseBody
	GetRequestId() *string
}

type DescribeInstanceInfoResponseBody struct {
	// The details of the WAF instance.
	InstanceInfo *DescribeInstanceInfoResponseBodyInstanceInfo `json:"InstanceInfo,omitempty" xml:"InstanceInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeInstanceInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceInfoResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeInstanceInfoResponseBody) GetInstanceInfo() *DescribeInstanceInfoResponseBodyInstanceInfo {
	return s.InstanceInfo
}

func (s *DescribeInstanceInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeInstanceInfoResponseBody) SetInstanceInfo(v *DescribeInstanceInfoResponseBodyInstanceInfo) *DescribeInstanceInfoResponseBody {
	s.InstanceInfo = v
	return s
}

func (s *DescribeInstanceInfoResponseBody) SetRequestId(v string) *DescribeInstanceInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeInstanceInfoResponseBody) Validate() error {
	if s.InstanceInfo != nil {
		if err := s.InstanceInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeInstanceInfoResponseBodyInstanceInfo struct {
	// The expiration time of the WAF instance. The value is a UNIX timestamp. Unit: seconds.
	//
	// > This parameter is not returned when **PayType*	- is set to **0**, which indicates that no WAF instance is activated.
	//
	// example:
	//
	// 1512921600
	EndDate *int64 `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// Indicates whether the WAF instance has an overdue payment. Valid values:
	//
	// - **0**: The instance has an overdue payment.
	//
	// - **1**: The instance does not have an overdue payment.
	//
	// > This parameter is not returned when **PayType*	- is set to **0**, which indicates that no WAF instance is activated.
	//
	// example:
	//
	// 1
	InDebt *int32 `json:"InDebt,omitempty" xml:"InDebt,omitempty"`
	// The ID of the WAF instance.
	//
	// > This parameter is not returned when **PayType*	- is set to **0**, which indicates that no WAF instance is activated.
	//
	// example:
	//
	// waf-cn-tl32ast****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The activation status of the WAF instance. Valid values:
	//
	// - **0**: No WAF instance is activated within the current Alibaba Cloud account.
	//
	// - **1**: A WAF subscription instance is active within the current Alibaba Cloud account.
	//
	// <props="china">- **2**: A WAF instance that uses the pay-as-you-go billing method is active within the current Alibaba Cloud account.
	//
	// example:
	//
	// 1
	PayType *int32 `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The region of the WAF instance. Valid values:
	//
	// - **cn**: the Chinese mainland.
	//
	// - **cn-hongkong**: outside the Chinese mainland.
	//
	// > This parameter is not returned when **PayType*	- is set to **0**, which indicates that no WAF instance is activated.
	//
	// example:
	//
	// cn
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The available days of the trial WAF instance.
	//
	// > This parameter is returned only when **Trial*	- is set to **1**, which indicates that a trial WAF instance is active.
	//
	// example:
	//
	// 1
	RemainDay *int32 `json:"RemainDay,omitempty" xml:"RemainDay,omitempty"`
	// Indicates whether the WAF instance has expired. Valid values:
	//
	// - **0**: The instance has expired.
	//
	// - **1**: The instance has not expired.
	//
	// > This parameter is not returned when **PayType*	- is set to **0**, which indicates that no WAF instance is activated.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// <props="china">The billing method of the WAF instance. Valid values:
	//
	// <props="china">- **Subscription**: subscription.
	//
	// <props="china">- **PayAsYouGo**: pay-as-you-go billing method.
	//
	// <props="intl">The billing method of the WAF instance. The value is fixed to **Subscription**, which indicates the subscription billing method.
	//
	// > This parameter is not returned when **PayType*	- is set to **0**, which indicates that no WAF instance is activated.
	//
	// example:
	//
	// Subscription
	SubscriptionType *string `json:"SubscriptionType,omitempty" xml:"SubscriptionType,omitempty"`
	// Indicates whether a trial WAF instance is activated within the current Alibaba Cloud account. Valid values:
	//
	// - **0**: No.
	//
	// - **1**: Yes.
	//
	// > This parameter is returned only when a trial WAF instance is activated within the current Alibaba Cloud account.
	//
	// example:
	//
	// 1
	Trial *int32 `json:"Trial,omitempty" xml:"Trial,omitempty"`
	// The edition of the WAF instance. Valid values:
	//
	// <props="china">- **version_3**: Premium Edition in the Chinese mainland.
	//
	// <props="china">- **version_4**: Business Edition in the Chinese mainland.
	//
	// <props="china">- **version_5**: Ultimate Edition in the Chinese mainland.
	//
	// <props="china">- **version_exclusive_cluster**: Virtual Exclusive Cluster Edition in the Chinese mainland.
	//
	// <props="china">- **version_hybrid_cloud_standard**: Hybrid Cloud WAF in the Chinese mainland.
	//
	// <props="china">- **version_pro_asia**: Premium Edition outside the Chinese mainland.
	//
	// <props="china">- **version_business_asia**: Business Edition outside the Chinese mainland.
	//
	// <props="china">- **version_enterprise_asia**: Ultimate Edition outside the Chinese mainland.
	//
	// <props="china">- **version_exclusive_cluster_asia**: Virtual Exclusive Cluster Edition outside the Chinese mainland.
	//
	// <props="china">- **version_hybrid_cloud_standard_asia**: Hybrid Cloud WAF outside the Chinese mainland.
	//
	// <props="china">- **version_elastic_bill**: pay-as-you-go billing method edition.
	//
	// <props="china">- **version_elastic_bill_new**: pay-as-you-go billing method 2.0 edition.
	//
	// <props="china">If the returned value of the version parameter is not in the preceding list, confirm that you are using an Alibaba Cloud account on the Alibaba Cloud China site.
	//
	// <props="intl">- **version_pro_china**: Premium Edition in the Chinese mainland.
	//
	// <props="intl">- **version_business_china**: Business Edition in the Chinese mainland.
	//
	// <props="intl">- **version_enterprise_china**: Ultimate Edition in the Chinese mainland.
	//
	// <props="intl">- **version_exclusive_china**: Virtual Exclusive Cluster Edition in the Chinese mainland.
	//
	// <props="intl">- **version_hybrid_cloud_standard_china**: Hybrid Cloud WAF in the Chinese mainland.
	//
	// <props="intl">- **version_pro**: Premium Edition outside the Chinese mainland.
	//
	// <props="intl">- **version_business**: Business Edition outside the Chinese mainland.
	//
	// <props="intl">- **version_enterprise**: Ultimate Edition outside the Chinese mainland.
	//
	// <props="intl">- **version_exclusive**: Virtual Exclusive Cluster Edition outside the Chinese mainland.
	//
	// <props="intl">- **version_hybrid_cloud_standard**: Hybrid Cloud WAF outside the Chinese mainland.
	//
	// <props="intl">If the returned value of the version parameter is not in the preceding list, confirm that you are using an Alibaba Cloud account on the Alibaba Cloud International site.
	//
	// > This parameter is not returned when **PayType*	- is set to **0**, which indicates that no WAF instance is activated.
	//
	// example:
	//
	// version_3
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeInstanceInfoResponseBodyInstanceInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceInfoResponseBodyInstanceInfo) GoString() string {
	return s.String()
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetEndDate() *int64 {
	return s.EndDate
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetInDebt() *int32 {
	return s.InDebt
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetPayType() *int32 {
	return s.PayType
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetRegion() *string {
	return s.Region
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetRemainDay() *int32 {
	return s.RemainDay
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetSubscriptionType() *string {
	return s.SubscriptionType
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetTrial() *int32 {
	return s.Trial
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) GetVersion() *string {
	return s.Version
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetEndDate(v int64) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.EndDate = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetInDebt(v int32) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.InDebt = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetInstanceId(v string) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.InstanceId = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetPayType(v int32) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.PayType = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetRegion(v string) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.Region = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetRemainDay(v int32) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.RemainDay = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetStatus(v int32) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.Status = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetSubscriptionType(v string) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.SubscriptionType = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetTrial(v int32) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.Trial = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) SetVersion(v string) *DescribeInstanceInfoResponseBodyInstanceInfo {
	s.Version = &v
	return s
}

func (s *DescribeInstanceInfoResponseBodyInstanceInfo) Validate() error {
	return dara.Validate(s)
}
