// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMobileAgentPackageShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAmount(v string) *CreateMobileAgentPackageShrinkRequest
	GetAmount() *string
	SetAutoPay(v bool) *CreateMobileAgentPackageShrinkRequest
	GetAutoPay() *bool
	SetAutoRenew(v bool) *CreateMobileAgentPackageShrinkRequest
	GetAutoRenew() *bool
	SetBandwidthPackageId(v string) *CreateMobileAgentPackageShrinkRequest
	GetBandwidthPackageId() *string
	SetBizRegionId(v string) *CreateMobileAgentPackageShrinkRequest
	GetBizRegionId() *string
	SetChannelCookie(v string) *CreateMobileAgentPackageShrinkRequest
	GetChannelCookie() *string
	SetCloudPhoneType(v string) *CreateMobileAgentPackageShrinkRequest
	GetCloudPhoneType() *string
	SetCreditAmount(v string) *CreateMobileAgentPackageShrinkRequest
	GetCreditAmount() *string
	SetCreditConfig(v string) *CreateMobileAgentPackageShrinkRequest
	GetCreditConfig() *string
	SetDisplayConfigShrink(v string) *CreateMobileAgentPackageShrinkRequest
	GetDisplayConfigShrink() *string
	SetImageId(v string) *CreateMobileAgentPackageShrinkRequest
	GetImageId() *string
	SetInstanceName(v string) *CreateMobileAgentPackageShrinkRequest
	GetInstanceName() *string
	SetMobileAgentPackageSpec(v string) *CreateMobileAgentPackageShrinkRequest
	GetMobileAgentPackageSpec() *string
	SetPackageSpecId(v int64) *CreateMobileAgentPackageShrinkRequest
	GetPackageSpecId() *int64
	SetPaidCallbackUrl(v string) *CreateMobileAgentPackageShrinkRequest
	GetPaidCallbackUrl() *string
	SetPeriod(v int32) *CreateMobileAgentPackageShrinkRequest
	GetPeriod() *int32
	SetPeriodUnit(v string) *CreateMobileAgentPackageShrinkRequest
	GetPeriodUnit() *string
	SetPromotionId(v string) *CreateMobileAgentPackageShrinkRequest
	GetPromotionId() *string
	SetTag(v []*CreateMobileAgentPackageShrinkRequestTag) *CreateMobileAgentPackageShrinkRequest
	GetTag() []*CreateMobileAgentPackageShrinkRequestTag
	SetZoneId(v string) *CreateMobileAgentPackageShrinkRequest
	GetZoneId() *string
}

type CreateMobileAgentPackageShrinkRequest struct {
	// The number of packages.
	//
	// example:
	//
	// 1
	Amount *string `json:"Amount,omitempty" xml:"Amount,omitempty"`
	// Specifies whether to enable automatic payment. Valid values:
	//
	// - **true**: enables automatic payment. Make sure that your account balance is sufficient.
	//
	// - **false*	- (default): generates an order without deducting the fee.
	//
	// > If your payment method has an insufficient balance, you can set this parameter to false. An unpaid order is generated, and you can log on to the WUYING Cloud Phone console to complete the payment.
	//
	// >
	//
	// example:
	//
	// false
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// Specifies whether to enable auto-renewal for the instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false*	- (default): no.
	//
	// example:
	//
	// false
	AutoRenew *bool `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The bandwidth plan ID.
	//
	// example:
	//
	// np-791ncq8qcuoop9hta
	BandwidthPackageId *string `json:"BandwidthPackageId,omitempty" xml:"BandwidthPackageId,omitempty"`
	// The region where the instance is deployed. Only cn-hangzhou is supported.
	//
	// example:
	//
	// cn-hangzhou
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// example:
	//
	// JYL02g1WNiOzMFtNd0wapOUP6zbrMSJxjY1qmGvwNI4Z****5M6ApO6PeZBRMsj1JY1QMgv4ni4zmFTndmW6pO%3E%3R
	ChannelCookie *string `json:"ChannelCookie,omitempty" xml:"ChannelCookie,omitempty"`
	// The order channel type, which is used to identify the actual product purchased in this package. The value is case-sensitive. Valid values: MobileAgent (default, uses the original order pipeline for MobileAgent packages) and CloudPhone (uses the traditional cloud phone instance group order pipeline, where aic-manager completes the order and provisioning). If an empty string or any other value is passed, a parameter error is returned instead of silently falling back to the default value.
	//
	// example:
	//
	// CloudPhone
	CloudPhoneType *string `json:"CloudPhoneType,omitempty" xml:"CloudPhoneType,omitempty"`
	// The credit amount.
	//
	// example:
	//
	// 10000.0
	CreditAmount *string `json:"CreditAmount,omitempty" xml:"CreditAmount,omitempty"`
	// The credit limit configuration.
	//
	// example:
	//
	// 1
	CreditConfig *string `json:"CreditConfig,omitempty" xml:"CreditConfig,omitempty"`
	// The custom display configuration. This parameter is optional. If this parameter is not specified, the existing default display configuration is used. ResolutionWidth and ResolutionHeight must be specified in pairs. If only one of them is specified, InvalidDisplayConfig is returned. Dpi is supported only for the matrix (CPS) form. The instance group (VM) form does not support display density. If Dpi is specified for the VM form, InvalidDpi is returned, and the display density for this form is derived from the resolution.
	DisplayConfigShrink *string `json:"DisplayConfig,omitempty" xml:"DisplayConfig,omitempty"`
	// The image ID.
	//
	// example:
	//
	// imgc-075cllfeuazh0****
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The name of the node instance.
	//
	// example:
	//
	// CloudPhone
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The specification of the package.
	//
	// example:
	//
	// advanced
	MobileAgentPackageSpec *string `json:"MobileAgentPackageSpec,omitempty" xml:"MobileAgentPackageSpec,omitempty"`
	PackageSpecId          *int64  `json:"PackageSpecId,omitempty" xml:"PackageSpecId,omitempty"`
	// The redirect URL for the payment success page.
	//
	// example:
	//
	// https://aim.wuying.aliyun.com/nodes
	PaidCallbackUrl *string `json:"PaidCallbackUrl,omitempty" xml:"PaidCallbackUrl,omitempty"`
	// The subscription duration of the resource. The unit is specified by PeriodUnit.
	//
	// example:
	//
	// 1
	Period *int32 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The unit of the subscription duration. Valid values:
	//
	// - **Month**: month.
	//
	// - **Year**: year.
	//
	// example:
	//
	// Month
	PeriodUnit *string `json:"PeriodUnit,omitempty" xml:"PeriodUnit,omitempty"`
	// The ID of the promotion.
	//
	// example:
	//
	// 50003308011****
	PromotionId *string `json:"PromotionId,omitempty" xml:"PromotionId,omitempty"`
	// The tag.
	Tag []*CreateMobileAgentPackageShrinkRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-b
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateMobileAgentPackageShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMobileAgentPackageShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateMobileAgentPackageShrinkRequest) GetAmount() *string {
	return s.Amount
}

func (s *CreateMobileAgentPackageShrinkRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *CreateMobileAgentPackageShrinkRequest) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *CreateMobileAgentPackageShrinkRequest) GetBandwidthPackageId() *string {
	return s.BandwidthPackageId
}

func (s *CreateMobileAgentPackageShrinkRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *CreateMobileAgentPackageShrinkRequest) GetChannelCookie() *string {
	return s.ChannelCookie
}

func (s *CreateMobileAgentPackageShrinkRequest) GetCloudPhoneType() *string {
	return s.CloudPhoneType
}

func (s *CreateMobileAgentPackageShrinkRequest) GetCreditAmount() *string {
	return s.CreditAmount
}

func (s *CreateMobileAgentPackageShrinkRequest) GetCreditConfig() *string {
	return s.CreditConfig
}

func (s *CreateMobileAgentPackageShrinkRequest) GetDisplayConfigShrink() *string {
	return s.DisplayConfigShrink
}

func (s *CreateMobileAgentPackageShrinkRequest) GetImageId() *string {
	return s.ImageId
}

func (s *CreateMobileAgentPackageShrinkRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *CreateMobileAgentPackageShrinkRequest) GetMobileAgentPackageSpec() *string {
	return s.MobileAgentPackageSpec
}

func (s *CreateMobileAgentPackageShrinkRequest) GetPackageSpecId() *int64 {
	return s.PackageSpecId
}

func (s *CreateMobileAgentPackageShrinkRequest) GetPaidCallbackUrl() *string {
	return s.PaidCallbackUrl
}

func (s *CreateMobileAgentPackageShrinkRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *CreateMobileAgentPackageShrinkRequest) GetPeriodUnit() *string {
	return s.PeriodUnit
}

func (s *CreateMobileAgentPackageShrinkRequest) GetPromotionId() *string {
	return s.PromotionId
}

func (s *CreateMobileAgentPackageShrinkRequest) GetTag() []*CreateMobileAgentPackageShrinkRequestTag {
	return s.Tag
}

func (s *CreateMobileAgentPackageShrinkRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateMobileAgentPackageShrinkRequest) SetAmount(v string) *CreateMobileAgentPackageShrinkRequest {
	s.Amount = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetAutoPay(v bool) *CreateMobileAgentPackageShrinkRequest {
	s.AutoPay = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetAutoRenew(v bool) *CreateMobileAgentPackageShrinkRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetBandwidthPackageId(v string) *CreateMobileAgentPackageShrinkRequest {
	s.BandwidthPackageId = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetBizRegionId(v string) *CreateMobileAgentPackageShrinkRequest {
	s.BizRegionId = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetChannelCookie(v string) *CreateMobileAgentPackageShrinkRequest {
	s.ChannelCookie = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetCloudPhoneType(v string) *CreateMobileAgentPackageShrinkRequest {
	s.CloudPhoneType = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetCreditAmount(v string) *CreateMobileAgentPackageShrinkRequest {
	s.CreditAmount = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetCreditConfig(v string) *CreateMobileAgentPackageShrinkRequest {
	s.CreditConfig = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetDisplayConfigShrink(v string) *CreateMobileAgentPackageShrinkRequest {
	s.DisplayConfigShrink = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetImageId(v string) *CreateMobileAgentPackageShrinkRequest {
	s.ImageId = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetInstanceName(v string) *CreateMobileAgentPackageShrinkRequest {
	s.InstanceName = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetMobileAgentPackageSpec(v string) *CreateMobileAgentPackageShrinkRequest {
	s.MobileAgentPackageSpec = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetPackageSpecId(v int64) *CreateMobileAgentPackageShrinkRequest {
	s.PackageSpecId = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetPaidCallbackUrl(v string) *CreateMobileAgentPackageShrinkRequest {
	s.PaidCallbackUrl = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetPeriod(v int32) *CreateMobileAgentPackageShrinkRequest {
	s.Period = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetPeriodUnit(v string) *CreateMobileAgentPackageShrinkRequest {
	s.PeriodUnit = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetPromotionId(v string) *CreateMobileAgentPackageShrinkRequest {
	s.PromotionId = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetTag(v []*CreateMobileAgentPackageShrinkRequestTag) *CreateMobileAgentPackageShrinkRequest {
	s.Tag = v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) SetZoneId(v string) *CreateMobileAgentPackageShrinkRequest {
	s.ZoneId = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateMobileAgentPackageShrinkRequestTag struct {
	// The tag key. This parameter cannot be empty.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateMobileAgentPackageShrinkRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateMobileAgentPackageShrinkRequestTag) GoString() string {
	return s.String()
}

func (s *CreateMobileAgentPackageShrinkRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateMobileAgentPackageShrinkRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateMobileAgentPackageShrinkRequestTag) SetKey(v string) *CreateMobileAgentPackageShrinkRequestTag {
	s.Key = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequestTag) SetValue(v string) *CreateMobileAgentPackageShrinkRequestTag {
	s.Value = &v
	return s
}

func (s *CreateMobileAgentPackageShrinkRequestTag) Validate() error {
	return dara.Validate(s)
}
