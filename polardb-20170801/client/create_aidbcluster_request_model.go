// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAIDBClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAckAdmin(v string) *CreateAIDBClusterRequest
	GetAckAdmin() *string
	SetAutoRenew(v string) *CreateAIDBClusterRequest
	GetAutoRenew() *string
	SetAutoUseCoupon(v bool) *CreateAIDBClusterRequest
	GetAutoUseCoupon() *bool
	SetCapacity(v int64) *CreateAIDBClusterRequest
	GetCapacity() *int64
	SetClientToken(v string) *CreateAIDBClusterRequest
	GetClientToken() *string
	SetContainerEnv(v map[string]*string) *CreateAIDBClusterRequest
	GetContainerEnv() map[string]*string
	SetCreatePublicEndpoint(v string) *CreateAIDBClusterRequest
	GetCreatePublicEndpoint() *string
	SetDBClusterDescription(v string) *CreateAIDBClusterRequest
	GetDBClusterDescription() *string
	SetDBClusterId(v string) *CreateAIDBClusterRequest
	GetDBClusterId() *string
	SetDBNodeClass(v string) *CreateAIDBClusterRequest
	GetDBNodeClass() *string
	SetDeployForm(v string) *CreateAIDBClusterRequest
	GetDeployForm() *string
	SetDirectCommand(v string) *CreateAIDBClusterRequest
	GetDirectCommand() *string
	SetDisplayModelName(v string) *CreateAIDBClusterRequest
	GetDisplayModelName() *string
	SetExtension(v string) *CreateAIDBClusterRequest
	GetExtension() *string
	SetInferenceEngine(v string) *CreateAIDBClusterRequest
	GetInferenceEngine() *string
	SetKubeClusterId(v string) *CreateAIDBClusterRequest
	GetKubeClusterId() *string
	SetKubeConfig(v string) *CreateAIDBClusterRequest
	GetKubeConfig() *string
	SetKubeManagement(v string) *CreateAIDBClusterRequest
	GetKubeManagement() *string
	SetKubeType(v string) *CreateAIDBClusterRequest
	GetKubeType() *string
	SetKubernetesConfig(v string) *CreateAIDBClusterRequest
	GetKubernetesConfig() *string
	SetManagementMode(v string) *CreateAIDBClusterRequest
	GetManagementMode() *string
	SetModelName(v string) *CreateAIDBClusterRequest
	GetModelName() *string
	SetModelSpace(v string) *CreateAIDBClusterRequest
	GetModelSpace() *string
	SetOwnerAccount(v string) *CreateAIDBClusterRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *CreateAIDBClusterRequest
	GetOwnerId() *int64
	SetPassword(v string) *CreateAIDBClusterRequest
	GetPassword() *string
	SetPayType(v string) *CreateAIDBClusterRequest
	GetPayType() *string
	SetPeriod(v string) *CreateAIDBClusterRequest
	GetPeriod() *string
	SetPromotionCode(v string) *CreateAIDBClusterRequest
	GetPromotionCode() *string
	SetRegionId(v string) *CreateAIDBClusterRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *CreateAIDBClusterRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateAIDBClusterRequest
	GetResourceOwnerId() *int64
	SetSecurityGroupId(v string) *CreateAIDBClusterRequest
	GetSecurityGroupId() *string
	SetStorageSpace(v int32) *CreateAIDBClusterRequest
	GetStorageSpace() *int32
	SetStorageType(v string) *CreateAIDBClusterRequest
	GetStorageType() *string
	SetTimeSlices(v []*CreateAIDBClusterRequestTimeSlices) *CreateAIDBClusterRequest
	GetTimeSlices() []*CreateAIDBClusterRequestTimeSlices
	SetUsedTime(v string) *CreateAIDBClusterRequest
	GetUsedTime() *string
	SetVPCId(v string) *CreateAIDBClusterRequest
	GetVPCId() *string
	SetVSwitchId(v string) *CreateAIDBClusterRequest
	GetVSwitchId() *string
	SetZoneId(v string) *CreateAIDBClusterRequest
	GetZoneId() *string
}

type CreateAIDBClusterRequest struct {
	// Specifies whether the cluster is managed by an ACK cluster.
	//
	// example:
	//
	// yes
	AckAdmin *string `json:"AckAdmin,omitempty" xml:"AckAdmin,omitempty"`
	// Specifies whether to enable auto-renewal. Valid values:
	//
	// - **true**: enables auto-renewal.
	//
	// - **false**: disables auto-renewal.
	//
	// Default value: **false**.
	//
	// > This parameter takes effect only when the **PayType*	- parameter is set to **Prepaid**.
	//
	// example:
	//
	// false
	AutoRenew *string `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// Specifies whether to automatically use a coupon. Valid values:
	//
	// 	- true (default): uses a coupon.
	//
	// 	- false: does not use a coupon.
	//
	// example:
	//
	// false
	AutoUseCoupon *bool `json:"AutoUseCoupon,omitempty" xml:"AutoUseCoupon,omitempty"`
	// The initial model capacity of the instance. It must be a positive integer. A capacity unit of 1000 is equivalent to one L20N GPU.
	//
	// example:
	//
	// 4000
	Capacity *int64 `json:"Capacity,omitempty" xml:"Capacity,omitempty"`
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can generate the token on the client side. Ensure that the token is unique across different requests. The token is case-sensitive and can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// 6000170000591aed949d0f54a343f1a4233c1e7d1c5c******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The container environment variables for the dedicated model, configured based on the desired state.
	//
	// example:
	//
	// {"MODE":"fast"}
	ContainerEnv map[string]*string `json:"ContainerEnv,omitempty" xml:"ContainerEnv,omitempty"`
	// Specifies whether to create a public endpoint.
	//
	// example:
	//
	// ON
	CreatePublicEndpoint *string `json:"CreatePublicEndpoint,omitempty" xml:"CreatePublicEndpoint,omitempty"`
	// The description of the cluster. Fuzzy match is supported.
	//
	// example:
	//
	// test
	DBClusterDescription *string `json:"DBClusterDescription,omitempty" xml:"DBClusterDescription,omitempty"`
	// The PolarDB instance ID on which the application depends.
	//
	// example:
	//
	// pc-******************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The node specifications. It must be active and available for sale in the target region, and compatible with the selected model (ModelName) and GPU type. Example: polar.pg.g8.8xlarge.gu30 (the actual specification used by AI clusters of the same product, and you must still confirm its availability in the target region and compatibility with the ModelName and GPU type before invoking the API). If the specification is not active, the P_ILLEGAL_CUSTOM_SPEC error is returned. For custom models, you can invoke DescribeAvailableModels to query the model list. The DBInstanceClass field in Items indicates the deployment specification registered for the custom model. For built-in models, this field may currently return a null value and cannot be used as the sole basis for specification discovery.
	//
	// example:
	//
	// polar.pg.g8.8xlarge.gu30
	DBNodeClass *string `json:"DBNodeClass,omitempty" xml:"DBNodeClass,omitempty"`
	// The deployment mode. Valid values: shared and dedicated. If this parameter is not specified, the existing configuration is used.
	//
	// example:
	//
	// dedicated
	DeployForm *string `json:"DeployForm,omitempty" xml:"DeployForm,omitempty"`
	// The complete startup command for the dedicated model.
	//
	// example:
	//
	// serve --model qwen
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The model invocation name for clients.
	//
	// example:
	//
	// my-chat
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// The extension.
	//
	// example:
	//
	// maas
	Extension *string `json:"Extension,omitempty" xml:"Extension,omitempty"`
	// The inference engine.
	//
	// example:
	//
	// sglang
	InferenceEngine *string `json:"InferenceEngine,omitempty" xml:"InferenceEngine,omitempty"`
	// The ACK cluster ID.
	//
	// example:
	//
	// c1234567890abcdef
	KubeClusterId *string `json:"KubeClusterId,omitempty" xml:"KubeClusterId,omitempty"`
	// The Kubernetes configuration.
	//
	// example:
	//
	// apiVersion: v1
	//
	// clusters: []
	//
	// contexts: []
	//
	// kind: Config
	//
	// users: []
	KubeConfig *string `json:"KubeConfig,omitempty" xml:"KubeConfig,omitempty"`
	// The Kubernetes cluster management mode.
	//
	// example:
	//
	// self_k8s
	KubeManagement *string `json:"KubeManagement,omitempty" xml:"KubeManagement,omitempty"`
	// The deployment type.
	//
	// example:
	//
	// aideploy
	KubeType *string `json:"KubeType,omitempty" xml:"KubeType,omitempty"`
	// The Kubernetes configuration.
	//
	// example:
	//
	// {"namespace":"default"}
	KubernetesConfig *string `json:"KubernetesConfig,omitempty" xml:"KubernetesConfig,omitempty"`
	// The management mode.
	//
	// example:
	//
	// ack
	ManagementMode *string `json:"ManagementMode,omitempty" xml:"ManagementMode,omitempty"`
	// The model name.
	//
	// example:
	//
	// Qwen3-30B-A3B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model operator space.
	//
	// example:
	//
	// pms-xxx
	ModelSpace   *string `json:"ModelSpace,omitempty" xml:"ModelSpace,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The password.
	//
	// example:
	//
	// Example@123
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The billing method. Valid values:
	//
	// - **Postpaid**: pay-as-you-go.
	//
	// - **Prepaid**: subscription.
	//
	// This parameter is required.
	//
	// example:
	//
	// Postpaid
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The subscription period. This parameter is required when the billing method is **Prepaid**. Specifies whether the subscription cluster is billed on a yearly or monthly basis.
	//
	// - **Year**: yearly.
	//
	// - **Month**: monthly.
	//
	// example:
	//
	// 5
	Period *string `json:"Period,omitempty" xml:"Period,omitempty"`
	// The coupon code. If this parameter is not specified, the default coupon is used.
	//
	// example:
	//
	// 727xxxxxx934
	PromotionCode *string `json:"PromotionCode,omitempty" xml:"PromotionCode,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The security group ID. This parameter is actually required. If it is not provided, the server may return errors such as InternalError (500). Make sure to specify this parameter. You can call the ECS DescribeSecurityGroups operation to obtain the security group ID.
	//
	// example:
	//
	// sg-bp**************
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The storage space.
	//
	// example:
	//
	// 1024
	StorageSpace *int32 `json:"StorageSpace,omitempty" xml:"StorageSpace,omitempty"`
	// The storage type.
	//
	// example:
	//
	// essdpl0
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The pay-as-you-go time ranges.
	//
	// example:
	//
	// []
	TimeSlices []*CreateAIDBClusterRequestTimeSlices `json:"TimeSlices,omitempty" xml:"TimeSlices,omitempty" type:"Repeated"`
	// The subscription duration. This parameter is required when the billing method is **Prepaid**.
	//
	// - When **Period*	- is set to **Month**, **UsedTime*	- must be an integer in the range of `[1-9]`.
	//
	// - When **Period*	- is set to **Year**, **UsedTime*	- must be an integer in the range of `[1-3]`.
	//
	// example:
	//
	// 1
	UsedTime *string `json:"UsedTime,omitempty" xml:"UsedTime,omitempty"`
	// The VPC ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-*******************
	VPCId *string `json:"VPCId,omitempty" xml:"VPCId,omitempty"`
	// The vSwitch ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-**********
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-beijing-i
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateAIDBClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAIDBClusterRequest) GoString() string {
	return s.String()
}

func (s *CreateAIDBClusterRequest) GetAckAdmin() *string {
	return s.AckAdmin
}

func (s *CreateAIDBClusterRequest) GetAutoRenew() *string {
	return s.AutoRenew
}

func (s *CreateAIDBClusterRequest) GetAutoUseCoupon() *bool {
	return s.AutoUseCoupon
}

func (s *CreateAIDBClusterRequest) GetCapacity() *int64 {
	return s.Capacity
}

func (s *CreateAIDBClusterRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAIDBClusterRequest) GetContainerEnv() map[string]*string {
	return s.ContainerEnv
}

func (s *CreateAIDBClusterRequest) GetCreatePublicEndpoint() *string {
	return s.CreatePublicEndpoint
}

func (s *CreateAIDBClusterRequest) GetDBClusterDescription() *string {
	return s.DBClusterDescription
}

func (s *CreateAIDBClusterRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *CreateAIDBClusterRequest) GetDBNodeClass() *string {
	return s.DBNodeClass
}

func (s *CreateAIDBClusterRequest) GetDeployForm() *string {
	return s.DeployForm
}

func (s *CreateAIDBClusterRequest) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *CreateAIDBClusterRequest) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *CreateAIDBClusterRequest) GetExtension() *string {
	return s.Extension
}

func (s *CreateAIDBClusterRequest) GetInferenceEngine() *string {
	return s.InferenceEngine
}

func (s *CreateAIDBClusterRequest) GetKubeClusterId() *string {
	return s.KubeClusterId
}

func (s *CreateAIDBClusterRequest) GetKubeConfig() *string {
	return s.KubeConfig
}

func (s *CreateAIDBClusterRequest) GetKubeManagement() *string {
	return s.KubeManagement
}

func (s *CreateAIDBClusterRequest) GetKubeType() *string {
	return s.KubeType
}

func (s *CreateAIDBClusterRequest) GetKubernetesConfig() *string {
	return s.KubernetesConfig
}

func (s *CreateAIDBClusterRequest) GetManagementMode() *string {
	return s.ManagementMode
}

func (s *CreateAIDBClusterRequest) GetModelName() *string {
	return s.ModelName
}

func (s *CreateAIDBClusterRequest) GetModelSpace() *string {
	return s.ModelSpace
}

func (s *CreateAIDBClusterRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *CreateAIDBClusterRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateAIDBClusterRequest) GetPassword() *string {
	return s.Password
}

func (s *CreateAIDBClusterRequest) GetPayType() *string {
	return s.PayType
}

func (s *CreateAIDBClusterRequest) GetPeriod() *string {
	return s.Period
}

func (s *CreateAIDBClusterRequest) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *CreateAIDBClusterRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateAIDBClusterRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateAIDBClusterRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateAIDBClusterRequest) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateAIDBClusterRequest) GetStorageSpace() *int32 {
	return s.StorageSpace
}

func (s *CreateAIDBClusterRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *CreateAIDBClusterRequest) GetTimeSlices() []*CreateAIDBClusterRequestTimeSlices {
	return s.TimeSlices
}

func (s *CreateAIDBClusterRequest) GetUsedTime() *string {
	return s.UsedTime
}

func (s *CreateAIDBClusterRequest) GetVPCId() *string {
	return s.VPCId
}

func (s *CreateAIDBClusterRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateAIDBClusterRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateAIDBClusterRequest) SetAckAdmin(v string) *CreateAIDBClusterRequest {
	s.AckAdmin = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetAutoRenew(v string) *CreateAIDBClusterRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetAutoUseCoupon(v bool) *CreateAIDBClusterRequest {
	s.AutoUseCoupon = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetCapacity(v int64) *CreateAIDBClusterRequest {
	s.Capacity = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetClientToken(v string) *CreateAIDBClusterRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetContainerEnv(v map[string]*string) *CreateAIDBClusterRequest {
	s.ContainerEnv = v
	return s
}

func (s *CreateAIDBClusterRequest) SetCreatePublicEndpoint(v string) *CreateAIDBClusterRequest {
	s.CreatePublicEndpoint = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetDBClusterDescription(v string) *CreateAIDBClusterRequest {
	s.DBClusterDescription = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetDBClusterId(v string) *CreateAIDBClusterRequest {
	s.DBClusterId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetDBNodeClass(v string) *CreateAIDBClusterRequest {
	s.DBNodeClass = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetDeployForm(v string) *CreateAIDBClusterRequest {
	s.DeployForm = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetDirectCommand(v string) *CreateAIDBClusterRequest {
	s.DirectCommand = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetDisplayModelName(v string) *CreateAIDBClusterRequest {
	s.DisplayModelName = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetExtension(v string) *CreateAIDBClusterRequest {
	s.Extension = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetInferenceEngine(v string) *CreateAIDBClusterRequest {
	s.InferenceEngine = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetKubeClusterId(v string) *CreateAIDBClusterRequest {
	s.KubeClusterId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetKubeConfig(v string) *CreateAIDBClusterRequest {
	s.KubeConfig = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetKubeManagement(v string) *CreateAIDBClusterRequest {
	s.KubeManagement = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetKubeType(v string) *CreateAIDBClusterRequest {
	s.KubeType = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetKubernetesConfig(v string) *CreateAIDBClusterRequest {
	s.KubernetesConfig = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetManagementMode(v string) *CreateAIDBClusterRequest {
	s.ManagementMode = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetModelName(v string) *CreateAIDBClusterRequest {
	s.ModelName = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetModelSpace(v string) *CreateAIDBClusterRequest {
	s.ModelSpace = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetOwnerAccount(v string) *CreateAIDBClusterRequest {
	s.OwnerAccount = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetOwnerId(v int64) *CreateAIDBClusterRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetPassword(v string) *CreateAIDBClusterRequest {
	s.Password = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetPayType(v string) *CreateAIDBClusterRequest {
	s.PayType = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetPeriod(v string) *CreateAIDBClusterRequest {
	s.Period = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetPromotionCode(v string) *CreateAIDBClusterRequest {
	s.PromotionCode = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetRegionId(v string) *CreateAIDBClusterRequest {
	s.RegionId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetResourceOwnerAccount(v string) *CreateAIDBClusterRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetResourceOwnerId(v int64) *CreateAIDBClusterRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetSecurityGroupId(v string) *CreateAIDBClusterRequest {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetStorageSpace(v int32) *CreateAIDBClusterRequest {
	s.StorageSpace = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetStorageType(v string) *CreateAIDBClusterRequest {
	s.StorageType = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetTimeSlices(v []*CreateAIDBClusterRequestTimeSlices) *CreateAIDBClusterRequest {
	s.TimeSlices = v
	return s
}

func (s *CreateAIDBClusterRequest) SetUsedTime(v string) *CreateAIDBClusterRequest {
	s.UsedTime = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetVPCId(v string) *CreateAIDBClusterRequest {
	s.VPCId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetVSwitchId(v string) *CreateAIDBClusterRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateAIDBClusterRequest) SetZoneId(v string) *CreateAIDBClusterRequest {
	s.ZoneId = &v
	return s
}

func (s *CreateAIDBClusterRequest) Validate() error {
	if s.TimeSlices != nil {
		for _, item := range s.TimeSlices {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAIDBClusterRequestTimeSlices struct {
	// The start time of the task. Specify the time in the `YYYY-MM-DDThh:mm:ssZ` format. The time must be in UTC.
	//
	// example:
	//
	// 1758729600
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The end time of the query. The end time must be later than the start time. Specify the time in the `YYYY-MM-DDThh:mmZ` format. The time must be in UTC.
	//
	// example:
	//
	// 1758733200
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
}

func (s CreateAIDBClusterRequestTimeSlices) String() string {
	return dara.Prettify(s)
}

func (s CreateAIDBClusterRequestTimeSlices) GoString() string {
	return s.String()
}

func (s *CreateAIDBClusterRequestTimeSlices) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *CreateAIDBClusterRequestTimeSlices) GetEndTime() *int64 {
	return s.EndTime
}

func (s *CreateAIDBClusterRequestTimeSlices) SetBeginTime(v int64) *CreateAIDBClusterRequestTimeSlices {
	s.BeginTime = &v
	return s
}

func (s *CreateAIDBClusterRequestTimeSlices) SetEndTime(v int64) *CreateAIDBClusterRequestTimeSlices {
	s.EndTime = &v
	return s
}

func (s *CreateAIDBClusterRequestTimeSlices) Validate() error {
	return dara.Validate(s)
}
