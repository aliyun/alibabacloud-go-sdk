// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunRCInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcuType(v string) *RunRCInstancesRequest
	GetAcuType() *string
	SetAmount(v int32) *RunRCInstancesRequest
	GetAmount() *int32
	SetAutoPay(v bool) *RunRCInstancesRequest
	GetAutoPay() *bool
	SetAutoRenew(v bool) *RunRCInstancesRequest
	GetAutoRenew() *bool
	SetAutoUseCoupon(v bool) *RunRCInstancesRequest
	GetAutoUseCoupon() *bool
	SetBusinessInfo(v string) *RunRCInstancesRequest
	GetBusinessInfo() *string
	SetClientToken(v string) *RunRCInstancesRequest
	GetClientToken() *string
	SetCreateAckEdgeParam(v *RunRCInstancesRequestCreateAckEdgeParam) *RunRCInstancesRequest
	GetCreateAckEdgeParam() *RunRCInstancesRequestCreateAckEdgeParam
	SetCreateExtraParam(v string) *RunRCInstancesRequest
	GetCreateExtraParam() *string
	SetCreateMode(v string) *RunRCInstancesRequest
	GetCreateMode() *string
	SetDataDisk(v []*RunRCInstancesRequestDataDisk) *RunRCInstancesRequest
	GetDataDisk() []*RunRCInstancesRequestDataDisk
	SetDeletionProtection(v bool) *RunRCInstancesRequest
	GetDeletionProtection() *bool
	SetDeploymentSetId(v string) *RunRCInstancesRequest
	GetDeploymentSetId() *string
	SetDescription(v string) *RunRCInstancesRequest
	GetDescription() *string
	SetDryRun(v bool) *RunRCInstancesRequest
	GetDryRun() *bool
	SetHostName(v string) *RunRCInstancesRequest
	GetHostName() *string
	SetImageId(v string) *RunRCInstancesRequest
	GetImageId() *string
	SetInstanceChargeType(v string) *RunRCInstancesRequest
	GetInstanceChargeType() *string
	SetInstanceName(v string) *RunRCInstancesRequest
	GetInstanceName() *string
	SetInstanceType(v string) *RunRCInstancesRequest
	GetInstanceType() *string
	SetInternetChargeType(v string) *RunRCInstancesRequest
	GetInternetChargeType() *string
	SetInternetMaxBandwidthOut(v int32) *RunRCInstancesRequest
	GetInternetMaxBandwidthOut() *int32
	SetIoOptimized(v string) *RunRCInstancesRequest
	GetIoOptimized() *string
	SetKeyPairName(v string) *RunRCInstancesRequest
	GetKeyPairName() *string
	SetNetworkOptions(v *RunRCInstancesRequestNetworkOptions) *RunRCInstancesRequest
	GetNetworkOptions() *RunRCInstancesRequestNetworkOptions
	SetPassword(v string) *RunRCInstancesRequest
	GetPassword() *string
	SetPasswordInherit(v bool) *RunRCInstancesRequest
	GetPasswordInherit() *bool
	SetPeriod(v int32) *RunRCInstancesRequest
	GetPeriod() *int32
	SetPeriodUnit(v string) *RunRCInstancesRequest
	GetPeriodUnit() *string
	SetPrivateIpAddress(v string) *RunRCInstancesRequest
	GetPrivateIpAddress() *string
	SetPromotionCode(v string) *RunRCInstancesRequest
	GetPromotionCode() *string
	SetRegionId(v string) *RunRCInstancesRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *RunRCInstancesRequest
	GetResourceGroupId() *string
	SetScheduledRule(v string) *RunRCInstancesRequest
	GetScheduledRule() *string
	SetSecurityEnhancementStrategy(v string) *RunRCInstancesRequest
	GetSecurityEnhancementStrategy() *string
	SetSecurityGroupId(v string) *RunRCInstancesRequest
	GetSecurityGroupId() *string
	SetSecurityGroupIds(v []*string) *RunRCInstancesRequest
	GetSecurityGroupIds() []*string
	SetSpotStrategy(v string) *RunRCInstancesRequest
	GetSpotStrategy() *string
	SetSupportCase(v string) *RunRCInstancesRequest
	GetSupportCase() *string
	SetSystemDisk(v *RunRCInstancesRequestSystemDisk) *RunRCInstancesRequest
	GetSystemDisk() *RunRCInstancesRequestSystemDisk
	SetTag(v []*RunRCInstancesRequestTag) *RunRCInstancesRequest
	GetTag() []*RunRCInstancesRequestTag
	SetUserData(v string) *RunRCInstancesRequest
	GetUserData() *string
	SetUserDataInBase64(v bool) *RunRCInstancesRequest
	GetUserDataInBase64() *bool
	SetVSwitchId(v string) *RunRCInstancesRequest
	GetVSwitchId() *string
	SetZoneId(v string) *RunRCInstancesRequest
	GetZoneId() *string
}

type RunRCInstancesRequest struct {
	// The ACU type.
	//
	// example:
	//
	// gn8is
	AcuType *string `json:"AcuType,omitempty" xml:"AcuType,omitempty"`
	// The number of RDS Custom instances to create. This parameter is applicable only when you create multiple RDS Custom instances at a time.
	//
	// Valid values: **1*	- to **30**. Default value: **1**.
	//
	// example:
	//
	// 1
	Amount *int32 `json:"Amount,omitempty" xml:"Amount,omitempty"`
	// Specifies whether to automatically pay for the order. Valid values:
	//
	// - **true*	- (default): Automatic payment. You must ensure that your account balance is sufficient.
	//
	// - **false**: The order is generated but no payment is deducted.
	//
	// > If the balance of your payment method is insufficient, you can set the AutoPay parameter to false. In this case, an unpaid order is generated, and you can log on to the ApsaraDB RDS console to complete the payment.
	//
	// example:
	//
	// true
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// Specifies whether to enable auto-renewal for the instance. Valid values:
	//
	// 	- **true*	- (default): Yes.
	//
	// 	- **false**: No.
	//
	// example:
	//
	// true
	AutoRenew *bool `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// Specifies whether to automatically use coupons. Valid values:
	//
	// 	- **true*	- (default): Yes.
	//
	// 	- **false**: No.
	//
	// > If you use a coupon and then downgrade the instance configuration, the amount deducted by the voucher will not be refunded.
	//
	// example:
	//
	// true
	AutoUseCoupon *bool `json:"AutoUseCoupon,omitempty" xml:"AutoUseCoupon,omitempty"`
	// The business information.
	//
	// example:
	//
	// {"rds_ai_app":"true"}
	BusinessInfo *string `json:"BusinessInfo,omitempty" xml:"BusinessInfo,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must ensure that the token is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// ETnLKlblzczshOTUbOCz****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The information about the ACK Edge cluster.
	CreateAckEdgeParam *RunRCInstancesRequestCreateAckEdgeParam `json:"CreateAckEdgeParam,omitempty" xml:"CreateAckEdgeParam,omitempty" type:"Struct"`
	// A reserved parameter. This parameter is not supported.
	//
	// example:
	//
	// None
	CreateExtraParam *string `json:"CreateExtraParam,omitempty" xml:"CreateExtraParam,omitempty"`
	// Specifies whether the instance is allowed to be added to an ACK cluster. When the parameter is set to **1**, the created instance can be added to an ACK cluster by calling the **AttachRCInstances*	- API operation, which enables efficient management of containerized applications.
	//
	// - **1**: Yes.
	//
	// - **0*	- (default): No.
	//
	// example:
	//
	// 0
	CreateMode *string `json:"CreateMode,omitempty" xml:"CreateMode,omitempty"`
	// The list of data cloud disks.
	DataDisk []*RunRCInstancesRequestDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
	// Specifies whether to enable release protection. Valid values:
	//
	// 	- **true**: Enabled.
	//
	// 	- **false*	- (default): Disabled.
	//
	// example:
	//
	// false
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The ID of the deployment set.
	//
	// example:
	//
	// ds-uf6670sipmph********
	DeploymentSetId *string `json:"DeploymentSetId,omitempty" xml:"DeploymentSetId,omitempty"`
	// The description of the instance. The description must be 2 to 256 characters in length and cannot start with http:// or https://.
	//
	// example:
	//
	// Instance_Description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to perform a dry run before creating the instance. Valid values:
	//
	// 	- **true**: Performs a dry run without creating the instance. The check items include the request parameters, request format, service limits, and available resources.
	//
	// 	- **false*	- (default): Sends a normal request and creates the instance directly after the request passes the check.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The hostname of the instance. The hostname must be 2 to 64 characters in length.
	//
	// - It can be separated into multiple segments by periods (.). Each segment can contain letters, digits, and hyphens (-).
	//
	// - It cannot start or end with a period (.) or a hyphen (-), and cannot contain consecutive periods (.) or hyphens (-).
	//
	// example:
	//
	// testHost1
	HostName *string `json:"HostName,omitempty" xml:"HostName,omitempty"`
	// The ID of the image used by the instance.
	//
	// example:
	//
	// image-dsvjzw2ii8n4******
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The billing method of the instance. Valid values:
	//
	// 	- **Prepaid**: Subscription.
	//
	// 	- **Postpaid**: Pay-as-you-go.
	//
	// example:
	//
	// Prepaid
	InstanceChargeType *string `json:"InstanceChargeType,omitempty" xml:"InstanceChargeType,omitempty"`
	// The name must be 2 to 128 characters in length. It must start with a letter or a Chinese character, and can contain letters, Chinese characters, digits, periods (.), underscores (_), colons (:), and hyphens (-). The default value is the instance ID. When you create multiple RDS Custom instances, you can specify sequential instance names in batches. The names can contain square brackets ([]) and commas (,). For more information, see [Create an RDS Custom instance](https://www.alibabacloud.com/help/en/rds/apsaradb-rds-for-mysql/create-an-rds-custom-instance#00481f9ba381u).
	//
	// example:
	//
	// rc-node-[99,1]-rchost
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The instance type. For more information about the instance types supported by RDS Custom instances, see [RDS Custom instance types](https://help.aliyun.com/document_detail/2844823.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// mysql.i8.large.2cm
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// A reserved parameter. This parameter is not supported.
	//
	// example:
	//
	// null
	InternetChargeType *string `json:"InternetChargeType,omitempty" xml:"InternetChargeType,omitempty"`
	// The maximum outbound public bandwidth for Custom for SQL Server. Unit: Mbit/s.
	//
	// Valid values: 0 to 1024. Default value: 0.
	//
	// example:
	//
	// 0
	InternetMaxBandwidthOut *int32 `json:"InternetMaxBandwidthOut,omitempty" xml:"InternetMaxBandwidthOut,omitempty"`
	// A reserved parameter. This parameter is not supported.
	//
	// example:
	//
	// null
	IoOptimized *string `json:"IoOptimized,omitempty" xml:"IoOptimized,omitempty"`
	// The name of the key pair. Only a single name is supported.
	//
	// example:
	//
	// dell5502
	KeyPairName *string `json:"KeyPairName,omitempty" xml:"KeyPairName,omitempty"`
	// The network-related properties.
	NetworkOptions *RunRCInstancesRequestNetworkOptions `json:"NetworkOptions,omitempty" xml:"NetworkOptions,omitempty" type:"Struct"`
	// The password of the instance account. The password must be 8 to 30 characters in length and must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. Special characters include: `()~!@#$%^&*-_+=|{}[]:;\"<>,.?/`.
	//
	// example:
	//
	// TestRDS123!
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// Specifies whether to use the password preset in the image. If you specify this parameter, you must leave the Password parameter empty and ensure that the image has a preset password. Default value: false.
	PasswordInherit *bool `json:"PasswordInherit,omitempty" xml:"PasswordInherit,omitempty"`
	// The subscription duration of the instance. Default value: **1**.
	//
	// example:
	//
	// 1
	Period *int32 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The time unit of the billing duration for the subscription billing method. Valid values:
	//
	// - **Year**: Year.
	//
	// - **Month*	- (default): Month.
	//
	// example:
	//
	// Month
	PeriodUnit *string `json:"PeriodUnit,omitempty" xml:"PeriodUnit,omitempty"`
	// The private IP address of the instance. When you specify a private IP address for a VPC-connected ECS instance, the IP address must be selected from the idle CIDR block of the vSwitch specified by VSwitchId.
	//
	// example:
	//
	// `10.1.**.**`
	PrivateIpAddress *string `json:"PrivateIpAddress,omitempty" xml:"PrivateIpAddress,omitempty"`
	// The coupon code.
	//
	// example:
	//
	// 72329885****
	PromotionCode *string `json:"PromotionCode,omitempty" xml:"PromotionCode,omitempty"`
	// The region ID. You can call the DescribeRegions operation to query the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmy****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The scheduled scaling rule.
	//
	// example:
	//
	// {"rule":[{"beginTime":"09:00","endTime":"17:00","acu":4}]}
	ScheduledRule *string `json:"ScheduledRule,omitempty" xml:"ScheduledRule,omitempty"`
	// A reserved parameter. This parameter is not supported.
	//
	// example:
	//
	// null
	SecurityEnhancementStrategy *string `json:"SecurityEnhancementStrategy,omitempty" xml:"SecurityEnhancementStrategy,omitempty"`
	// The ID of the security group to which the instance belongs. Instances in the same security group can access each other. The maximum number of instances that a security group can contain depends on the security group type. For more information, see the "Security groups" section in [Limits](https://help.aliyun.com/document_detail/25412.html).
	//
	// > The SecurityGroupId parameter determines the network type of the instance. For example, if the network type of the specified security group is VPC, the instance is a VPC-connected instance, and you must also specify the VSwitchId parameter.
	//
	// example:
	//
	// sg-uf6av412xaxixu******
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The security groups to which the instance is added. You can add the instance to up to 10 security groups.
	//
	// Note: You cannot specify both SecurityGroupId and SecurityGroupIds.N at the same time.
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitempty" xml:"SecurityGroupIds,omitempty" type:"Repeated"`
	// The bidding policy for the pay-as-you-go instance. This parameter takes effect only when the **InstanceChargeType*	- parameter is set to **PostPaid**. Valid values:
	//
	// - **NoSpot**: Regular pay-as-you-go instance.
	//
	// - **SpotAsPriceGo**: The system automatically places a bid based on the current market price.
	//
	// Default value: **NoSpot**.
	//
	// example:
	//
	// NoSpot
	SpotStrategy *string `json:"SpotStrategy,omitempty" xml:"SpotStrategy,omitempty"`
	// The form of RDS Custom. Valid values:
	//
	// - **eni**: Dual ENI.
	//
	// - **edge**: Edge node pool.
	//
	// - **share**: VPC.
	//
	// example:
	//
	// share
	SupportCase *string `json:"SupportCase,omitempty" xml:"SupportCase,omitempty"`
	// The system cloud disk configurations.
	SystemDisk *RunRCInstancesRequestSystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty" type:"Struct"`
	// The list of tags.
	Tag []*RunRCInstancesRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The instance user data. The raw data can be up to 32 KB in size.
	//
	// Do not pass confidential information such as passwords and private keys in plaintext. If you must pass such information, encrypt the information, encode the characters in Base64, and then pass it. Perform decryption inside the instance before use. The following example shows how to transform a script to a Base64 string:
	//
	// ```
	//
	// echo -n \"#!/bin/sh
	//
	// echo "Hello World"\" | base64 -w 0
	//
	// ```
	//
	// example:
	//
	// IyEvYmluL3NoCmVjaG8gIkhlbGxvIFdvcmxkLiBUaGUgdGltZSBpcyBub3cgJChkYXRlIC1SKSIhIHwgdGVlIC9yb290L3VzZXJkYXRhX3Rlc3QudHh0
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// Specifies whether the user data is encoded in Base64.
	//
	// - **true**: Yes.
	//
	// - **false*	- (default): No.
	//
	// example:
	//
	// true
	UserDataInBase64 *bool `json:"UserDataInBase64,omitempty" xml:"UserDataInBase64,omitempty"`
	// The ID of the vSwitch to which the target instance belongs. If you create a VPC-connected RDS Custom instance, you must specify the vSwitch ID, and the security group and the vSwitch must belong to the same VPC.
	//
	// > If you configure the VSwitchId parameter, the ZoneId parameter must be set to the zone where the vSwitch resides. You can also leave the ZoneId parameter empty, and the system automatically selects the zone where the specified vSwitch resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-2vcd61ngm890sk****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone ID of the instance. You can call the DescribeZones operation to query the zone list.
	//
	// > If you specify the VSwitchId parameter, the ZoneId parameter must be set to the zone where the vSwitch resides. You can also leave the ZoneId parameter empty, and the system automatically selects the zone where the specified vSwitch resides.
	//
	// example:
	//
	// cn-beijing-f
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s RunRCInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s RunRCInstancesRequest) GoString() string {
	return s.String()
}

func (s *RunRCInstancesRequest) GetAcuType() *string {
	return s.AcuType
}

func (s *RunRCInstancesRequest) GetAmount() *int32 {
	return s.Amount
}

func (s *RunRCInstancesRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *RunRCInstancesRequest) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *RunRCInstancesRequest) GetAutoUseCoupon() *bool {
	return s.AutoUseCoupon
}

func (s *RunRCInstancesRequest) GetBusinessInfo() *string {
	return s.BusinessInfo
}

func (s *RunRCInstancesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RunRCInstancesRequest) GetCreateAckEdgeParam() *RunRCInstancesRequestCreateAckEdgeParam {
	return s.CreateAckEdgeParam
}

func (s *RunRCInstancesRequest) GetCreateExtraParam() *string {
	return s.CreateExtraParam
}

func (s *RunRCInstancesRequest) GetCreateMode() *string {
	return s.CreateMode
}

func (s *RunRCInstancesRequest) GetDataDisk() []*RunRCInstancesRequestDataDisk {
	return s.DataDisk
}

func (s *RunRCInstancesRequest) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *RunRCInstancesRequest) GetDeploymentSetId() *string {
	return s.DeploymentSetId
}

func (s *RunRCInstancesRequest) GetDescription() *string {
	return s.Description
}

func (s *RunRCInstancesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *RunRCInstancesRequest) GetHostName() *string {
	return s.HostName
}

func (s *RunRCInstancesRequest) GetImageId() *string {
	return s.ImageId
}

func (s *RunRCInstancesRequest) GetInstanceChargeType() *string {
	return s.InstanceChargeType
}

func (s *RunRCInstancesRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *RunRCInstancesRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *RunRCInstancesRequest) GetInternetChargeType() *string {
	return s.InternetChargeType
}

func (s *RunRCInstancesRequest) GetInternetMaxBandwidthOut() *int32 {
	return s.InternetMaxBandwidthOut
}

func (s *RunRCInstancesRequest) GetIoOptimized() *string {
	return s.IoOptimized
}

func (s *RunRCInstancesRequest) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *RunRCInstancesRequest) GetNetworkOptions() *RunRCInstancesRequestNetworkOptions {
	return s.NetworkOptions
}

func (s *RunRCInstancesRequest) GetPassword() *string {
	return s.Password
}

func (s *RunRCInstancesRequest) GetPasswordInherit() *bool {
	return s.PasswordInherit
}

func (s *RunRCInstancesRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *RunRCInstancesRequest) GetPeriodUnit() *string {
	return s.PeriodUnit
}

func (s *RunRCInstancesRequest) GetPrivateIpAddress() *string {
	return s.PrivateIpAddress
}

func (s *RunRCInstancesRequest) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *RunRCInstancesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RunRCInstancesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *RunRCInstancesRequest) GetScheduledRule() *string {
	return s.ScheduledRule
}

func (s *RunRCInstancesRequest) GetSecurityEnhancementStrategy() *string {
	return s.SecurityEnhancementStrategy
}

func (s *RunRCInstancesRequest) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *RunRCInstancesRequest) GetSecurityGroupIds() []*string {
	return s.SecurityGroupIds
}

func (s *RunRCInstancesRequest) GetSpotStrategy() *string {
	return s.SpotStrategy
}

func (s *RunRCInstancesRequest) GetSupportCase() *string {
	return s.SupportCase
}

func (s *RunRCInstancesRequest) GetSystemDisk() *RunRCInstancesRequestSystemDisk {
	return s.SystemDisk
}

func (s *RunRCInstancesRequest) GetTag() []*RunRCInstancesRequestTag {
	return s.Tag
}

func (s *RunRCInstancesRequest) GetUserData() *string {
	return s.UserData
}

func (s *RunRCInstancesRequest) GetUserDataInBase64() *bool {
	return s.UserDataInBase64
}

func (s *RunRCInstancesRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *RunRCInstancesRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *RunRCInstancesRequest) SetAcuType(v string) *RunRCInstancesRequest {
	s.AcuType = &v
	return s
}

func (s *RunRCInstancesRequest) SetAmount(v int32) *RunRCInstancesRequest {
	s.Amount = &v
	return s
}

func (s *RunRCInstancesRequest) SetAutoPay(v bool) *RunRCInstancesRequest {
	s.AutoPay = &v
	return s
}

func (s *RunRCInstancesRequest) SetAutoRenew(v bool) *RunRCInstancesRequest {
	s.AutoRenew = &v
	return s
}

func (s *RunRCInstancesRequest) SetAutoUseCoupon(v bool) *RunRCInstancesRequest {
	s.AutoUseCoupon = &v
	return s
}

func (s *RunRCInstancesRequest) SetBusinessInfo(v string) *RunRCInstancesRequest {
	s.BusinessInfo = &v
	return s
}

func (s *RunRCInstancesRequest) SetClientToken(v string) *RunRCInstancesRequest {
	s.ClientToken = &v
	return s
}

func (s *RunRCInstancesRequest) SetCreateAckEdgeParam(v *RunRCInstancesRequestCreateAckEdgeParam) *RunRCInstancesRequest {
	s.CreateAckEdgeParam = v
	return s
}

func (s *RunRCInstancesRequest) SetCreateExtraParam(v string) *RunRCInstancesRequest {
	s.CreateExtraParam = &v
	return s
}

func (s *RunRCInstancesRequest) SetCreateMode(v string) *RunRCInstancesRequest {
	s.CreateMode = &v
	return s
}

func (s *RunRCInstancesRequest) SetDataDisk(v []*RunRCInstancesRequestDataDisk) *RunRCInstancesRequest {
	s.DataDisk = v
	return s
}

func (s *RunRCInstancesRequest) SetDeletionProtection(v bool) *RunRCInstancesRequest {
	s.DeletionProtection = &v
	return s
}

func (s *RunRCInstancesRequest) SetDeploymentSetId(v string) *RunRCInstancesRequest {
	s.DeploymentSetId = &v
	return s
}

func (s *RunRCInstancesRequest) SetDescription(v string) *RunRCInstancesRequest {
	s.Description = &v
	return s
}

func (s *RunRCInstancesRequest) SetDryRun(v bool) *RunRCInstancesRequest {
	s.DryRun = &v
	return s
}

func (s *RunRCInstancesRequest) SetHostName(v string) *RunRCInstancesRequest {
	s.HostName = &v
	return s
}

func (s *RunRCInstancesRequest) SetImageId(v string) *RunRCInstancesRequest {
	s.ImageId = &v
	return s
}

func (s *RunRCInstancesRequest) SetInstanceChargeType(v string) *RunRCInstancesRequest {
	s.InstanceChargeType = &v
	return s
}

func (s *RunRCInstancesRequest) SetInstanceName(v string) *RunRCInstancesRequest {
	s.InstanceName = &v
	return s
}

func (s *RunRCInstancesRequest) SetInstanceType(v string) *RunRCInstancesRequest {
	s.InstanceType = &v
	return s
}

func (s *RunRCInstancesRequest) SetInternetChargeType(v string) *RunRCInstancesRequest {
	s.InternetChargeType = &v
	return s
}

func (s *RunRCInstancesRequest) SetInternetMaxBandwidthOut(v int32) *RunRCInstancesRequest {
	s.InternetMaxBandwidthOut = &v
	return s
}

func (s *RunRCInstancesRequest) SetIoOptimized(v string) *RunRCInstancesRequest {
	s.IoOptimized = &v
	return s
}

func (s *RunRCInstancesRequest) SetKeyPairName(v string) *RunRCInstancesRequest {
	s.KeyPairName = &v
	return s
}

func (s *RunRCInstancesRequest) SetNetworkOptions(v *RunRCInstancesRequestNetworkOptions) *RunRCInstancesRequest {
	s.NetworkOptions = v
	return s
}

func (s *RunRCInstancesRequest) SetPassword(v string) *RunRCInstancesRequest {
	s.Password = &v
	return s
}

func (s *RunRCInstancesRequest) SetPasswordInherit(v bool) *RunRCInstancesRequest {
	s.PasswordInherit = &v
	return s
}

func (s *RunRCInstancesRequest) SetPeriod(v int32) *RunRCInstancesRequest {
	s.Period = &v
	return s
}

func (s *RunRCInstancesRequest) SetPeriodUnit(v string) *RunRCInstancesRequest {
	s.PeriodUnit = &v
	return s
}

func (s *RunRCInstancesRequest) SetPrivateIpAddress(v string) *RunRCInstancesRequest {
	s.PrivateIpAddress = &v
	return s
}

func (s *RunRCInstancesRequest) SetPromotionCode(v string) *RunRCInstancesRequest {
	s.PromotionCode = &v
	return s
}

func (s *RunRCInstancesRequest) SetRegionId(v string) *RunRCInstancesRequest {
	s.RegionId = &v
	return s
}

func (s *RunRCInstancesRequest) SetResourceGroupId(v string) *RunRCInstancesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *RunRCInstancesRequest) SetScheduledRule(v string) *RunRCInstancesRequest {
	s.ScheduledRule = &v
	return s
}

func (s *RunRCInstancesRequest) SetSecurityEnhancementStrategy(v string) *RunRCInstancesRequest {
	s.SecurityEnhancementStrategy = &v
	return s
}

func (s *RunRCInstancesRequest) SetSecurityGroupId(v string) *RunRCInstancesRequest {
	s.SecurityGroupId = &v
	return s
}

func (s *RunRCInstancesRequest) SetSecurityGroupIds(v []*string) *RunRCInstancesRequest {
	s.SecurityGroupIds = v
	return s
}

func (s *RunRCInstancesRequest) SetSpotStrategy(v string) *RunRCInstancesRequest {
	s.SpotStrategy = &v
	return s
}

func (s *RunRCInstancesRequest) SetSupportCase(v string) *RunRCInstancesRequest {
	s.SupportCase = &v
	return s
}

func (s *RunRCInstancesRequest) SetSystemDisk(v *RunRCInstancesRequestSystemDisk) *RunRCInstancesRequest {
	s.SystemDisk = v
	return s
}

func (s *RunRCInstancesRequest) SetTag(v []*RunRCInstancesRequestTag) *RunRCInstancesRequest {
	s.Tag = v
	return s
}

func (s *RunRCInstancesRequest) SetUserData(v string) *RunRCInstancesRequest {
	s.UserData = &v
	return s
}

func (s *RunRCInstancesRequest) SetUserDataInBase64(v bool) *RunRCInstancesRequest {
	s.UserDataInBase64 = &v
	return s
}

func (s *RunRCInstancesRequest) SetVSwitchId(v string) *RunRCInstancesRequest {
	s.VSwitchId = &v
	return s
}

func (s *RunRCInstancesRequest) SetZoneId(v string) *RunRCInstancesRequest {
	s.ZoneId = &v
	return s
}

func (s *RunRCInstancesRequest) Validate() error {
	if s.CreateAckEdgeParam != nil {
		if err := s.CreateAckEdgeParam.Validate(); err != nil {
			return err
		}
	}
	if s.DataDisk != nil {
		for _, item := range s.DataDisk {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NetworkOptions != nil {
		if err := s.NetworkOptions.Validate(); err != nil {
			return err
		}
	}
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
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

type RunRCInstancesRequestCreateAckEdgeParam struct {
	// The ID of the destination ACK Edge cluster.
	//
	// example:
	//
	// c463aaa89e2b84cacacfbf23c4867****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the destination edge node pool in the ACK Edge cluster.
	//
	// example:
	//
	// np47e018268fb34e2289ff4c4d22b5****
	NodePoolId *string `json:"NodePoolId,omitempty" xml:"NodePoolId,omitempty"`
}

func (s RunRCInstancesRequestCreateAckEdgeParam) String() string {
	return dara.Prettify(s)
}

func (s RunRCInstancesRequestCreateAckEdgeParam) GoString() string {
	return s.String()
}

func (s *RunRCInstancesRequestCreateAckEdgeParam) GetClusterId() *string {
	return s.ClusterId
}

func (s *RunRCInstancesRequestCreateAckEdgeParam) GetNodePoolId() *string {
	return s.NodePoolId
}

func (s *RunRCInstancesRequestCreateAckEdgeParam) SetClusterId(v string) *RunRCInstancesRequestCreateAckEdgeParam {
	s.ClusterId = &v
	return s
}

func (s *RunRCInstancesRequestCreateAckEdgeParam) SetNodePoolId(v string) *RunRCInstancesRequestCreateAckEdgeParam {
	s.NodePoolId = &v
	return s
}

func (s *RunRCInstancesRequestCreateAckEdgeParam) Validate() error {
	return dara.Validate(s)
}

type RunRCInstancesRequestDataDisk struct {
	// The category of the data cloud disk. Valid values:
	//
	// - **cloud_efficiency**: Ultra disk.
	//
	// - **cloud_ssd**: standard SSD.
	//
	// - **cloud_essd*	- (default): ESSD.
	//
	// - **cloud_auto**: premium performance disk.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// A reserved parameter. This parameter is not supported.
	//
	// example:
	//
	// null
	DeleteWithInstance *bool `json:"DeleteWithInstance,omitempty" xml:"DeleteWithInstance,omitempty"`
	// The mount point of the data cloud disk.
	//
	// > This parameter is applicable only to full image scenarios. You can set this parameter to the mount point of the data cloud disk in the full image, and modify the corresponding **DataDisk.Size*	- and **DataDisk.Category*	- parameters to change the category and size of the data cloud disk in the full image.
	//
	// example:
	//
	// /dev/xvdb
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// Specifies whether to encrypt the cloud disk. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false*	- (default): No.
	//
	// example:
	//
	// false
	Encrypted *string `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The performance level of the data cloud disk when it is an Enhanced SSD (ESSD). For more information about the performance differences among Enhanced SSDs (ESSDs), see [Enhanced SSDs (ESSDs)](https://help.aliyun.com/document_detail/2859916.html). Valid values:
	//
	// - **PL0**
	//
	// - **PL1*	- (default)
	//
	// - **PL2**
	//
	// - **PL3**
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// Snapshot size of the data cloud disk. Unit: GiB. Valid values:
	//
	// - cloud_efficiency: 20 to 32,768.
	//
	// - cloud_ssd: 20 to 32,768.
	//
	// - cloud_auto: 1 to 65,536.
	//
	// - cloud_essd: The valid values vary based on the value of **DataDisk.PerformanceLevel**.
	//
	//   - PL0: 1 to 65,536.
	//
	//   - PL1: 20 to 65,536.
	//
	//   - PL2: 461 to 65,536.
	//
	//   - PL3: 1,261 to 65,536.
	//
	// If you specify the **DataDisk.SnapshotId*	- parameter and snapshot size of the snapshot specified by this parameter is larger than the value of **DataDisk.Size**, the created cloud disk has the same size as the snapshot. If snapshot size of the snapshot is smaller than the value of **DataDisk.Size**, the created cloud disk has snapshot size specified by **DataDisk.Size**.
	//
	// example:
	//
	// 20
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The ID of the snapshot used to create the data cloud disk.
	//
	// - If snapshot size of the snapshot specified by **DataDisk.SnapshotId*	- is larger than the value of **DataDisk.Size**, the created cloud disk has the same size as the snapshot. If snapshot size of the snapshot is smaller than the value of **DataDisk.Size**, the created cloud disk has snapshot size specified by **DataDisk.Size**.
	//
	// - You cannot use a snapshot to create an elastic ephemeral disk.
	//
	// - Snapshots created on or before July 15, 2013 cannot be used to create cloud disks.
	//
	// example:
	//
	// s-bp17441ohwka0yuh****
	SnapshotId *string `json:"SnapshotId,omitempty" xml:"SnapshotId,omitempty"`
}

func (s RunRCInstancesRequestDataDisk) String() string {
	return dara.Prettify(s)
}

func (s RunRCInstancesRequestDataDisk) GoString() string {
	return s.String()
}

func (s *RunRCInstancesRequestDataDisk) GetCategory() *string {
	return s.Category
}

func (s *RunRCInstancesRequestDataDisk) GetDeleteWithInstance() *bool {
	return s.DeleteWithInstance
}

func (s *RunRCInstancesRequestDataDisk) GetDevice() *string {
	return s.Device
}

func (s *RunRCInstancesRequestDataDisk) GetEncrypted() *string {
	return s.Encrypted
}

func (s *RunRCInstancesRequestDataDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *RunRCInstancesRequestDataDisk) GetSize() *int32 {
	return s.Size
}

func (s *RunRCInstancesRequestDataDisk) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *RunRCInstancesRequestDataDisk) SetCategory(v string) *RunRCInstancesRequestDataDisk {
	s.Category = &v
	return s
}

func (s *RunRCInstancesRequestDataDisk) SetDeleteWithInstance(v bool) *RunRCInstancesRequestDataDisk {
	s.DeleteWithInstance = &v
	return s
}

func (s *RunRCInstancesRequestDataDisk) SetDevice(v string) *RunRCInstancesRequestDataDisk {
	s.Device = &v
	return s
}

func (s *RunRCInstancesRequestDataDisk) SetEncrypted(v string) *RunRCInstancesRequestDataDisk {
	s.Encrypted = &v
	return s
}

func (s *RunRCInstancesRequestDataDisk) SetPerformanceLevel(v string) *RunRCInstancesRequestDataDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *RunRCInstancesRequestDataDisk) SetSize(v int32) *RunRCInstancesRequestDataDisk {
	s.Size = &v
	return s
}

func (s *RunRCInstancesRequestDataDisk) SetSnapshotId(v string) *RunRCInstancesRequestDataDisk {
	s.SnapshotId = &v
	return s
}

func (s *RunRCInstancesRequestDataDisk) Validate() error {
	return dara.Validate(s)
}

type RunRCInstancesRequestNetworkOptions struct {
	// Specifies whether to enable the Jumbo Frame feature for the instance. Valid values:
	//
	// false: Disables the Jumbo Frame feature. The maximum transmission unit (MTU) of all ENIs (including the primary ENI and secondary ENIs) on the instance is set to 1500.
	//
	// true: Enables the Jumbo Frame feature. The MTU of all ENIs (including the primary ENI and secondary ENIs) on the instance is set to 8500.
	//
	// Default value: false.
	//
	// Note
	//
	// Only specific instance types of the eighth generation and later support the Jumbo Frame feature. For more information, see ECS instance MTU.
	EnableJumboFrame *bool `json:"EnableJumboFrame,omitempty" xml:"EnableJumboFrame,omitempty"`
}

func (s RunRCInstancesRequestNetworkOptions) String() string {
	return dara.Prettify(s)
}

func (s RunRCInstancesRequestNetworkOptions) GoString() string {
	return s.String()
}

func (s *RunRCInstancesRequestNetworkOptions) GetEnableJumboFrame() *bool {
	return s.EnableJumboFrame
}

func (s *RunRCInstancesRequestNetworkOptions) SetEnableJumboFrame(v bool) *RunRCInstancesRequestNetworkOptions {
	s.EnableJumboFrame = &v
	return s
}

func (s *RunRCInstancesRequestNetworkOptions) Validate() error {
	return dara.Validate(s)
}

type RunRCInstancesRequestSystemDisk struct {
	// The category of the system cloud disk. Valid values:
	//
	// - **cloud_efficiency**: Ultra disk.
	//
	// - **cloud_ssd**: standard SSD.
	//
	// - **cloud_essd*	- (default): ESSD.
	//
	// - **cloud_auto**: premium performance disk.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The performance level of the system cloud disk when it is an Enhanced SSD (ESSD). For more information about the performance differences among Enhanced SSDs (ESSDs), see [Enhanced SSDs (ESSDs)](https://help.aliyun.com/document_detail/2859916.html). Valid values:
	//
	// - **PL0**
	//
	// - **PL1*	- (default)
	//
	// - **PL2**
	//
	// - **PL3**
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the system cloud disk. Unit: GiB. The value must be greater than or equal to the size of the image specified by the **ImageId*	- parameter. Valid values:
	//
	// - **cloud_efficiency**: 20 to 2048.
	//
	// - **cloud_ssd**: 20 to 2048.
	//
	// - **cloud_auto**: 1 to 2048.
	//
	// - **cloud_essd**: The valid values vary based on the value of **SystemDisk.PerformanceLevel**.
	//
	//   - PL0: 1 to 2048.
	//
	//   - PL1: 20 to 2048.
	//
	//   - PL2: 461 to 2048.
	//
	//   - PL3: 1,261 to 2048.
	//
	// example:
	//
	// 20
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s RunRCInstancesRequestSystemDisk) String() string {
	return dara.Prettify(s)
}

func (s RunRCInstancesRequestSystemDisk) GoString() string {
	return s.String()
}

func (s *RunRCInstancesRequestSystemDisk) GetCategory() *string {
	return s.Category
}

func (s *RunRCInstancesRequestSystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *RunRCInstancesRequestSystemDisk) GetSize() *int32 {
	return s.Size
}

func (s *RunRCInstancesRequestSystemDisk) SetCategory(v string) *RunRCInstancesRequestSystemDisk {
	s.Category = &v
	return s
}

func (s *RunRCInstancesRequestSystemDisk) SetPerformanceLevel(v string) *RunRCInstancesRequestSystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *RunRCInstancesRequestSystemDisk) SetSize(v int32) *RunRCInstancesRequestSystemDisk {
	s.Size = &v
	return s
}

func (s *RunRCInstancesRequestSystemDisk) Validate() error {
	return dara.Validate(s)
}

type RunRCInstancesRequestTag struct {
	// The tag key. You can create up to N tag keys at a time. Valid values of N: **1*	- to **20**. Empty strings are not allowed.
	//
	// example:
	//
	// Testkey1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value that corresponds to the tag key. You can create up to N tag values at a time. Valid values of N: **1*	- to **20**. Empty strings are allowed.
	//
	// example:
	//
	// Testvalue1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s RunRCInstancesRequestTag) String() string {
	return dara.Prettify(s)
}

func (s RunRCInstancesRequestTag) GoString() string {
	return s.String()
}

func (s *RunRCInstancesRequestTag) GetKey() *string {
	return s.Key
}

func (s *RunRCInstancesRequestTag) GetValue() *string {
	return s.Value
}

func (s *RunRCInstancesRequestTag) SetKey(v string) *RunRCInstancesRequestTag {
	s.Key = &v
	return s
}

func (s *RunRCInstancesRequestTag) SetValue(v string) *RunRCInstancesRequestTag {
	s.Value = &v
	return s
}

func (s *RunRCInstancesRequestTag) Validate() error {
	return dara.Validate(s)
}
