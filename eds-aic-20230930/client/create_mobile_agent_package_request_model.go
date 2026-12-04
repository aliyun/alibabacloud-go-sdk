// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMobileAgentPackageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAmount(v string) *CreateMobileAgentPackageRequest
	GetAmount() *string
	SetAutoPay(v bool) *CreateMobileAgentPackageRequest
	GetAutoPay() *bool
	SetAutoRenew(v bool) *CreateMobileAgentPackageRequest
	GetAutoRenew() *bool
	SetBandwidthPackageId(v string) *CreateMobileAgentPackageRequest
	GetBandwidthPackageId() *string
	SetBizRegionId(v string) *CreateMobileAgentPackageRequest
	GetBizRegionId() *string
	SetChannelCookie(v string) *CreateMobileAgentPackageRequest
	GetChannelCookie() *string
	SetCloudPhoneType(v string) *CreateMobileAgentPackageRequest
	GetCloudPhoneType() *string
	SetCreditAmount(v string) *CreateMobileAgentPackageRequest
	GetCreditAmount() *string
	SetCreditConfig(v string) *CreateMobileAgentPackageRequest
	GetCreditConfig() *string
	SetDisplayConfig(v *CreateMobileAgentPackageRequestDisplayConfig) *CreateMobileAgentPackageRequest
	GetDisplayConfig() *CreateMobileAgentPackageRequestDisplayConfig
	SetImageId(v string) *CreateMobileAgentPackageRequest
	GetImageId() *string
	SetInstanceName(v string) *CreateMobileAgentPackageRequest
	GetInstanceName() *string
	SetMobileAgentPackageSpec(v string) *CreateMobileAgentPackageRequest
	GetMobileAgentPackageSpec() *string
	SetPackageSpecId(v int64) *CreateMobileAgentPackageRequest
	GetPackageSpecId() *int64
	SetPaidCallbackUrl(v string) *CreateMobileAgentPackageRequest
	GetPaidCallbackUrl() *string
	SetPeriod(v int32) *CreateMobileAgentPackageRequest
	GetPeriod() *int32
	SetPeriodUnit(v string) *CreateMobileAgentPackageRequest
	GetPeriodUnit() *string
	SetPromotionId(v string) *CreateMobileAgentPackageRequest
	GetPromotionId() *string
	SetTag(v []*CreateMobileAgentPackageRequestTag) *CreateMobileAgentPackageRequest
	GetTag() []*CreateMobileAgentPackageRequestTag
	SetZoneId(v string) *CreateMobileAgentPackageRequest
	GetZoneId() *string
}

type CreateMobileAgentPackageRequest struct {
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
	DisplayConfig *CreateMobileAgentPackageRequestDisplayConfig `json:"DisplayConfig,omitempty" xml:"DisplayConfig,omitempty" type:"Struct"`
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
	Tag []*CreateMobileAgentPackageRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-b
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateMobileAgentPackageRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMobileAgentPackageRequest) GoString() string {
	return s.String()
}

func (s *CreateMobileAgentPackageRequest) GetAmount() *string {
	return s.Amount
}

func (s *CreateMobileAgentPackageRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *CreateMobileAgentPackageRequest) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *CreateMobileAgentPackageRequest) GetBandwidthPackageId() *string {
	return s.BandwidthPackageId
}

func (s *CreateMobileAgentPackageRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *CreateMobileAgentPackageRequest) GetChannelCookie() *string {
	return s.ChannelCookie
}

func (s *CreateMobileAgentPackageRequest) GetCloudPhoneType() *string {
	return s.CloudPhoneType
}

func (s *CreateMobileAgentPackageRequest) GetCreditAmount() *string {
	return s.CreditAmount
}

func (s *CreateMobileAgentPackageRequest) GetCreditConfig() *string {
	return s.CreditConfig
}

func (s *CreateMobileAgentPackageRequest) GetDisplayConfig() *CreateMobileAgentPackageRequestDisplayConfig {
	return s.DisplayConfig
}

func (s *CreateMobileAgentPackageRequest) GetImageId() *string {
	return s.ImageId
}

func (s *CreateMobileAgentPackageRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *CreateMobileAgentPackageRequest) GetMobileAgentPackageSpec() *string {
	return s.MobileAgentPackageSpec
}

func (s *CreateMobileAgentPackageRequest) GetPackageSpecId() *int64 {
	return s.PackageSpecId
}

func (s *CreateMobileAgentPackageRequest) GetPaidCallbackUrl() *string {
	return s.PaidCallbackUrl
}

func (s *CreateMobileAgentPackageRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *CreateMobileAgentPackageRequest) GetPeriodUnit() *string {
	return s.PeriodUnit
}

func (s *CreateMobileAgentPackageRequest) GetPromotionId() *string {
	return s.PromotionId
}

func (s *CreateMobileAgentPackageRequest) GetTag() []*CreateMobileAgentPackageRequestTag {
	return s.Tag
}

func (s *CreateMobileAgentPackageRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateMobileAgentPackageRequest) SetAmount(v string) *CreateMobileAgentPackageRequest {
	s.Amount = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetAutoPay(v bool) *CreateMobileAgentPackageRequest {
	s.AutoPay = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetAutoRenew(v bool) *CreateMobileAgentPackageRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetBandwidthPackageId(v string) *CreateMobileAgentPackageRequest {
	s.BandwidthPackageId = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetBizRegionId(v string) *CreateMobileAgentPackageRequest {
	s.BizRegionId = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetChannelCookie(v string) *CreateMobileAgentPackageRequest {
	s.ChannelCookie = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetCloudPhoneType(v string) *CreateMobileAgentPackageRequest {
	s.CloudPhoneType = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetCreditAmount(v string) *CreateMobileAgentPackageRequest {
	s.CreditAmount = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetCreditConfig(v string) *CreateMobileAgentPackageRequest {
	s.CreditConfig = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetDisplayConfig(v *CreateMobileAgentPackageRequestDisplayConfig) *CreateMobileAgentPackageRequest {
	s.DisplayConfig = v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetImageId(v string) *CreateMobileAgentPackageRequest {
	s.ImageId = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetInstanceName(v string) *CreateMobileAgentPackageRequest {
	s.InstanceName = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetMobileAgentPackageSpec(v string) *CreateMobileAgentPackageRequest {
	s.MobileAgentPackageSpec = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetPackageSpecId(v int64) *CreateMobileAgentPackageRequest {
	s.PackageSpecId = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetPaidCallbackUrl(v string) *CreateMobileAgentPackageRequest {
	s.PaidCallbackUrl = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetPeriod(v int32) *CreateMobileAgentPackageRequest {
	s.Period = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetPeriodUnit(v string) *CreateMobileAgentPackageRequest {
	s.PeriodUnit = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetPromotionId(v string) *CreateMobileAgentPackageRequest {
	s.PromotionId = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetTag(v []*CreateMobileAgentPackageRequestTag) *CreateMobileAgentPackageRequest {
	s.Tag = v
	return s
}

func (s *CreateMobileAgentPackageRequest) SetZoneId(v string) *CreateMobileAgentPackageRequest {
	s.ZoneId = &v
	return s
}

func (s *CreateMobileAgentPackageRequest) Validate() error {
	if s.DisplayConfig != nil {
		if err := s.DisplayConfig.Validate(); err != nil {
			return err
		}
	}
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

type CreateMobileAgentPackageRequestDisplayConfig struct {
	// The display density, in dpi. Valid values: 120 to 600. The value must be an integer. This parameter is supported only for the matrix (CPS) form. If this parameter is specified for the instance group (VM) form, InvalidDpi is returned and no order is generated. The display density for the VM form is derived from the resolution.
	//
	// example:
	//
	// 480
	Dpi *int32 `json:"Dpi,omitempty" xml:"Dpi,omitempty"`
	// The resolution height, in pixels. The value must be an even number. The valid value range varies by fulfillment form: 300 to 3000 for the instance group (VM) form, and 480 to 2640 for the matrix (CPS) form. This parameter must be specified together with ResolutionWidth. The width and height are validated separately. There are no restrictions on the aspect ratio or the size relationship between width and height.
	//
	// example:
	//
	// 1920
	ResolutionHeight *int32 `json:"ResolutionHeight,omitempty" xml:"ResolutionHeight,omitempty"`
	// The resolution width, in pixels. The value must be an even number. The valid value range varies by fulfillment form: 300 to 3000 for the instance group (VM) form, and 480 to 2640 for the matrix (CPS) form. This parameter must be specified together with ResolutionHeight. If only one of them is specified, InvalidDisplayConfig is returned. If the value exceeds the valid range for the corresponding form, InvalidDisplayConfig is also returned and no order is generated.
	//
	// example:
	//
	// 1080
	ResolutionWidth *int32 `json:"ResolutionWidth,omitempty" xml:"ResolutionWidth,omitempty"`
}

func (s CreateMobileAgentPackageRequestDisplayConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateMobileAgentPackageRequestDisplayConfig) GoString() string {
	return s.String()
}

func (s *CreateMobileAgentPackageRequestDisplayConfig) GetDpi() *int32 {
	return s.Dpi
}

func (s *CreateMobileAgentPackageRequestDisplayConfig) GetResolutionHeight() *int32 {
	return s.ResolutionHeight
}

func (s *CreateMobileAgentPackageRequestDisplayConfig) GetResolutionWidth() *int32 {
	return s.ResolutionWidth
}

func (s *CreateMobileAgentPackageRequestDisplayConfig) SetDpi(v int32) *CreateMobileAgentPackageRequestDisplayConfig {
	s.Dpi = &v
	return s
}

func (s *CreateMobileAgentPackageRequestDisplayConfig) SetResolutionHeight(v int32) *CreateMobileAgentPackageRequestDisplayConfig {
	s.ResolutionHeight = &v
	return s
}

func (s *CreateMobileAgentPackageRequestDisplayConfig) SetResolutionWidth(v int32) *CreateMobileAgentPackageRequestDisplayConfig {
	s.ResolutionWidth = &v
	return s
}

func (s *CreateMobileAgentPackageRequestDisplayConfig) Validate() error {
	return dara.Validate(s)
}

type CreateMobileAgentPackageRequestTag struct {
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

func (s CreateMobileAgentPackageRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateMobileAgentPackageRequestTag) GoString() string {
	return s.String()
}

func (s *CreateMobileAgentPackageRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateMobileAgentPackageRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateMobileAgentPackageRequestTag) SetKey(v string) *CreateMobileAgentPackageRequestTag {
	s.Key = &v
	return s
}

func (s *CreateMobileAgentPackageRequestTag) SetValue(v string) *CreateMobileAgentPackageRequestTag {
	s.Value = &v
	return s
}

func (s *CreateMobileAgentPackageRequestTag) Validate() error {
	return dara.Validate(s)
}
