// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v string) *StartInstanceRequest
	GetConfig() *string
	SetCrossZone(v bool) *StartInstanceRequest
	GetCrossZone() *bool
	SetDeployModule(v string) *StartInstanceRequest
	GetDeployModule() *string
	SetInstanceId(v string) *StartInstanceRequest
	GetInstanceId() *string
	SetIsEipInner(v bool) *StartInstanceRequest
	GetIsEipInner() *bool
	SetIsForceSelectedZones(v bool) *StartInstanceRequest
	GetIsForceSelectedZones() *bool
	SetIsSetUserAndPassword(v bool) *StartInstanceRequest
	GetIsSetUserAndPassword() *bool
	SetKMSKeyId(v string) *StartInstanceRequest
	GetKMSKeyId() *string
	SetName(v string) *StartInstanceRequest
	GetName() *string
	SetNotifier(v string) *StartInstanceRequest
	GetNotifier() *string
	SetPassword(v string) *StartInstanceRequest
	GetPassword() *string
	SetRegionId(v string) *StartInstanceRequest
	GetRegionId() *string
	SetSecurityGroup(v string) *StartInstanceRequest
	GetSecurityGroup() *string
	SetSelectedZones(v string) *StartInstanceRequest
	GetSelectedZones() *string
	SetServiceVersion(v string) *StartInstanceRequest
	GetServiceVersion() *string
	SetUserPhoneNum(v string) *StartInstanceRequest
	GetUserPhoneNum() *string
	SetUsername(v string) *StartInstanceRequest
	GetUsername() *string
	SetVSwitchId(v string) *StartInstanceRequest
	GetVSwitchId() *string
	SetVSwitchIds(v []*string) *StartInstanceRequest
	GetVSwitchIds() []*string
	SetVpcId(v string) *StartInstanceRequest
	GetVpcId() *string
	SetZoneId(v string) *StartInstanceRequest
	GetZoneId() *string
}

type StartInstanceRequest struct {
	// The initial configuration of the ApsaraMQ for Kafka MSMQ instance for the deployment. The configuration information must be a valid JSON character string. If you do not specify this parameter, it is left empty by default.
	//
	// >
	//
	// >- Confluent instances do not support specifying the Config parameter during deployment.
	//
	// > - The enable.acl configuration is not supported for instance versions earlier than 2.2.0. Only Professional Edition and Serverless instances support enabling access control lists (ACLs).
	//
	// The **Config*	- parameter currently supports the following parameter settings for reserved instances:
	//
	// - **enable.vpc_sasl_ssl**
	//
	// - **enable.acl**
	//
	// - **kafka.log.retention.hours**
	//
	// - **kafka.message.max.bytes**
	//
	// - **kafka.offsets.retention.minutes**
	//
	// The **Config*	- parameter currently supports the following parameter settings for serverless instances:
	//
	// - **enable.vpc_sasl_ssl**
	//
	// - **enable.acl**
	//
	// - **log.retention.hours**
	//
	// - **offsets.retention.minutes**
	//
	// - **message.max.bytes**
	//
	// - **auto.create.topics.enable**
	//
	// - **num.partitions**
	//
	// <props="china">[For the metric description, see](https://www.alibabacloud.com/help/en/apsaramq-for-kafka/cloud-message-queue-for-kafka/developer-reference/api-alikafka-2019-09-16-updateinstanceconfig)
	//
	//
	//
	//
	// <props="intl">[For the metric description, see](https://www.alibabacloud.com/help/zh/apsaramq-for-kafka/cloud-message-queue-for-kafka/developer-reference/api-alikafka-2019-09-16-updateinstanceconfig?spm=a2c63.p38356.0.i1)
	//
	// example:
	//
	// {"kafka.log.retention.hours":"33"}
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// Specifies whether to deploy the instance across active zones. Valid values:
	//
	// - **true**: Deployment across active zones is required.
	//
	// - **false**: Deployment across active zones is not required.
	//
	// Default value: true.
	//
	// example:
	//
	// false
	CrossZone *bool `json:"CrossZone,omitempty" xml:"CrossZone,omitempty"`
	// The deployment mode. This parameter is required for reserved instances and optional for serverless instances and Confluent instances. Valid values:
	//
	// - **vpc**: VPC-connected instance
	//
	// - **eip**: Internet- and VPC-connected instance
	//
	// The deployment mode of the instance must match its type. For a VPC-connected instance, set this parameter to **vpc**. For an Internet- and VPC-connected instance, set this parameter to **eip**.
	//
	// example:
	//
	// vpc
	DeployModule *string `json:"DeployModule,omitempty" xml:"DeployModule,omitempty"`
	// The ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// alikafka_post-cn-v0h1fgs2****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Specifies whether the instance supports elastic IP addresses (EIPs). Valid values:
	//
	// - **true**: The instance is an Internet- and VPC-connected instance.
	//
	// - **false**: The instance is a VPC-connected instance.
	//
	// The value of this parameter must match the instance type. For example, if the instance is a VPC-connected instance, you must set this parameter to **false**.
	//
	// example:
	//
	// false
	IsEipInner *bool `json:"IsEipInner,omitempty" xml:"IsEipInner,omitempty"`
	// Specifies whether to forcibly deploy the instance in the selected zones.
	//
	// example:
	//
	// false
	IsForceSelectedZones *bool `json:"IsForceSelectedZones,omitempty" xml:"IsForceSelectedZones,omitempty"`
	// Specifies whether to set a new username and password. Valid values:
	//
	// - **true**: Sets a new username and password.
	//
	// - **false**: Does not set a new username and password.
	//
	// This parameter is supported only for Internet- and VPC-connected instances.
	//
	// example:
	//
	// false
	IsSetUserAndPassword *bool `json:"IsSetUserAndPassword,omitempty" xml:"IsSetUserAndPassword,omitempty"`
	// The ID of the key used for cloud disk encryption in the same region. You can view the key ID in the [Key Management Service (KMS) console](https://kms.console.aliyun.com/?spm=a2c4g.11186623.2.5.336745b8hfiU21) or create a new key. For more information, see [Manage keys](https://help.aliyun.com/document_detail/181610.html).
	//
	// Specifying this parameter enables instance encryption, which cannot be shutdown after it is enabled. When you invoke this operation, the system checks whether the service-linked associate role AliyunServiceRoleForAlikafkaInstanceEncryption is created. If not, the system performs automatic creation of the service-linked associate role. For more information, see [Service-linked roles](https://help.aliyun.com/document_detail/190460.html).
	//
	// >
	//
	// >- Serverless instances do not support specifying the KMSKeyId parameter during deployment.
	//
	// example:
	//
	// 0d24xxxx-da7b-4786-b981-9a164dxxxxxx
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The name of the instance.
	//
	// This parameter is not supported for serverless instances and Confluent instances.
	//
	// > If you specify this parameter, make sure that the name is unique within the region.
	//
	// example:
	//
	// newInstanceName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The alert contact.
	//
	// example:
	//
	// Mr. Wang
	Notifier *string `json:"Notifier,omitempty" xml:"Notifier,omitempty"`
	// The password.
	//
	// - For reserved instances and serverless instances, this parameter is supported only for Internet- and VPC-connected instances.
	//
	// - For Confluent instances, this parameter is required. The password must be 8 to 32 characters in length and contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. The supported special characters are !@#$%^&*()_+-=.
	//
	// example:
	//
	// password
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The security group of the instance.
	//
	// If you do not specify this parameter, the ApsaraMQ for Kafka message queue (MSMQ) automatically configures a security group for your instance. If you want to specify this parameter, you must first create a security group for the instance. For more information, see [Create a security group](https://help.aliyun.com/document_detail/25468.html).
	//
	// example:
	//
	// sg-bp13wfx7kz9pko****
	SecurityGroup *string `json:"SecurityGroup,omitempty" xml:"SecurityGroup,omitempty"`
	// The two-dimensional array of candidate primary zones and secondary zones for deployment. Custom codes (`zone{zone}`) and standard codes (`cn-RegionID-{zone}`) are supported.
	//
	// - If you want cross-zone deployment (isCrossZone=true) and the candidate primary zones are active zone H or active zone F, and the candidate secondary zone is active zone K, you can pass `[[\"zoneh\",\"zonef\"],[\"zonek\"]]` as the parameter by using custom codes in the Settings.
	//
	//   > If you specify multiple active zones for the primary or secondary zone, the system randomly selects one zone from the specified zones without priority. For example, if you pass `[[\"zoneh\",\"zonef\"],[\"zonek\"]]`, the final primary zone is active zone H or active zone F, and the secondary zone is active zone K.
	//
	// - If you do not want cross-zone deployment (isCrossZone=false) and want to deploy the instance in active zone K, you can pass `[[\"zonek\"],[]]` as the parameter by using custom codes. Note that you must still pass two arrays, and the second array for the candidate secondary zones is left empty as `[]`.
	//
	//
	// > Relationship between the SelectedZones and VSwitchIds parameters for reserved instances
	//
	// >- If you only configure Settings for VSwitchIds and do not specify SelectedZones, the system preferentially selects the zones corresponding to the vSwitches specified by VSwitchIds.
	//
	// example:
	//
	// [[\"zonel\"],[\"zonek\"]]
	SelectedZones *string `json:"SelectedZones,omitempty" xml:"SelectedZones,omitempty"`
	// The version of the ApsaraMQ for Kafka MSMQ message service to be deployed.
	//
	// - For reserved instances, valid values are 2.2.0 and 2.6.2.
	//
	// - For serverless instances, the valid value is 3.3.1.
	//
	// - For Confluent instances, the valid value is 7.4.0.
	//
	// Default value:
	//
	// - Reserved instance edition: 2.2.0
	//
	// - Serverless instance edition: 3.3.1
	//
	// - Confluent instance edition: 7.4.0
	//
	// example:
	//
	// Reserved Instance Series: 2.2.0
	//
	// Serverless Instance Series: 3.3.1
	//
	// Confluent Series: 7.4.0
	ServiceVersion *string `json:"ServiceVersion,omitempty" xml:"ServiceVersion,omitempty"`
	// The mobile phone number of the alert contact.
	//
	// example:
	//
	// 1581234****
	UserPhoneNum *string `json:"UserPhoneNum,omitempty" xml:"UserPhoneNum,omitempty"`
	// The username.
	//
	// - For reserved instances and serverless instances, this parameter is supported only for Internet- and VPC-connected instances.
	//
	// - For Confluent instances, you can only specify root or leave this parameter empty.
	//
	// Default value: username for reserved instances and serverless instances, and root for Confluent instances.
	//
	// example:
	//
	// username
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
	// The ID of the vSwitch in which the instance is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-bp1j3sg5979fstnpl****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The list of vSwitch IDs for the instance deployment. This parameter is required for reserved instances and serverless instances. Confluent instances support this parameter. You must specify at least one of VSwitchIds and VSwitchId. If both are specified, VSwitchIds takes precedence.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The ID of the VPC in which the instance is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-bp1r4eg3yrxmygv****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The ID of the zone in which the instance is deployed.
	//
	// - The value must be the zone ID of the vSwitch.
	//
	// - The format can be zoneX or RegionId-X. For example, you can set this parameter to zonea or cn-hangzhou-k.
	//
	// > If the specified zone does not have sufficient resources, the instance may be deployed in another zone.
	//
	// example:
	//
	// cn-hangzhou-k
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s StartInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s StartInstanceRequest) GoString() string {
	return s.String()
}

func (s *StartInstanceRequest) GetConfig() *string {
	return s.Config
}

func (s *StartInstanceRequest) GetCrossZone() *bool {
	return s.CrossZone
}

func (s *StartInstanceRequest) GetDeployModule() *string {
	return s.DeployModule
}

func (s *StartInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *StartInstanceRequest) GetIsEipInner() *bool {
	return s.IsEipInner
}

func (s *StartInstanceRequest) GetIsForceSelectedZones() *bool {
	return s.IsForceSelectedZones
}

func (s *StartInstanceRequest) GetIsSetUserAndPassword() *bool {
	return s.IsSetUserAndPassword
}

func (s *StartInstanceRequest) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *StartInstanceRequest) GetName() *string {
	return s.Name
}

func (s *StartInstanceRequest) GetNotifier() *string {
	return s.Notifier
}

func (s *StartInstanceRequest) GetPassword() *string {
	return s.Password
}

func (s *StartInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *StartInstanceRequest) GetSecurityGroup() *string {
	return s.SecurityGroup
}

func (s *StartInstanceRequest) GetSelectedZones() *string {
	return s.SelectedZones
}

func (s *StartInstanceRequest) GetServiceVersion() *string {
	return s.ServiceVersion
}

func (s *StartInstanceRequest) GetUserPhoneNum() *string {
	return s.UserPhoneNum
}

func (s *StartInstanceRequest) GetUsername() *string {
	return s.Username
}

func (s *StartInstanceRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *StartInstanceRequest) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *StartInstanceRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *StartInstanceRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *StartInstanceRequest) SetConfig(v string) *StartInstanceRequest {
	s.Config = &v
	return s
}

func (s *StartInstanceRequest) SetCrossZone(v bool) *StartInstanceRequest {
	s.CrossZone = &v
	return s
}

func (s *StartInstanceRequest) SetDeployModule(v string) *StartInstanceRequest {
	s.DeployModule = &v
	return s
}

func (s *StartInstanceRequest) SetInstanceId(v string) *StartInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *StartInstanceRequest) SetIsEipInner(v bool) *StartInstanceRequest {
	s.IsEipInner = &v
	return s
}

func (s *StartInstanceRequest) SetIsForceSelectedZones(v bool) *StartInstanceRequest {
	s.IsForceSelectedZones = &v
	return s
}

func (s *StartInstanceRequest) SetIsSetUserAndPassword(v bool) *StartInstanceRequest {
	s.IsSetUserAndPassword = &v
	return s
}

func (s *StartInstanceRequest) SetKMSKeyId(v string) *StartInstanceRequest {
	s.KMSKeyId = &v
	return s
}

func (s *StartInstanceRequest) SetName(v string) *StartInstanceRequest {
	s.Name = &v
	return s
}

func (s *StartInstanceRequest) SetNotifier(v string) *StartInstanceRequest {
	s.Notifier = &v
	return s
}

func (s *StartInstanceRequest) SetPassword(v string) *StartInstanceRequest {
	s.Password = &v
	return s
}

func (s *StartInstanceRequest) SetRegionId(v string) *StartInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *StartInstanceRequest) SetSecurityGroup(v string) *StartInstanceRequest {
	s.SecurityGroup = &v
	return s
}

func (s *StartInstanceRequest) SetSelectedZones(v string) *StartInstanceRequest {
	s.SelectedZones = &v
	return s
}

func (s *StartInstanceRequest) SetServiceVersion(v string) *StartInstanceRequest {
	s.ServiceVersion = &v
	return s
}

func (s *StartInstanceRequest) SetUserPhoneNum(v string) *StartInstanceRequest {
	s.UserPhoneNum = &v
	return s
}

func (s *StartInstanceRequest) SetUsername(v string) *StartInstanceRequest {
	s.Username = &v
	return s
}

func (s *StartInstanceRequest) SetVSwitchId(v string) *StartInstanceRequest {
	s.VSwitchId = &v
	return s
}

func (s *StartInstanceRequest) SetVSwitchIds(v []*string) *StartInstanceRequest {
	s.VSwitchIds = v
	return s
}

func (s *StartInstanceRequest) SetVpcId(v string) *StartInstanceRequest {
	s.VpcId = &v
	return s
}

func (s *StartInstanceRequest) SetZoneId(v string) *StartInstanceRequest {
	s.ZoneId = &v
	return s
}

func (s *StartInstanceRequest) Validate() error {
	return dara.Validate(s)
}
