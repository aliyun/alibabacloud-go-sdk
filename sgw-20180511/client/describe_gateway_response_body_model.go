// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActivatedTime(v int64) *DescribeGatewayResponseBody
	GetActivatedTime() *int64
	SetBuyURL(v string) *DescribeGatewayResponseBody
	GetBuyURL() *string
	SetCapacity(v int32) *DescribeGatewayResponseBody
	GetCapacity() *int32
	SetCategory(v string) *DescribeGatewayResponseBody
	GetCategory() *string
	SetCode(v string) *DescribeGatewayResponseBody
	GetCode() *string
	SetCommonBuyInstanceId(v string) *DescribeGatewayResponseBody
	GetCommonBuyInstanceId() *string
	SetCreatedTime(v int64) *DescribeGatewayResponseBody
	GetCreatedTime() *int64
	SetDataLoadInterval(v int32) *DescribeGatewayResponseBody
	GetDataLoadInterval() *int32
	SetDataLoadType(v string) *DescribeGatewayResponseBody
	GetDataLoadType() *string
	SetDescription(v string) *DescribeGatewayResponseBody
	GetDescription() *string
	SetEcsInstanceId(v string) *DescribeGatewayResponseBody
	GetEcsInstanceId() *string
	SetElasticGateway(v bool) *DescribeGatewayResponseBody
	GetElasticGateway() *bool
	SetElasticNodes(v *DescribeGatewayResponseBodyElasticNodes) *DescribeGatewayResponseBody
	GetElasticNodes() *DescribeGatewayResponseBodyElasticNodes
	SetExpireStatus(v int32) *DescribeGatewayResponseBody
	GetExpireStatus() *int32
	SetExpiredTime(v int64) *DescribeGatewayResponseBody
	GetExpiredTime() *int64
	SetGatewayClass(v string) *DescribeGatewayResponseBody
	GetGatewayClass() *string
	SetGatewayId(v string) *DescribeGatewayResponseBody
	GetGatewayId() *string
	SetGatewayRegionId(v string) *DescribeGatewayResponseBody
	GetGatewayRegionId() *string
	SetGatewayType(v string) *DescribeGatewayResponseBody
	GetGatewayType() *string
	SetGatewayVersion(v string) *DescribeGatewayResponseBody
	GetGatewayVersion() *string
	SetHighAvailability(v bool) *DescribeGatewayResponseBody
	GetHighAvailability() *bool
	SetInnerIp(v string) *DescribeGatewayResponseBody
	GetInnerIp() *string
	SetInnerIpv6Ip(v string) *DescribeGatewayResponseBody
	GetInnerIpv6Ip() *string
	SetIp(v string) *DescribeGatewayResponseBody
	GetIp() *string
	SetIsPostPaid(v bool) *DescribeGatewayResponseBody
	GetIsPostPaid() *bool
	SetIsReleaseAfterExpiration(v bool) *DescribeGatewayResponseBody
	GetIsReleaseAfterExpiration() *bool
	SetLastErrorKey(v string) *DescribeGatewayResponseBody
	GetLastErrorKey() *string
	SetLocation(v string) *DescribeGatewayResponseBody
	GetLocation() *string
	SetMaxThroughput(v int32) *DescribeGatewayResponseBody
	GetMaxThroughput() *int32
	SetMessage(v string) *DescribeGatewayResponseBody
	GetMessage() *string
	SetName(v string) *DescribeGatewayResponseBody
	GetName() *string
	SetPublicNetworkBandwidth(v int32) *DescribeGatewayResponseBody
	GetPublicNetworkBandwidth() *int32
	SetRenewURL(v string) *DescribeGatewayResponseBody
	GetRenewURL() *string
	SetRequestId(v string) *DescribeGatewayResponseBody
	GetRequestId() *string
	SetSecondaryVSwitchId(v string) *DescribeGatewayResponseBody
	GetSecondaryVSwitchId() *string
	SetStatus(v string) *DescribeGatewayResponseBody
	GetStatus() *string
	SetStorageBundleId(v string) *DescribeGatewayResponseBody
	GetStorageBundleId() *string
	SetSuccess(v bool) *DescribeGatewayResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DescribeGatewayResponseBody
	GetTaskId() *string
	SetType(v string) *DescribeGatewayResponseBody
	GetType() *string
	SetUntrustedEnvInstanceType(v string) *DescribeGatewayResponseBody
	GetUntrustedEnvInstanceType() *string
	SetUntrustedEnvOssEndpoint(v string) *DescribeGatewayResponseBody
	GetUntrustedEnvOssEndpoint() *string
	SetVSwitchId(v string) *DescribeGatewayResponseBody
	GetVSwitchId() *string
	SetVpcId(v string) *DescribeGatewayResponseBody
	GetVpcId() *string
}

type DescribeGatewayResponseBody struct {
	// The time when the gateway was activated. The timestamp is in seconds.
	//
	// example:
	//
	// 1578986214
	ActivatedTime *int64 `json:"ActivatedTime,omitempty" xml:"ActivatedTime,omitempty"`
	// The purchase and payment URL for the subscription gateway when the payment is incomplete.
	//
	// example:
	//
	// https://expense.console.aliyun.com/?returnExpense=true#/order/list/
	BuyURL *string `json:"BuyURL,omitempty" xml:"BuyURL,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// 500
	Capacity *int32 `json:"Capacity,omitempty" xml:"Capacity,omitempty"`
	// The category of the gateway. Default value: `Aliyun`.
	//
	// example:
	//
	// Aliyun
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The instance ID of the subscription gateway in the sales system.
	//
	// example:
	//
	// gw-000fhosecoziy6ri****
	CommonBuyInstanceId *string `json:"CommonBuyInstanceId,omitempty" xml:"CommonBuyInstanceId,omitempty"`
	// The time when the gateway was created. The timestamp is in seconds.
	//
	// example:
	//
	// 1532099461
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// 120
	DataLoadInterval *int32 `json:"DataLoadInterval,omitempty" xml:"DataLoadInterval,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// Deprecated
	DataLoadType *string `json:"DataLoadType,omitempty" xml:"DataLoadType,omitempty"`
	// The description of the gateway.
	//
	// example:
	//
	// For testing
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ECS instance ID.
	//
	// example:
	//
	// i-uf62406gy5vyao4y8***
	EcsInstanceId *string `json:"EcsInstanceId,omitempty" xml:"EcsInstanceId,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// false
	ElasticGateway *bool                                    `json:"ElasticGateway,omitempty" xml:"ElasticGateway,omitempty"`
	ElasticNodes   *DescribeGatewayResponseBodyElasticNodes `json:"ElasticNodes,omitempty" xml:"ElasticNodes,omitempty" type:"Struct"`
	// The expiration status of the subscription gateway. Valid values:
	//
	// - 0: normal
	//
	// - 1: expiring
	//
	//
	//
	// - 2: expired
	//
	// example:
	//
	// 0
	ExpireStatus *int32 `json:"ExpireStatus,omitempty" xml:"ExpireStatus,omitempty"`
	// The expiration time of the subscription gateway. The timestamp is in milliseconds.
	//
	// example:
	//
	// 1532530021
	ExpiredTime *int64 `json:"ExpiredTime,omitempty" xml:"ExpiredTime,omitempty"`
	// The specifications of the gateway. This parameter is returned only if the gateway is a cloud gateway. Valid values:
	//
	// - Basic: basic
	//
	// - Standard: standard
	//
	// - Enhanced: enhanced
	//
	// - Advanced: advanced
	//
	// example:
	//
	// Basic
	GatewayClass *string `json:"GatewayClass,omitempty" xml:"GatewayClass,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// gw-0000ewknguw5o96vn***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The region of the gateway.
	//
	// example:
	//
	// cn-hangzhou
	GatewayRegionId *string `json:"GatewayRegionId,omitempty" xml:"GatewayRegionId,omitempty"`
	// The type of the gateway. Valid values:
	//
	// - File: file gateway
	//
	// - Iscsi: block gateway
	//
	// example:
	//
	// File
	GatewayType *string `json:"GatewayType,omitempty" xml:"GatewayType,omitempty"`
	// The version of the gateway.
	//
	// example:
	//
	// 1.0.39
	GatewayVersion *string `json:"GatewayVersion,omitempty" xml:"GatewayVersion,omitempty"`
	// Indicates whether the gateway is a high-availability gateway.
	//
	// example:
	//
	// false
	HighAvailability *bool `json:"HighAvailability,omitempty" xml:"HighAvailability,omitempty"`
	// The mount IP address.
	//
	// example:
	//
	// 172.19.55.65
	InnerIp *string `json:"InnerIp,omitempty" xml:"InnerIp,omitempty"`
	// The IPv6 address.
	//
	// example:
	//
	// 2408:4004::ffff:ffff:ffff:ffff:ffff:ffff
	InnerIpv6Ip *string `json:"InnerIpv6Ip,omitempty" xml:"InnerIpv6Ip,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// `47.101.**.**`
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// Indicates whether the gateway is a pay-as-you-go gateway. Valid values:
	//
	// - true: The gateway is a pay-as-you-go gateway.
	//
	// - false: The gateway is a subscription gateway.
	//
	// example:
	//
	// true
	IsPostPaid *bool `json:"IsPostPaid,omitempty" xml:"IsPostPaid,omitempty"`
	// Indicates whether an upfront gateway is released upon expiration. Valid values:
	//
	// - true: The gateway is automatically released and directly accepted.
	//
	// - false: The billing method of the upfront gateway is automatically changed to the pay-as-you-go pattern upon expiration.
	//
	// example:
	//
	// false
	IsReleaseAfterExpiration *bool `json:"IsReleaseAfterExpiration,omitempty" xml:"IsReleaseAfterExpiration,omitempty"`
	// The error keyword.
	//
	// example:
	//
	// InternalError
	LastErrorKey *string `json:"LastErrorKey,omitempty" xml:"LastErrorKey,omitempty"`
	// The location of the gateway. Valid values:
	//
	// - Cloud: cloud gateway
	//
	// - On_Premise: on-premises gateway
	//
	// example:
	//
	// Cloud
	Location *string `json:"Location,omitempty" xml:"Location,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// 30
	MaxThroughput *int32 `json:"MaxThroughput,omitempty" xml:"MaxThroughput,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The name of the gateway.
	//
	// example:
	//
	// alex***
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The Internet bandwidth for data, in Mbit/s. This parameter is returned if the gateway is a cloud gateway.
	//
	// example:
	//
	// 5
	PublicNetworkBandwidth *int32 `json:"PublicNetworkBandwidth,omitempty" xml:"PublicNetworkBandwidth,omitempty"`
	// The renewal URL for the subscription gateway.
	//
	// example:
	//
	// https://common-buy.aliyun.com/?commodityCode=hcs_sgw_csg_pre&orderType=RENEW&instanceId=ca-0007va9bnideidndn***#/renew
	RenewURL *string `json:"RenewURL,omitempty" xml:"RenewURL,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 736C7733-FCED-4AFB-8407-C325F210CE03
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The vSwitch ID of the secondary node for the high-availability gateway.
	//
	// example:
	//
	// vsw-bp1xw499jo5****
	SecondaryVSwitchId *string `json:"SecondaryVSwitchId,omitempty" xml:"SecondaryVSwitchId,omitempty"`
	// The status of the gateway. Valid values:
	//
	// - Initialized: initialized
	//
	// - Deactivated: deactivated
	//
	// - Activated: activated
	//
	// - Deploying: deploying
	//
	// - Running: running
	//
	// - Stopping: stopping
	//
	// - Stopped: stopped
	//
	// - Starting: starting
	//
	// - Rebooting: rebooting
	//
	// - Deleting: deleting
	//
	// - Failed: failed
	//
	// - Upgrading: upgrading
	//
	// - Modifying: modifying
	//
	// - Unknown: no heartbeat received for a long time
	//
	// example:
	//
	// Initialized
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the gateway cluster.
	//
	// example:
	//
	// sb-000dt67z4ijqfocpy***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: yes
	//
	// - false: no
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-0000iwdggbharrw6r***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// See the GatewayType parameter.
	//
	// example:
	//
	// File
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// <props="china">The actual specifications of the gateway in untrusted ([Cloud Box](https://www.alibabacloud.com/help/en/csg/user-guide/whatis-csg-on-cloud-box)) scenarios.
	//
	// <props="intl">The actual specifications of the gateway in untrusted ([Cloud Box](https://www.alibabacloud.com/help/zh/csg/product-overview/whatis-csg-on-cloud-box)) scenarios.
	//
	// example:
	//
	// ecs.g6.large
	UntrustedEnvInstanceType *string `json:"UntrustedEnvInstanceType,omitempty" xml:"UntrustedEnvInstanceType,omitempty"`
	// <props="china">The OSS endpoint of the gateway in untrusted ([Cloud Box](https://www.alibabacloud.com/help/en/csg/user-guide/whatis-csg-on-cloud-box)) scenarios.
	//
	// <props="intl">The OSS endpoint of the gateway in untrusted ([Cloud Box](https://www.alibabacloud.com/help/zh/csg/product-overview/whatis-csg-on-cloud-box)) scenarios.
	//
	// example:
	//
	// oss-cn-hangzhou.aliyuncs.com
	UntrustedEnvOssEndpoint *string `json:"UntrustedEnvOssEndpoint,omitempty" xml:"UntrustedEnvOssEndpoint,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-bp1b3mvml55ziekq7e***
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-uf6j237kxmsw08auey***
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s DescribeGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayResponseBody) GetActivatedTime() *int64 {
	return s.ActivatedTime
}

func (s *DescribeGatewayResponseBody) GetBuyURL() *string {
	return s.BuyURL
}

func (s *DescribeGatewayResponseBody) GetCapacity() *int32 {
	return s.Capacity
}

func (s *DescribeGatewayResponseBody) GetCategory() *string {
	return s.Category
}

func (s *DescribeGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayResponseBody) GetCommonBuyInstanceId() *string {
	return s.CommonBuyInstanceId
}

func (s *DescribeGatewayResponseBody) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeGatewayResponseBody) GetDataLoadInterval() *int32 {
	return s.DataLoadInterval
}

func (s *DescribeGatewayResponseBody) GetDataLoadType() *string {
	return s.DataLoadType
}

func (s *DescribeGatewayResponseBody) GetDescription() *string {
	return s.Description
}

func (s *DescribeGatewayResponseBody) GetEcsInstanceId() *string {
	return s.EcsInstanceId
}

func (s *DescribeGatewayResponseBody) GetElasticGateway() *bool {
	return s.ElasticGateway
}

func (s *DescribeGatewayResponseBody) GetElasticNodes() *DescribeGatewayResponseBodyElasticNodes {
	return s.ElasticNodes
}

func (s *DescribeGatewayResponseBody) GetExpireStatus() *int32 {
	return s.ExpireStatus
}

func (s *DescribeGatewayResponseBody) GetExpiredTime() *int64 {
	return s.ExpiredTime
}

func (s *DescribeGatewayResponseBody) GetGatewayClass() *string {
	return s.GatewayClass
}

func (s *DescribeGatewayResponseBody) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayResponseBody) GetGatewayRegionId() *string {
	return s.GatewayRegionId
}

func (s *DescribeGatewayResponseBody) GetGatewayType() *string {
	return s.GatewayType
}

func (s *DescribeGatewayResponseBody) GetGatewayVersion() *string {
	return s.GatewayVersion
}

func (s *DescribeGatewayResponseBody) GetHighAvailability() *bool {
	return s.HighAvailability
}

func (s *DescribeGatewayResponseBody) GetInnerIp() *string {
	return s.InnerIp
}

func (s *DescribeGatewayResponseBody) GetInnerIpv6Ip() *string {
	return s.InnerIpv6Ip
}

func (s *DescribeGatewayResponseBody) GetIp() *string {
	return s.Ip
}

func (s *DescribeGatewayResponseBody) GetIsPostPaid() *bool {
	return s.IsPostPaid
}

func (s *DescribeGatewayResponseBody) GetIsReleaseAfterExpiration() *bool {
	return s.IsReleaseAfterExpiration
}

func (s *DescribeGatewayResponseBody) GetLastErrorKey() *string {
	return s.LastErrorKey
}

func (s *DescribeGatewayResponseBody) GetLocation() *string {
	return s.Location
}

func (s *DescribeGatewayResponseBody) GetMaxThroughput() *int32 {
	return s.MaxThroughput
}

func (s *DescribeGatewayResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeGatewayResponseBody) GetPublicNetworkBandwidth() *int32 {
	return s.PublicNetworkBandwidth
}

func (s *DescribeGatewayResponseBody) GetRenewURL() *string {
	return s.RenewURL
}

func (s *DescribeGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayResponseBody) GetSecondaryVSwitchId() *string {
	return s.SecondaryVSwitchId
}

func (s *DescribeGatewayResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeGatewayResponseBody) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DescribeGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeGatewayResponseBody) GetType() *string {
	return s.Type
}

func (s *DescribeGatewayResponseBody) GetUntrustedEnvInstanceType() *string {
	return s.UntrustedEnvInstanceType
}

func (s *DescribeGatewayResponseBody) GetUntrustedEnvOssEndpoint() *string {
	return s.UntrustedEnvOssEndpoint
}

func (s *DescribeGatewayResponseBody) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeGatewayResponseBody) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeGatewayResponseBody) SetActivatedTime(v int64) *DescribeGatewayResponseBody {
	s.ActivatedTime = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetBuyURL(v string) *DescribeGatewayResponseBody {
	s.BuyURL = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetCapacity(v int32) *DescribeGatewayResponseBody {
	s.Capacity = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetCategory(v string) *DescribeGatewayResponseBody {
	s.Category = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetCode(v string) *DescribeGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetCommonBuyInstanceId(v string) *DescribeGatewayResponseBody {
	s.CommonBuyInstanceId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetCreatedTime(v int64) *DescribeGatewayResponseBody {
	s.CreatedTime = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetDataLoadInterval(v int32) *DescribeGatewayResponseBody {
	s.DataLoadInterval = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetDataLoadType(v string) *DescribeGatewayResponseBody {
	s.DataLoadType = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetDescription(v string) *DescribeGatewayResponseBody {
	s.Description = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetEcsInstanceId(v string) *DescribeGatewayResponseBody {
	s.EcsInstanceId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetElasticGateway(v bool) *DescribeGatewayResponseBody {
	s.ElasticGateway = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetElasticNodes(v *DescribeGatewayResponseBodyElasticNodes) *DescribeGatewayResponseBody {
	s.ElasticNodes = v
	return s
}

func (s *DescribeGatewayResponseBody) SetExpireStatus(v int32) *DescribeGatewayResponseBody {
	s.ExpireStatus = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetExpiredTime(v int64) *DescribeGatewayResponseBody {
	s.ExpiredTime = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetGatewayClass(v string) *DescribeGatewayResponseBody {
	s.GatewayClass = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetGatewayId(v string) *DescribeGatewayResponseBody {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetGatewayRegionId(v string) *DescribeGatewayResponseBody {
	s.GatewayRegionId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetGatewayType(v string) *DescribeGatewayResponseBody {
	s.GatewayType = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetGatewayVersion(v string) *DescribeGatewayResponseBody {
	s.GatewayVersion = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetHighAvailability(v bool) *DescribeGatewayResponseBody {
	s.HighAvailability = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetInnerIp(v string) *DescribeGatewayResponseBody {
	s.InnerIp = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetInnerIpv6Ip(v string) *DescribeGatewayResponseBody {
	s.InnerIpv6Ip = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetIp(v string) *DescribeGatewayResponseBody {
	s.Ip = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetIsPostPaid(v bool) *DescribeGatewayResponseBody {
	s.IsPostPaid = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetIsReleaseAfterExpiration(v bool) *DescribeGatewayResponseBody {
	s.IsReleaseAfterExpiration = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetLastErrorKey(v string) *DescribeGatewayResponseBody {
	s.LastErrorKey = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetLocation(v string) *DescribeGatewayResponseBody {
	s.Location = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetMaxThroughput(v int32) *DescribeGatewayResponseBody {
	s.MaxThroughput = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetMessage(v string) *DescribeGatewayResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetName(v string) *DescribeGatewayResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetPublicNetworkBandwidth(v int32) *DescribeGatewayResponseBody {
	s.PublicNetworkBandwidth = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetRenewURL(v string) *DescribeGatewayResponseBody {
	s.RenewURL = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetRequestId(v string) *DescribeGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetSecondaryVSwitchId(v string) *DescribeGatewayResponseBody {
	s.SecondaryVSwitchId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetStatus(v string) *DescribeGatewayResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetStorageBundleId(v string) *DescribeGatewayResponseBody {
	s.StorageBundleId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetSuccess(v bool) *DescribeGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetTaskId(v string) *DescribeGatewayResponseBody {
	s.TaskId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetType(v string) *DescribeGatewayResponseBody {
	s.Type = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetUntrustedEnvInstanceType(v string) *DescribeGatewayResponseBody {
	s.UntrustedEnvInstanceType = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetUntrustedEnvOssEndpoint(v string) *DescribeGatewayResponseBody {
	s.UntrustedEnvOssEndpoint = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetVSwitchId(v string) *DescribeGatewayResponseBody {
	s.VSwitchId = &v
	return s
}

func (s *DescribeGatewayResponseBody) SetVpcId(v string) *DescribeGatewayResponseBody {
	s.VpcId = &v
	return s
}

func (s *DescribeGatewayResponseBody) Validate() error {
	if s.ElasticNodes != nil {
		if err := s.ElasticNodes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewayResponseBodyElasticNodes struct {
	ElasticNode []*string `json:"ElasticNode,omitempty" xml:"ElasticNode,omitempty" type:"Repeated"`
}

func (s DescribeGatewayResponseBodyElasticNodes) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayResponseBodyElasticNodes) GoString() string {
	return s.String()
}

func (s *DescribeGatewayResponseBodyElasticNodes) GetElasticNode() []*string {
	return s.ElasticNode
}

func (s *DescribeGatewayResponseBodyElasticNodes) SetElasticNode(v []*string) *DescribeGatewayResponseBodyElasticNodes {
	s.ElasticNode = v
	return s
}

func (s *DescribeGatewayResponseBodyElasticNodes) Validate() error {
	return dara.Validate(s)
}
