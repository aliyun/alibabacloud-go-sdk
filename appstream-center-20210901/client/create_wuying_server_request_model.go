// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWuyingServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAmount(v int32) *CreateWuyingServerRequest
	GetAmount() *int32
	SetAutoPay(v bool) *CreateWuyingServerRequest
	GetAutoPay() *bool
	SetAutoRenew(v bool) *CreateWuyingServerRequest
	GetAutoRenew() *bool
	SetBandwidth(v int32) *CreateWuyingServerRequest
	GetBandwidth() *int32
	SetBizRegionId(v string) *CreateWuyingServerRequest
	GetBizRegionId() *string
	SetChargeType(v string) *CreateWuyingServerRequest
	GetChargeType() *string
	SetDataDisk(v []*CreateWuyingServerRequestDataDisk) *CreateWuyingServerRequest
	GetDataDisk() []*CreateWuyingServerRequestDataDisk
	SetErdmaEnabled(v bool) *CreateWuyingServerRequest
	GetErdmaEnabled() *bool
	SetGpuDriverVersion(v string) *CreateWuyingServerRequest
	GetGpuDriverVersion() *string
	SetHostName(v string) *CreateWuyingServerRequest
	GetHostName() *string
	SetIdempotenceToken(v string) *CreateWuyingServerRequest
	GetIdempotenceToken() *string
	SetImageId(v string) *CreateWuyingServerRequest
	GetImageId() *string
	SetMaxPrice(v float32) *CreateWuyingServerRequest
	GetMaxPrice() *float32
	SetModelConfig(v *CreateWuyingServerRequestModelConfig) *CreateWuyingServerRequest
	GetModelConfig() *CreateWuyingServerRequestModelConfig
	SetNetworkStrategyType(v string) *CreateWuyingServerRequest
	GetNetworkStrategyType() *string
	SetOfficeSiteId(v string) *CreateWuyingServerRequest
	GetOfficeSiteId() *string
	SetPassword(v string) *CreateWuyingServerRequest
	GetPassword() *string
	SetPeriod(v int32) *CreateWuyingServerRequest
	GetPeriod() *int32
	SetPeriodUnit(v string) *CreateWuyingServerRequest
	GetPeriodUnit() *string
	SetProductType(v string) *CreateWuyingServerRequest
	GetProductType() *string
	SetPromotionId(v string) *CreateWuyingServerRequest
	GetPromotionId() *string
	SetSavingPlanId(v string) *CreateWuyingServerRequest
	GetSavingPlanId() *string
	SetServerInstanceType(v string) *CreateWuyingServerRequest
	GetServerInstanceType() *string
	SetServerPortRange(v string) *CreateWuyingServerRequest
	GetServerPortRange() *string
	SetSubPayType(v string) *CreateWuyingServerRequest
	GetSubPayType() *string
	SetSystemDiskCategory(v string) *CreateWuyingServerRequest
	GetSystemDiskCategory() *string
	SetSystemDiskPerformanceLevel(v string) *CreateWuyingServerRequest
	GetSystemDiskPerformanceLevel() *string
	SetSystemDiskSize(v int32) *CreateWuyingServerRequest
	GetSystemDiskSize() *int32
	SetVSwitchIds(v []*string) *CreateWuyingServerRequest
	GetVSwitchIds() []*string
	SetVirtualNodePoolId(v string) *CreateWuyingServerRequest
	GetVirtualNodePoolId() *string
	SetWuyingServerName(v string) *CreateWuyingServerRequest
	GetWuyingServerName() *string
}

type CreateWuyingServerRequest struct {
	// The number of workstations to create. Default value: 1. Valid values: 1 to 100.
	//
	// example:
	//
	// 1
	Amount *int32 `json:"Amount,omitempty" xml:"Amount,omitempty"`
	// Specifies whether to enable automatic payment. Default value: false.
	//
	// - true: The system attempts to automatically pay the order when it is placed.
	//
	// - false: You must manually pay the order after it is created.
	//
	// A returned workstation ID does not indicate that the resource has been created. You must still confirm that the order payment is complete and query the workstation status.
	//
	// example:
	//
	// false
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// Specifies whether to enable auto-renewal. Default value: false.
	//
	// - true: Auto-renewal is enabled.
	//
	// - false: Auto-renewal is not enabled.
	//
	// Whether this parameter can be configured depends on the sales rules of the selected billing method.
	//
	// example:
	//
	// false
	AutoRenew *bool `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The bandwidth. Unit: Mbit/s. If this parameter is specified, the value must be greater than 0 and cannot exceed 1000.
	//
	// This parameter is required when NetworkStrategyType is set to DirectIp. The value must also meet the actual available configurations of the target region and office network.
	//
	// example:
	//
	// 10
	Bandwidth *int32 `json:"Bandwidth,omitempty" xml:"Bandwidth,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// The billing method. **This parameter is required.*	- If this parameter is not specified or an unrecognized value is specified, InvalidParameter.chargeType is returned.
	//
	// - PrePaid: subscription. You must also specify Period and PeriodUnit, and use the matching SubPayType value prePaid.
	//
	// - PostPaid: pay-as-you-go. The sub-billing type and specification must support the corresponding sales method.
	//
	// example:
	//
	// PrePaid
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The list of data cloud disks. This parameter is optional. You can specify up to 16 data cloud disks, and the number cannot exceed the maximum number supported by the selected workstation specification. The data cloud disk type and performance level in the same request must be the same. The capacity of each data cloud disk is verified separately.
	DataDisk []*CreateWuyingServerRequestDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
	// Specifies whether to enable the dedicated eRDMA network interface. Valid values:
	//
	// - `true`: Enabled.
	//
	// - `false`: Disabled.
	//
	// example:
	//
	// true
	ErdmaEnabled *bool `json:"ErdmaEnabled,omitempty" xml:"ErdmaEnabled,omitempty"`
	// The configuration version of the GPU driver, such as grid19.
	//
	// example:
	//
	// grid19
	GpuDriverVersion *string `json:"GpuDriverVersion,omitempty" xml:"GpuDriverVersion,omitempty"`
	// The hostname. The limits are as follows:
	//
	// - A half-width period (.) and a hyphen (-) cannot be used as the first or last character, and cannot be used consecutively.
	//
	// - Windows workstation: The hostname must be 2 to 15 characters in length. Half-width periods (.) are not supported. Hyphens cannot be used consecutively, and the hostname cannot contain only digits. The hostname can contain uppercase letters, lowercase letters, digits, and hyphens (-).
	//
	// - Linux workstation:
	//
	//   - The hostname must be 2 to 64 characters in length. Multiple half-width periods (.) are supported. The hostname is divided into segments by periods, and each segment can contain uppercase letters, lowercase letters, digits, and hyphens (-).
	//
	//   - You can use the ${instance_id} placeholder to write the instance ID into the HostName parameter. For example, if HostName is set to k8s-${instance_id} and the created ECS instance ID is i-123abc****, the hostname of the instance is k8s-i-123abc****.
	//
	// - When you create multiple workstation instances at a time, you can use the name_prefix[begin_number,bits]name_suffix naming format to uniformly name the workstations. For example, if HostName is set to ecd-[1,4]-test, the hostname of the first workstation is ecd-0001-test, the hostname of the second workstation is ecd-0002-test, and so on.
	//
	//   - name_prefix: the prefix of the hostname.
	//
	//   - [begin_number,bits]: the sequential number in the hostname.
	//
	//     - begin_number: the starting number. Valid values: 0 to 999999. Default value: 0. If the value is invalid, it is set to 0.
	//
	//     - bits: the number of digits. Valid values: 1 to 6. Default value: 6. If the value is invalid, it is set to 6.
	//
	//   - name_suffix: the suffix of the hostname.
	//
	// example:
	//
	// testhost
	HostName *string `json:"HostName,omitempty" xml:"HostName,omitempty"`
	// The idempotency token that ensures the uniqueness of the operation.
	//
	// example:
	//
	// 6a1b8c3d
	IdempotenceToken *string `json:"IdempotenceToken,omitempty" xml:"IdempotenceToken,omitempty"`
	// The ID of the workstation image. **This parameter is required when you create a workstation by calling this operation.*	- If this parameter is not specified, InvalidParameter.imageId is returned.
	//
	// You can call [ListImage](~~ListImage~~) to obtain the image ID applicable to the target workstation.
	//
	// example:
	//
	// img-bp13mu****
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The maximum price for a preemptible workstation. This parameter is required when ChargeType is set to PostPaid and SubPayType is set to spot. If this parameter is not specified, InvalidParameter.maxPrice is returned. The final availability for purchase depends on the preemptible sales rules of the target specification.
	//
	// example:
	//
	// 0.05
	MaxPrice *float32 `json:"MaxPrice,omitempty" xml:"MaxPrice,omitempty"`
	// The model configuration for a model workstation. This parameter is required when ProductType is set to WuyingModelServer. It includes the model identifier, access method, and runtime configuration.
	//
	// example:
	//
	// {"ModelId":"demo-model","ModelAccessMethod":"Lan","ServerRunConfig":{"SettingMode":"Basic","MaxModelLen":16384,"MaxNumSeqs":4}}
	ModelConfig *CreateWuyingServerRequestModelConfig `json:"ModelConfig,omitempty" xml:"ModelConfig,omitempty" type:"Struct"`
	// The network policy type (invitational preview).
	//
	// example:
	//
	// DirectIp
	NetworkStrategyType *string `json:"NetworkStrategyType,omitempty" xml:"NetworkStrategyType,omitempty"`
	// The ID of the office network. To specify an office network, specify the ID of an available office network for the current account in the target region.
	//
	// If this parameter is not specified, the service attempts to reuse a valid office network configured for the current account in the region. If no reusable network is available, a default office network is created. If this process fails, the workstation creation fails.
	//
	// The office network ID is different from the region ID and zone ID. You cannot use the zone ID returned by [ListZones](~~ListZones~~) as a substitute.
	//
	// example:
	//
	// cn-hangzhou+dir-643067****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The logon password of the workstation. **This parameter is required when you create a workstation by calling this operation.*	- If this parameter is not specified, InvalidParameter.password is returned.
	//
	// The password must be 8 to 30 characters in length and must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. Spaces, Chinese characters, backslashes, and double quotation marks are not supported. The supported special characters are:
	//
	// ~~~text
	//
	// ()`~!@#$%^&*-_+=|{}[]:;\"<>,.?/
	//
	// ~~~
	//
	// The password of a Windows workstation cannot start with a forward slash /.
	//
	// example:
	//
	// YourPassword123
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The numeric part of the subscription duration. This parameter is used together with PeriodUnit.
	//
	// **This parameter is required when ChargeType is set to PrePaid, and you must also specify PeriodUnit. This parameter does not have a default value.*	- If this parameter is not specified, InvalidParameter.period is returned (HTTP status code: 400). For example, Period=1 and PeriodUnit=Month indicate a subscription duration of one month.
	//
	// The numeric value and unit are verified as a combination based on the request and are not automatically converted to other periods. The subscription duration must comply with the sales rules of the target workstation product. If the order verification determines that the combination exceeds the allowed range, OrderPeriod.Invalid is returned (HTTP status code: 400).
	//
	// example:
	//
	// 1
	Period *int32 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The unit of the subscription duration. This parameter is used together with Period.
	//
	// **This parameter is required when ChargeType is set to PrePaid, and you must also specify Period.*	- If this parameter is not specified or an unrecognized unit is specified, InvalidParameter.periodUnit is returned (HTTP status code: 400). The value is case-sensitive.
	//
	// The following units are recognized by this operation:
	//
	// - Hour: hour.
	//
	// - Day: day.
	//
	// - Week: week.
	//
	// - Month: month.
	//
	// - Year: year.
	//
	// The actual combinations of units and numeric values that can be purchased must comply with the sales rules of the target workstation product. The fact that a unit is recognized does not mean that the combination can definitely be purchased.
	//
	// example:
	//
	// Month
	PeriodUnit *string `json:"PeriodUnit,omitempty" xml:"PeriodUnit,omitempty"`
	// The product type. For model creation workstations, set this parameter to WuyingModelServer.
	//
	// example:
	//
	// WuyingModelServer
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// The ID of the discount.
	//
	//
	// > If PromotionId is specified, the system attempts to apply the corresponding discount.
	//
	// example:
	//
	// 17440009****
	PromotionId *string `json:"PromotionId,omitempty" xml:"PromotionId,omitempty"`
	// The ID of the savings plan.
	//
	// example:
	//
	// spn-ce3f5b4fk**46CY
	SavingPlanId *string `json:"SavingPlanId,omitempty" xml:"SavingPlanId,omitempty"`
	// The workstation specification. **This parameter is required.*	- If this parameter is not specified, InvalidParameter.serverInstanceType is returned.
	//
	// You can call [ListNodeInstanceType](~~ListNodeInstanceType~~) to query the specifications available for purchase in the target region and confirm that they support the selected billing method.
	//
	// example:
	//
	// eds.proworkstation_flagship_elite_ne.96c384g.192g4x
	ServerInstanceType *string `json:"ServerInstanceType,omitempty" xml:"ServerInstanceType,omitempty"`
	// The service port range.
	//
	// example:
	//
	// 22/22
	ServerPortRange *string `json:"ServerPortRange,omitempty" xml:"ServerPortRange,omitempty"`
	// The sub-billing type. This parameter must match ChargeType and the sales method of the target specification.
	//
	// Billing combinations for Enterprise Edition workstations:
	//
	// - ChargeType=PrePaid: Use prePaid to indicate subscription. You cannot use postPaid.
	//
	// - ChargeType=PostPaid: Use postPaid to indicate pay-as-you-go. To use spot for preemptible billing, you must also specify MaxPrice, and the target specification must support this method.
	//
	// If this parameter is not specified, the default value for PrePaid is prePaid, and the default value for PostPaid is postPaid. Incompatible combinations may return InvalidOrder.CommodityCodeNotMatch.
	//
	// The enum values are as follows. The actual availability is subject to the sales method of the target resource. You cannot arbitrarily combine different billing types.
	//
	// - prePaid: subscription.
	//
	// - postPaid: pay-as-you-go.
	//
	// - spot: preemptible billing.
	//
	// - duration: duration package.
	//
	// - mau: pay-as-you-go based on monthly active users.
	//
	// - monthPackage: monthly package.
	//
	// example:
	//
	// prePaid
	SubPayType *string `json:"SubPayType,omitempty" xml:"SubPayType,omitempty"`
	// The type of the system cloud disk. Default value: cloud_auto.
	//
	// - cloud: basic cloud disk.
	//
	// - cloud_efficiency: ultra disk.
	//
	// - cloud_ssd: standard SSD.
	//
	// - cloud_essd: ESSD.
	//
	// - cloud_auto: ESSD AutoPL disk.
	//
	// When you use cloud_essd, you must specify SystemDiskPerformanceLevel. The final availability is subject to the limits of the specification, region, and cloud disk capacity.
	//
	// example:
	//
	// cloud_auto
	SystemDiskCategory *string `json:"SystemDiskCategory,omitempty" xml:"SystemDiskCategory,omitempty"`
	// The performance level of the ESSD system cloud disk. This parameter is required when SystemDiskCategory is set to cloud_essd.
	//
	// - PL0: ESSD performance level 0.
	//
	// - PL1: ESSD performance level 1.
	//
	// - PL2: ESSD performance level 2.
	//
	// - PL3: ESSD performance level 3.
	//
	// The capacity must also meet the 10 GiB step size for the system cloud disk: at least 20 GiB for PL0 and PL1, at least 470 GiB for PL2, and at least 1270 GiB for PL3.
	//
	// example:
	//
	// PL0
	SystemDiskPerformanceLevel *string `json:"SystemDiskPerformanceLevel,omitempty" xml:"SystemDiskPerformanceLevel,omitempty"`
	// The size of the system cloud disk. Unit: GiB. Default value: 200. The value must be a multiple of 10. The general valid range is 20 to 65536. The value must also meet the capacity limits of the selected cloud disk type and performance level.
	//
	// The size of a basic cloud disk cannot exceed 2000 GiB. The size of a standard SSD or ultra disk cannot exceed 32768 GiB. If the system cloud disk capacity required by the selected image is greater than the requested value, the capacity required by the image is used during creation.
	//
	// example:
	//
	// 100
	SystemDiskSize *int32 `json:"SystemDiskSize,omitempty" xml:"SystemDiskSize,omitempty"`
	// The list of office network vSwitches.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The ID of the existing virtual node pool. This parameter is optional. If this parameter is specified, the node pool must exist and belong to the current account.
	//
	// This operation associates the workstation with an existing node pool and does not create a node pool. If this parameter is not specified, this association is not established.
	//
	// example:
	//
	// vnp-0b************gyw
	VirtualNodePoolId *string `json:"VirtualNodePoolId,omitempty" xml:"VirtualNodePoolId,omitempty"`
	// The name of the workstation. If you create multiple workstations, a numeric suffix is automatically added.
	//
	// example:
	//
	// exampleServerName
	WuyingServerName *string `json:"WuyingServerName,omitempty" xml:"WuyingServerName,omitempty"`
}

func (s CreateWuyingServerRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWuyingServerRequest) GoString() string {
	return s.String()
}

func (s *CreateWuyingServerRequest) GetAmount() *int32 {
	return s.Amount
}

func (s *CreateWuyingServerRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *CreateWuyingServerRequest) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *CreateWuyingServerRequest) GetBandwidth() *int32 {
	return s.Bandwidth
}

func (s *CreateWuyingServerRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *CreateWuyingServerRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *CreateWuyingServerRequest) GetDataDisk() []*CreateWuyingServerRequestDataDisk {
	return s.DataDisk
}

func (s *CreateWuyingServerRequest) GetErdmaEnabled() *bool {
	return s.ErdmaEnabled
}

func (s *CreateWuyingServerRequest) GetGpuDriverVersion() *string {
	return s.GpuDriverVersion
}

func (s *CreateWuyingServerRequest) GetHostName() *string {
	return s.HostName
}

func (s *CreateWuyingServerRequest) GetIdempotenceToken() *string {
	return s.IdempotenceToken
}

func (s *CreateWuyingServerRequest) GetImageId() *string {
	return s.ImageId
}

func (s *CreateWuyingServerRequest) GetMaxPrice() *float32 {
	return s.MaxPrice
}

func (s *CreateWuyingServerRequest) GetModelConfig() *CreateWuyingServerRequestModelConfig {
	return s.ModelConfig
}

func (s *CreateWuyingServerRequest) GetNetworkStrategyType() *string {
	return s.NetworkStrategyType
}

func (s *CreateWuyingServerRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *CreateWuyingServerRequest) GetPassword() *string {
	return s.Password
}

func (s *CreateWuyingServerRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *CreateWuyingServerRequest) GetPeriodUnit() *string {
	return s.PeriodUnit
}

func (s *CreateWuyingServerRequest) GetProductType() *string {
	return s.ProductType
}

func (s *CreateWuyingServerRequest) GetPromotionId() *string {
	return s.PromotionId
}

func (s *CreateWuyingServerRequest) GetSavingPlanId() *string {
	return s.SavingPlanId
}

func (s *CreateWuyingServerRequest) GetServerInstanceType() *string {
	return s.ServerInstanceType
}

func (s *CreateWuyingServerRequest) GetServerPortRange() *string {
	return s.ServerPortRange
}

func (s *CreateWuyingServerRequest) GetSubPayType() *string {
	return s.SubPayType
}

func (s *CreateWuyingServerRequest) GetSystemDiskCategory() *string {
	return s.SystemDiskCategory
}

func (s *CreateWuyingServerRequest) GetSystemDiskPerformanceLevel() *string {
	return s.SystemDiskPerformanceLevel
}

func (s *CreateWuyingServerRequest) GetSystemDiskSize() *int32 {
	return s.SystemDiskSize
}

func (s *CreateWuyingServerRequest) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateWuyingServerRequest) GetVirtualNodePoolId() *string {
	return s.VirtualNodePoolId
}

func (s *CreateWuyingServerRequest) GetWuyingServerName() *string {
	return s.WuyingServerName
}

func (s *CreateWuyingServerRequest) SetAmount(v int32) *CreateWuyingServerRequest {
	s.Amount = &v
	return s
}

func (s *CreateWuyingServerRequest) SetAutoPay(v bool) *CreateWuyingServerRequest {
	s.AutoPay = &v
	return s
}

func (s *CreateWuyingServerRequest) SetAutoRenew(v bool) *CreateWuyingServerRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateWuyingServerRequest) SetBandwidth(v int32) *CreateWuyingServerRequest {
	s.Bandwidth = &v
	return s
}

func (s *CreateWuyingServerRequest) SetBizRegionId(v string) *CreateWuyingServerRequest {
	s.BizRegionId = &v
	return s
}

func (s *CreateWuyingServerRequest) SetChargeType(v string) *CreateWuyingServerRequest {
	s.ChargeType = &v
	return s
}

func (s *CreateWuyingServerRequest) SetDataDisk(v []*CreateWuyingServerRequestDataDisk) *CreateWuyingServerRequest {
	s.DataDisk = v
	return s
}

func (s *CreateWuyingServerRequest) SetErdmaEnabled(v bool) *CreateWuyingServerRequest {
	s.ErdmaEnabled = &v
	return s
}

func (s *CreateWuyingServerRequest) SetGpuDriverVersion(v string) *CreateWuyingServerRequest {
	s.GpuDriverVersion = &v
	return s
}

func (s *CreateWuyingServerRequest) SetHostName(v string) *CreateWuyingServerRequest {
	s.HostName = &v
	return s
}

func (s *CreateWuyingServerRequest) SetIdempotenceToken(v string) *CreateWuyingServerRequest {
	s.IdempotenceToken = &v
	return s
}

func (s *CreateWuyingServerRequest) SetImageId(v string) *CreateWuyingServerRequest {
	s.ImageId = &v
	return s
}

func (s *CreateWuyingServerRequest) SetMaxPrice(v float32) *CreateWuyingServerRequest {
	s.MaxPrice = &v
	return s
}

func (s *CreateWuyingServerRequest) SetModelConfig(v *CreateWuyingServerRequestModelConfig) *CreateWuyingServerRequest {
	s.ModelConfig = v
	return s
}

func (s *CreateWuyingServerRequest) SetNetworkStrategyType(v string) *CreateWuyingServerRequest {
	s.NetworkStrategyType = &v
	return s
}

func (s *CreateWuyingServerRequest) SetOfficeSiteId(v string) *CreateWuyingServerRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *CreateWuyingServerRequest) SetPassword(v string) *CreateWuyingServerRequest {
	s.Password = &v
	return s
}

func (s *CreateWuyingServerRequest) SetPeriod(v int32) *CreateWuyingServerRequest {
	s.Period = &v
	return s
}

func (s *CreateWuyingServerRequest) SetPeriodUnit(v string) *CreateWuyingServerRequest {
	s.PeriodUnit = &v
	return s
}

func (s *CreateWuyingServerRequest) SetProductType(v string) *CreateWuyingServerRequest {
	s.ProductType = &v
	return s
}

func (s *CreateWuyingServerRequest) SetPromotionId(v string) *CreateWuyingServerRequest {
	s.PromotionId = &v
	return s
}

func (s *CreateWuyingServerRequest) SetSavingPlanId(v string) *CreateWuyingServerRequest {
	s.SavingPlanId = &v
	return s
}

func (s *CreateWuyingServerRequest) SetServerInstanceType(v string) *CreateWuyingServerRequest {
	s.ServerInstanceType = &v
	return s
}

func (s *CreateWuyingServerRequest) SetServerPortRange(v string) *CreateWuyingServerRequest {
	s.ServerPortRange = &v
	return s
}

func (s *CreateWuyingServerRequest) SetSubPayType(v string) *CreateWuyingServerRequest {
	s.SubPayType = &v
	return s
}

func (s *CreateWuyingServerRequest) SetSystemDiskCategory(v string) *CreateWuyingServerRequest {
	s.SystemDiskCategory = &v
	return s
}

func (s *CreateWuyingServerRequest) SetSystemDiskPerformanceLevel(v string) *CreateWuyingServerRequest {
	s.SystemDiskPerformanceLevel = &v
	return s
}

func (s *CreateWuyingServerRequest) SetSystemDiskSize(v int32) *CreateWuyingServerRequest {
	s.SystemDiskSize = &v
	return s
}

func (s *CreateWuyingServerRequest) SetVSwitchIds(v []*string) *CreateWuyingServerRequest {
	s.VSwitchIds = v
	return s
}

func (s *CreateWuyingServerRequest) SetVirtualNodePoolId(v string) *CreateWuyingServerRequest {
	s.VirtualNodePoolId = &v
	return s
}

func (s *CreateWuyingServerRequest) SetWuyingServerName(v string) *CreateWuyingServerRequest {
	s.WuyingServerName = &v
	return s
}

func (s *CreateWuyingServerRequest) Validate() error {
	if s.DataDisk != nil {
		for _, item := range s.DataDisk {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ModelConfig != nil {
		if err := s.ModelConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWuyingServerRequestDataDisk struct {
	// The type of the data cloud disk.
	//
	// - cloud: basic cloud disk.
	//
	// - cloud_efficiency: ultra disk.
	//
	// - cloud_ssd: standard SSD.
	//
	// - cloud_essd: ESSD.
	//
	// - cloud_auto: ESSD AutoPL disk.
	//
	// If this parameter is not specified, cloud is used. The final availability is subject to the limits of the specification, region, and cloud disk capacity.
	//
	// example:
	//
	// cloud_auto
	DataDiskCategory *string `json:"DataDiskCategory,omitempty" xml:"DataDiskCategory,omitempty"`
	// The performance level of the ESSD data cloud disk. This parameter takes effect when cloud_essd is used. If this parameter is not specified, the default value PL1 is used.
	//
	// - PL0: ESSD performance level 0.
	//
	// - PL1: ESSD performance level 1.
	//
	// - PL2: ESSD performance level 2.
	//
	// - PL3: ESSD performance level 3.
	//
	// Based on the 10 GiB step size for data cloud disks, the minimum capacity is 10 GiB for PL0, 20 GiB for PL1, 470 GiB for PL2, and 1270 GiB for PL3.
	//
	// example:
	//
	// PL0
	DataDiskPerformanceLevel *string `json:"DataDiskPerformanceLevel,omitempty" xml:"DataDiskPerformanceLevel,omitempty"`
	// The size of the data cloud disk. Unit: GiB. This parameter is required when you configure a data cloud disk. The value must be a positive integer and a multiple of 10, and cannot exceed 65536.
	//
	// The value must also fall within the capacity range of the selected cloud disk type: a basic cloud disk cannot exceed 2000 GiB, a standard SSD or ultra disk must be 20 to 32768 GiB, and an ESSD must also meet the minimum capacity requirement of the performance level.
	//
	// example:
	//
	// 100
	DataDiskSize *int32 `json:"DataDiskSize,omitempty" xml:"DataDiskSize,omitempty"`
}

func (s CreateWuyingServerRequestDataDisk) String() string {
	return dara.Prettify(s)
}

func (s CreateWuyingServerRequestDataDisk) GoString() string {
	return s.String()
}

func (s *CreateWuyingServerRequestDataDisk) GetDataDiskCategory() *string {
	return s.DataDiskCategory
}

func (s *CreateWuyingServerRequestDataDisk) GetDataDiskPerformanceLevel() *string {
	return s.DataDiskPerformanceLevel
}

func (s *CreateWuyingServerRequestDataDisk) GetDataDiskSize() *int32 {
	return s.DataDiskSize
}

func (s *CreateWuyingServerRequestDataDisk) SetDataDiskCategory(v string) *CreateWuyingServerRequestDataDisk {
	s.DataDiskCategory = &v
	return s
}

func (s *CreateWuyingServerRequestDataDisk) SetDataDiskPerformanceLevel(v string) *CreateWuyingServerRequestDataDisk {
	s.DataDiskPerformanceLevel = &v
	return s
}

func (s *CreateWuyingServerRequestDataDisk) SetDataDiskSize(v int32) *CreateWuyingServerRequestDataDisk {
	s.DataDiskSize = &v
	return s
}

func (s *CreateWuyingServerRequestDataDisk) Validate() error {
	return dara.Validate(s)
}

type CreateWuyingServerRequestModelConfig struct {
	// The model access method. Normal indicates standard access, and Lan indicates LAN access. Default value: Normal.
	//
	// example:
	//
	// Lan
	ModelAccessMethod *string `json:"ModelAccessMethod,omitempty" xml:"ModelAccessMethod,omitempty"`
	// The actual model ID, which is obtained from the model list. This parameter is required for model creation workstations.
	//
	// example:
	//
	// demo-model
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The custom model ID defined by the tenant. If this parameter is not specified, ModelId is used.
	//
	// example:
	//
	// demo-model
	ServedModelName *string `json:"ServedModelName,omitempty" xml:"ServedModelName,omitempty"`
	// The runtime configuration of the model service, including the Settings mode, maximum context length, and maximum concurrent sequences. This parameter is required for model creation workstations. To use the default values of the specification, you can specify {"SettingMode":"Basic"}.
	//
	// example:
	//
	// {"SettingMode":"Basic","MaxModelLen":16384,"MaxNumSeqs":4}
	ServerRunConfig *CreateWuyingServerRequestModelConfigServerRunConfig `json:"ServerRunConfig,omitempty" xml:"ServerRunConfig,omitempty" type:"Struct"`
	// The model runtime parameters submitted by specification. The key names and value types are consistent with the RunConfigDefaults returned by ListNodeInstanceType. If this parameter is specified together with ServerRunConfig, this parameter takes precedence and the values are not merged. An empty object indicates that the default values are used.
	//
	// example:
	//
	// {"serviceType":"ref2va","steps":20,"deploymentMode":"replicas"}
	ServerRunConfigMap map[string]interface{} `json:"ServerRunConfigMap,omitempty" xml:"ServerRunConfigMap,omitempty"`
}

func (s CreateWuyingServerRequestModelConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateWuyingServerRequestModelConfig) GoString() string {
	return s.String()
}

func (s *CreateWuyingServerRequestModelConfig) GetModelAccessMethod() *string {
	return s.ModelAccessMethod
}

func (s *CreateWuyingServerRequestModelConfig) GetModelId() *string {
	return s.ModelId
}

func (s *CreateWuyingServerRequestModelConfig) GetServedModelName() *string {
	return s.ServedModelName
}

func (s *CreateWuyingServerRequestModelConfig) GetServerRunConfig() *CreateWuyingServerRequestModelConfigServerRunConfig {
	return s.ServerRunConfig
}

func (s *CreateWuyingServerRequestModelConfig) GetServerRunConfigMap() map[string]interface{} {
	return s.ServerRunConfigMap
}

func (s *CreateWuyingServerRequestModelConfig) SetModelAccessMethod(v string) *CreateWuyingServerRequestModelConfig {
	s.ModelAccessMethod = &v
	return s
}

func (s *CreateWuyingServerRequestModelConfig) SetModelId(v string) *CreateWuyingServerRequestModelConfig {
	s.ModelId = &v
	return s
}

func (s *CreateWuyingServerRequestModelConfig) SetServedModelName(v string) *CreateWuyingServerRequestModelConfig {
	s.ServedModelName = &v
	return s
}

func (s *CreateWuyingServerRequestModelConfig) SetServerRunConfig(v *CreateWuyingServerRequestModelConfigServerRunConfig) *CreateWuyingServerRequestModelConfig {
	s.ServerRunConfig = v
	return s
}

func (s *CreateWuyingServerRequestModelConfig) SetServerRunConfigMap(v map[string]interface{}) *CreateWuyingServerRequestModelConfig {
	s.ServerRunConfigMap = v
	return s
}

func (s *CreateWuyingServerRequestModelConfig) Validate() error {
	if s.ServerRunConfig != nil {
		if err := s.ServerRunConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWuyingServerRequestModelConfigServerRunConfig struct {
	// The maximum context length of the model service. If this parameter is omitted, the default value of the selected specification is used. The value must be within the range allowed by the selected specification.
	//
	// example:
	//
	// 16384
	MaxModelLen *int64 `json:"MaxModelLen,omitempty" xml:"MaxModelLen,omitempty"`
	// The maximum concurrency of the model service. If this parameter is omitted, the recommended value RecommendedMaxNumSeqs of the selected specification is used. The value must be within the range allowed by the selected specification.
	//
	// example:
	//
	// 4
	MaxNumSeqs *int32 `json:"MaxNumSeqs,omitempty" xml:"MaxNumSeqs,omitempty"`
	// The setting mode of the model service runtime configuration. Basic indicates basic settings, and CustomStartupCommand indicates a custom startup command. If this parameter is omitted or set to null, Basic is used.
	//
	// example:
	//
	// Basic
	SettingMode *string `json:"SettingMode,omitempty" xml:"SettingMode,omitempty"`
}

func (s CreateWuyingServerRequestModelConfigServerRunConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateWuyingServerRequestModelConfigServerRunConfig) GoString() string {
	return s.String()
}

func (s *CreateWuyingServerRequestModelConfigServerRunConfig) GetMaxModelLen() *int64 {
	return s.MaxModelLen
}

func (s *CreateWuyingServerRequestModelConfigServerRunConfig) GetMaxNumSeqs() *int32 {
	return s.MaxNumSeqs
}

func (s *CreateWuyingServerRequestModelConfigServerRunConfig) GetSettingMode() *string {
	return s.SettingMode
}

func (s *CreateWuyingServerRequestModelConfigServerRunConfig) SetMaxModelLen(v int64) *CreateWuyingServerRequestModelConfigServerRunConfig {
	s.MaxModelLen = &v
	return s
}

func (s *CreateWuyingServerRequestModelConfigServerRunConfig) SetMaxNumSeqs(v int32) *CreateWuyingServerRequestModelConfigServerRunConfig {
	s.MaxNumSeqs = &v
	return s
}

func (s *CreateWuyingServerRequestModelConfigServerRunConfig) SetSettingMode(v string) *CreateWuyingServerRequestModelConfigServerRunConfig {
	s.SettingMode = &v
	return s
}

func (s *CreateWuyingServerRequestModelConfigServerRunConfig) Validate() error {
	return dara.Validate(s)
}
