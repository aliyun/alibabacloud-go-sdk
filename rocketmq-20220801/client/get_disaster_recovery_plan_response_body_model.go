// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDisasterRecoveryPlanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetDisasterRecoveryPlanResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetDisasterRecoveryPlanResponseBody
	GetCode() *string
	SetData(v *GetDisasterRecoveryPlanResponseBodyData) *GetDisasterRecoveryPlanResponseBody
	GetData() *GetDisasterRecoveryPlanResponseBodyData
	SetDynamicCode(v string) *GetDisasterRecoveryPlanResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *GetDisasterRecoveryPlanResponseBody
	GetDynamicMessage() *string
	SetHttpStatusCode(v int32) *GetDisasterRecoveryPlanResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetDisasterRecoveryPlanResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetDisasterRecoveryPlanResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetDisasterRecoveryPlanResponseBody
	GetSuccess() *bool
}

type GetDisasterRecoveryPlanResponseBody struct {
	// The details of the access denial. This parameter is returned only when user access is denied due to lack of RAM permissions.
	//
	// example:
	//
	// {"AuthAction":"rocketmq:GetDisasterRecoveryPlan","AuthPrincipalType":"SubUser","NoPermissionType":"ImplicitDeny","PolicyType":"AccountLevelIdentityBasedPolicy"}
	AccessDeniedDetail *string `json:"accessDeniedDetail,omitempty" xml:"accessDeniedDetail,omitempty"`
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response data.
	Data *GetDisasterRecoveryPlanResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The dynamic error code.
	//
	// example:
	//
	// InstanceId
	DynamicCode *string `json:"dynamicCode,omitempty" xml:"dynamicCode,omitempty"`
	// The dynamic error message.
	//
	// example:
	//
	// instanceId
	DynamicMessage *string `json:"dynamicMessage,omitempty" xml:"dynamicMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// Sample error: Access denied
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 7358418D-83BD-507A-8079-611C63E0xxx
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetDisasterRecoveryPlanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryPlanResponseBody) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryPlanResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetDisasterRecoveryPlanResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetDisasterRecoveryPlanResponseBody) GetData() *GetDisasterRecoveryPlanResponseBodyData {
	return s.Data
}

func (s *GetDisasterRecoveryPlanResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *GetDisasterRecoveryPlanResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *GetDisasterRecoveryPlanResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetDisasterRecoveryPlanResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetDisasterRecoveryPlanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDisasterRecoveryPlanResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetDisasterRecoveryPlanResponseBody) SetAccessDeniedDetail(v string) *GetDisasterRecoveryPlanResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetCode(v string) *GetDisasterRecoveryPlanResponseBody {
	s.Code = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetData(v *GetDisasterRecoveryPlanResponseBodyData) *GetDisasterRecoveryPlanResponseBody {
	s.Data = v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetDynamicCode(v string) *GetDisasterRecoveryPlanResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetDynamicMessage(v string) *GetDisasterRecoveryPlanResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetHttpStatusCode(v int32) *GetDisasterRecoveryPlanResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetMessage(v string) *GetDisasterRecoveryPlanResponseBody {
	s.Message = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetRequestId(v string) *GetDisasterRecoveryPlanResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) SetSuccess(v bool) *GetDisasterRecoveryPlanResponseBody {
	s.Success = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDisasterRecoveryPlanResponseBodyData struct {
	// Specifies whether automatic synchronization of consumer offsets is enabled.
	//
	// > This parameter takes effect only when consumer offset synchronization is enabled, which means the `syncCheckpointEnabled` field is set to true.
	//
	// example:
	//
	// true
	AutoSyncCheckpoint *bool `json:"autoSyncCheckpoint,omitempty" xml:"autoSyncCheckpoint,omitempty"`
	// Deprecated
	//
	// The creation time. The format is YYYY-MM-DD HH:mm:ss.
	//
	// example:
	//
	// 2022-08-01 20:05:50
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The creation timestamp.
	//
	// example:
	//
	// 1794467522889
	CreateTimestamp *int64 `json:"createTimestamp,omitempty" xml:"createTimestamp,omitempty"`
	// The extended information.
	ExtInfo map[string]*string `json:"extInfo,omitempty" xml:"extInfo,omitempty"`
	// The instances that participate in the backup plan.
	Instances []*GetDisasterRecoveryPlanResponseBodyDataInstances `json:"instances,omitempty" xml:"instances,omitempty" type:"Repeated"`
	// The description of the plan.
	//
	// example:
	//
	// This is a sample plan
	PlanDesc *string `json:"planDesc,omitempty" xml:"planDesc,omitempty"`
	// The ID of the plan.
	//
	// example:
	//
	// 1300000016
	PlanId *int64 `json:"planId,omitempty" xml:"planId,omitempty"`
	// The name of the plan.
	//
	// example:
	//
	// demo-plan
	PlanName *string `json:"planName,omitempty" xml:"planName,omitempty"`
	// The status of the plan. Valid values:
	//
	// - CREATED: created.
	//
	// - RUNNING: running.
	//
	// - DELETED: deleted.
	//
	// example:
	//
	// RUNNING
	PlanStatus *string `json:"planStatus,omitempty" xml:"planStatus,omitempty"`
	// The type of the plan. Valid values:
	//
	// - ACTIVE_PASSIVE: one-way backup.
	//
	// - ACTIVE_ACTIVE: two-way backup.
	//
	// example:
	//
	// ACTIVE_PASSIVE
	PlanType *string `json:"planType,omitempty" xml:"planType,omitempty"`
	// Specifies whether consumer offset synchronization is enabled.
	//
	// example:
	//
	// true
	SyncCheckpointEnabled *bool `json:"syncCheckpointEnabled,omitempty" xml:"syncCheckpointEnabled,omitempty"`
	// Deprecated
	//
	// The update time. The format is YYYY-MM-DD HH:mm:ss.
	//
	// example:
	//
	// 2022-08-01 20:05:50
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The update timestamp.
	//
	// example:
	//
	// 1794467522889
	UpdateTimestamp *int64 `json:"updateTimestamp,omitempty" xml:"updateTimestamp,omitempty"`
}

func (s GetDisasterRecoveryPlanResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryPlanResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetAutoSyncCheckpoint() *bool {
	return s.AutoSyncCheckpoint
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetExtInfo() map[string]*string {
	return s.ExtInfo
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetInstances() []*GetDisasterRecoveryPlanResponseBodyDataInstances {
	return s.Instances
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetPlanDesc() *string {
	return s.PlanDesc
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetPlanId() *int64 {
	return s.PlanId
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetPlanName() *string {
	return s.PlanName
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetPlanStatus() *string {
	return s.PlanStatus
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetPlanType() *string {
	return s.PlanType
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetSyncCheckpointEnabled() *bool {
	return s.SyncCheckpointEnabled
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetDisasterRecoveryPlanResponseBodyData) GetUpdateTimestamp() *int64 {
	return s.UpdateTimestamp
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetAutoSyncCheckpoint(v bool) *GetDisasterRecoveryPlanResponseBodyData {
	s.AutoSyncCheckpoint = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetCreateTime(v string) *GetDisasterRecoveryPlanResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetCreateTimestamp(v int64) *GetDisasterRecoveryPlanResponseBodyData {
	s.CreateTimestamp = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetExtInfo(v map[string]*string) *GetDisasterRecoveryPlanResponseBodyData {
	s.ExtInfo = v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetInstances(v []*GetDisasterRecoveryPlanResponseBodyDataInstances) *GetDisasterRecoveryPlanResponseBodyData {
	s.Instances = v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetPlanDesc(v string) *GetDisasterRecoveryPlanResponseBodyData {
	s.PlanDesc = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetPlanId(v int64) *GetDisasterRecoveryPlanResponseBodyData {
	s.PlanId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetPlanName(v string) *GetDisasterRecoveryPlanResponseBodyData {
	s.PlanName = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetPlanStatus(v string) *GetDisasterRecoveryPlanResponseBodyData {
	s.PlanStatus = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetPlanType(v string) *GetDisasterRecoveryPlanResponseBodyData {
	s.PlanType = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetSyncCheckpointEnabled(v bool) *GetDisasterRecoveryPlanResponseBodyData {
	s.SyncCheckpointEnabled = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetUpdateTime(v string) *GetDisasterRecoveryPlanResponseBodyData {
	s.UpdateTime = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) SetUpdateTimestamp(v int64) *GetDisasterRecoveryPlanResponseBodyData {
	s.UpdateTimestamp = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyData) Validate() error {
	if s.Instances != nil {
		for _, item := range s.Instances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDisasterRecoveryPlanResponseBodyDataInstances struct {
	// The authentication method.
	//
	// example:
	//
	// ACL_AUTH
	AuthType *string `json:"authType,omitempty" xml:"authType,omitempty"`
	// The ID of the consumer group, which is used to pull messages from the source instance.
	//
	// example:
	//
	// GID_DS_XXX_YYY
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
	// The endpoint.
	//
	// example:
	//
	// rmq-cn-20p36ja4m0y-vpc.cn-hangzhou.rmq.aliyuncs.com:8080
	EndpointUrl *string `json:"endpointUrl,omitempty" xml:"endpointUrl,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// rmq-cn-gpz3qtcdxxx
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The role of the instance.
	//
	// example:
	//
	// ACTIVE
	InstanceRole *string `json:"instanceRole,omitempty" xml:"instanceRole,omitempty"`
	// The type of the instance.
	//
	// example:
	//
	// ALIYUN_ROCKETMQ
	InstanceType *string `json:"instanceType,omitempty" xml:"instanceType,omitempty"`
	// The message filtering properties.
	MessageProperty *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty `json:"messageProperty,omitempty" xml:"messageProperty,omitempty" type:"Struct"`
	// The network type.
	//
	// example:
	//
	// TCP_INTERNET
	NetworkType *string `json:"networkType,omitempty" xml:"networkType,omitempty"`
	// The password for authentication.
	//
	// example:
	//
	// Demo@123456
	Password *string `json:"password,omitempty" xml:"password,omitempty"`
	// The region where the instance is deployed.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The ID of the security group.
	//
	// example:
	//
	// sg-bp17hpmgz9******
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The username for authentication.
	//
	// example:
	//
	// demouser
	Username *string `json:"username,omitempty" xml:"username,omitempty"`
	// The ID of the vSwitch.
	//
	// example:
	//
	// vsw-uf6gwtbn6etadpv******
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// VPC ID
	//
	// example:
	//
	// vpc-wz9qt50xhtj9krb******
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s GetDisasterRecoveryPlanResponseBodyDataInstances) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryPlanResponseBodyDataInstances) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetAuthType() *string {
	return s.AuthType
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetEndpointUrl() *string {
	return s.EndpointUrl
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetInstanceRole() *string {
	return s.InstanceRole
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetInstanceType() *string {
	return s.InstanceType
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetMessageProperty() *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty {
	return s.MessageProperty
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetNetworkType() *string {
	return s.NetworkType
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetPassword() *string {
	return s.Password
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetRegionId() *string {
	return s.RegionId
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetUsername() *string {
	return s.Username
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) GetVpcId() *string {
	return s.VpcId
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetAuthType(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.AuthType = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetConsumerGroupId(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.ConsumerGroupId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetEndpointUrl(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.EndpointUrl = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetInstanceId(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.InstanceId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetInstanceRole(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.InstanceRole = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetInstanceType(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.InstanceType = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetMessageProperty(v *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.MessageProperty = v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetNetworkType(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.NetworkType = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetPassword(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.Password = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetRegionId(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.RegionId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetSecurityGroupId(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.SecurityGroupId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetUsername(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.Username = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetVSwitchId(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.VSwitchId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) SetVpcId(v string) *GetDisasterRecoveryPlanResponseBodyDataInstances {
	s.VpcId = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstances) Validate() error {
	if s.MessageProperty != nil {
		if err := s.MessageProperty.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty struct {
	// The property key.
	//
	// example:
	//
	// aaa
	PropertyKey *string `json:"propertyKey,omitempty" xml:"propertyKey,omitempty"`
	// The property value.
	//
	// example:
	//
	// bbb
	PropertyValue *string `json:"propertyValue,omitempty" xml:"propertyValue,omitempty"`
}

func (s GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) GetPropertyKey() *string {
	return s.PropertyKey
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) GetPropertyValue() *string {
	return s.PropertyValue
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) SetPropertyKey(v string) *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty {
	s.PropertyKey = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) SetPropertyValue(v string) *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty {
	s.PropertyValue = &v
	return s
}

func (s *GetDisasterRecoveryPlanResponseBodyDataInstancesMessageProperty) Validate() error {
	return dara.Validate(s)
}
