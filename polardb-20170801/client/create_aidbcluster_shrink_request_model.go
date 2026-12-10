// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAIDBClusterShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAckAdmin(v string) *CreateAIDBClusterShrinkRequest
	GetAckAdmin() *string
	SetAutoRenew(v string) *CreateAIDBClusterShrinkRequest
	GetAutoRenew() *string
	SetAutoUseCoupon(v bool) *CreateAIDBClusterShrinkRequest
	GetAutoUseCoupon() *bool
	SetCapacity(v int64) *CreateAIDBClusterShrinkRequest
	GetCapacity() *int64
	SetClientToken(v string) *CreateAIDBClusterShrinkRequest
	GetClientToken() *string
	SetContainerEnvShrink(v string) *CreateAIDBClusterShrinkRequest
	GetContainerEnvShrink() *string
	SetCreatePublicEndpoint(v string) *CreateAIDBClusterShrinkRequest
	GetCreatePublicEndpoint() *string
	SetDBClusterDescription(v string) *CreateAIDBClusterShrinkRequest
	GetDBClusterDescription() *string
	SetDBClusterId(v string) *CreateAIDBClusterShrinkRequest
	GetDBClusterId() *string
	SetDBNodeClass(v string) *CreateAIDBClusterShrinkRequest
	GetDBNodeClass() *string
	SetDeployForm(v string) *CreateAIDBClusterShrinkRequest
	GetDeployForm() *string
	SetDirectCommand(v string) *CreateAIDBClusterShrinkRequest
	GetDirectCommand() *string
	SetDisplayModelName(v string) *CreateAIDBClusterShrinkRequest
	GetDisplayModelName() *string
	SetExtension(v string) *CreateAIDBClusterShrinkRequest
	GetExtension() *string
	SetInferenceEngine(v string) *CreateAIDBClusterShrinkRequest
	GetInferenceEngine() *string
	SetKubeClusterId(v string) *CreateAIDBClusterShrinkRequest
	GetKubeClusterId() *string
	SetKubeConfig(v string) *CreateAIDBClusterShrinkRequest
	GetKubeConfig() *string
	SetKubeManagement(v string) *CreateAIDBClusterShrinkRequest
	GetKubeManagement() *string
	SetKubeType(v string) *CreateAIDBClusterShrinkRequest
	GetKubeType() *string
	SetKubernetesConfig(v string) *CreateAIDBClusterShrinkRequest
	GetKubernetesConfig() *string
	SetManagementMode(v string) *CreateAIDBClusterShrinkRequest
	GetManagementMode() *string
	SetModelName(v string) *CreateAIDBClusterShrinkRequest
	GetModelName() *string
	SetModelSpace(v string) *CreateAIDBClusterShrinkRequest
	GetModelSpace() *string
	SetOwnerAccount(v string) *CreateAIDBClusterShrinkRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *CreateAIDBClusterShrinkRequest
	GetOwnerId() *int64
	SetPassword(v string) *CreateAIDBClusterShrinkRequest
	GetPassword() *string
	SetPayType(v string) *CreateAIDBClusterShrinkRequest
	GetPayType() *string
	SetPeriod(v string) *CreateAIDBClusterShrinkRequest
	GetPeriod() *string
	SetPromotionCode(v string) *CreateAIDBClusterShrinkRequest
	GetPromotionCode() *string
	SetRegionId(v string) *CreateAIDBClusterShrinkRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *CreateAIDBClusterShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateAIDBClusterShrinkRequest
	GetResourceOwnerId() *int64
	SetSecurityGroupId(v string) *CreateAIDBClusterShrinkRequest
	GetSecurityGroupId() *string
	SetStorageSpace(v int32) *CreateAIDBClusterShrinkRequest
	GetStorageSpace() *int32
	SetStorageType(v string) *CreateAIDBClusterShrinkRequest
	GetStorageType() *string
	SetTimeSlices(v []*CreateAIDBClusterShrinkRequestTimeSlices) *CreateAIDBClusterShrinkRequest
	GetTimeSlices() []*CreateAIDBClusterShrinkRequestTimeSlices
	SetUsedTime(v string) *CreateAIDBClusterShrinkRequest
	GetUsedTime() *string
	SetVPCId(v string) *CreateAIDBClusterShrinkRequest
	GetVPCId() *string
	SetVSwitchId(v string) *CreateAIDBClusterShrinkRequest
	GetVSwitchId() *string
	SetZoneId(v string) *CreateAIDBClusterShrinkRequest
	GetZoneId() *string
}

type CreateAIDBClusterShrinkRequest struct {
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
	ContainerEnvShrink *string `json:"ContainerEnv,omitempty" xml:"ContainerEnv,omitempty"`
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
	TimeSlices []*CreateAIDBClusterShrinkRequestTimeSlices `json:"TimeSlices,omitempty" xml:"TimeSlices,omitempty" type:"Repeated"`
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

func (s CreateAIDBClusterShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAIDBClusterShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAIDBClusterShrinkRequest) GetAckAdmin() *string {
	return s.AckAdmin
}

func (s *CreateAIDBClusterShrinkRequest) GetAutoRenew() *string {
	return s.AutoRenew
}

func (s *CreateAIDBClusterShrinkRequest) GetAutoUseCoupon() *bool {
	return s.AutoUseCoupon
}

func (s *CreateAIDBClusterShrinkRequest) GetCapacity() *int64 {
	return s.Capacity
}

func (s *CreateAIDBClusterShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAIDBClusterShrinkRequest) GetContainerEnvShrink() *string {
	return s.ContainerEnvShrink
}

func (s *CreateAIDBClusterShrinkRequest) GetCreatePublicEndpoint() *string {
	return s.CreatePublicEndpoint
}

func (s *CreateAIDBClusterShrinkRequest) GetDBClusterDescription() *string {
	return s.DBClusterDescription
}

func (s *CreateAIDBClusterShrinkRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *CreateAIDBClusterShrinkRequest) GetDBNodeClass() *string {
	return s.DBNodeClass
}

func (s *CreateAIDBClusterShrinkRequest) GetDeployForm() *string {
	return s.DeployForm
}

func (s *CreateAIDBClusterShrinkRequest) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *CreateAIDBClusterShrinkRequest) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *CreateAIDBClusterShrinkRequest) GetExtension() *string {
	return s.Extension
}

func (s *CreateAIDBClusterShrinkRequest) GetInferenceEngine() *string {
	return s.InferenceEngine
}

func (s *CreateAIDBClusterShrinkRequest) GetKubeClusterId() *string {
	return s.KubeClusterId
}

func (s *CreateAIDBClusterShrinkRequest) GetKubeConfig() *string {
	return s.KubeConfig
}

func (s *CreateAIDBClusterShrinkRequest) GetKubeManagement() *string {
	return s.KubeManagement
}

func (s *CreateAIDBClusterShrinkRequest) GetKubeType() *string {
	return s.KubeType
}

func (s *CreateAIDBClusterShrinkRequest) GetKubernetesConfig() *string {
	return s.KubernetesConfig
}

func (s *CreateAIDBClusterShrinkRequest) GetManagementMode() *string {
	return s.ManagementMode
}

func (s *CreateAIDBClusterShrinkRequest) GetModelName() *string {
	return s.ModelName
}

func (s *CreateAIDBClusterShrinkRequest) GetModelSpace() *string {
	return s.ModelSpace
}

func (s *CreateAIDBClusterShrinkRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *CreateAIDBClusterShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateAIDBClusterShrinkRequest) GetPassword() *string {
	return s.Password
}

func (s *CreateAIDBClusterShrinkRequest) GetPayType() *string {
	return s.PayType
}

func (s *CreateAIDBClusterShrinkRequest) GetPeriod() *string {
	return s.Period
}

func (s *CreateAIDBClusterShrinkRequest) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *CreateAIDBClusterShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateAIDBClusterShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateAIDBClusterShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateAIDBClusterShrinkRequest) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateAIDBClusterShrinkRequest) GetStorageSpace() *int32 {
	return s.StorageSpace
}

func (s *CreateAIDBClusterShrinkRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *CreateAIDBClusterShrinkRequest) GetTimeSlices() []*CreateAIDBClusterShrinkRequestTimeSlices {
	return s.TimeSlices
}

func (s *CreateAIDBClusterShrinkRequest) GetUsedTime() *string {
	return s.UsedTime
}

func (s *CreateAIDBClusterShrinkRequest) GetVPCId() *string {
	return s.VPCId
}

func (s *CreateAIDBClusterShrinkRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateAIDBClusterShrinkRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateAIDBClusterShrinkRequest) SetAckAdmin(v string) *CreateAIDBClusterShrinkRequest {
	s.AckAdmin = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetAutoRenew(v string) *CreateAIDBClusterShrinkRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetAutoUseCoupon(v bool) *CreateAIDBClusterShrinkRequest {
	s.AutoUseCoupon = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetCapacity(v int64) *CreateAIDBClusterShrinkRequest {
	s.Capacity = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetClientToken(v string) *CreateAIDBClusterShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetContainerEnvShrink(v string) *CreateAIDBClusterShrinkRequest {
	s.ContainerEnvShrink = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetCreatePublicEndpoint(v string) *CreateAIDBClusterShrinkRequest {
	s.CreatePublicEndpoint = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetDBClusterDescription(v string) *CreateAIDBClusterShrinkRequest {
	s.DBClusterDescription = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetDBClusterId(v string) *CreateAIDBClusterShrinkRequest {
	s.DBClusterId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetDBNodeClass(v string) *CreateAIDBClusterShrinkRequest {
	s.DBNodeClass = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetDeployForm(v string) *CreateAIDBClusterShrinkRequest {
	s.DeployForm = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetDirectCommand(v string) *CreateAIDBClusterShrinkRequest {
	s.DirectCommand = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetDisplayModelName(v string) *CreateAIDBClusterShrinkRequest {
	s.DisplayModelName = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetExtension(v string) *CreateAIDBClusterShrinkRequest {
	s.Extension = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetInferenceEngine(v string) *CreateAIDBClusterShrinkRequest {
	s.InferenceEngine = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetKubeClusterId(v string) *CreateAIDBClusterShrinkRequest {
	s.KubeClusterId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetKubeConfig(v string) *CreateAIDBClusterShrinkRequest {
	s.KubeConfig = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetKubeManagement(v string) *CreateAIDBClusterShrinkRequest {
	s.KubeManagement = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetKubeType(v string) *CreateAIDBClusterShrinkRequest {
	s.KubeType = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetKubernetesConfig(v string) *CreateAIDBClusterShrinkRequest {
	s.KubernetesConfig = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetManagementMode(v string) *CreateAIDBClusterShrinkRequest {
	s.ManagementMode = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetModelName(v string) *CreateAIDBClusterShrinkRequest {
	s.ModelName = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetModelSpace(v string) *CreateAIDBClusterShrinkRequest {
	s.ModelSpace = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetOwnerAccount(v string) *CreateAIDBClusterShrinkRequest {
	s.OwnerAccount = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetOwnerId(v int64) *CreateAIDBClusterShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetPassword(v string) *CreateAIDBClusterShrinkRequest {
	s.Password = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetPayType(v string) *CreateAIDBClusterShrinkRequest {
	s.PayType = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetPeriod(v string) *CreateAIDBClusterShrinkRequest {
	s.Period = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetPromotionCode(v string) *CreateAIDBClusterShrinkRequest {
	s.PromotionCode = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetRegionId(v string) *CreateAIDBClusterShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetResourceOwnerAccount(v string) *CreateAIDBClusterShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetResourceOwnerId(v int64) *CreateAIDBClusterShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetSecurityGroupId(v string) *CreateAIDBClusterShrinkRequest {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetStorageSpace(v int32) *CreateAIDBClusterShrinkRequest {
	s.StorageSpace = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetStorageType(v string) *CreateAIDBClusterShrinkRequest {
	s.StorageType = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetTimeSlices(v []*CreateAIDBClusterShrinkRequestTimeSlices) *CreateAIDBClusterShrinkRequest {
	s.TimeSlices = v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetUsedTime(v string) *CreateAIDBClusterShrinkRequest {
	s.UsedTime = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetVPCId(v string) *CreateAIDBClusterShrinkRequest {
	s.VPCId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetVSwitchId(v string) *CreateAIDBClusterShrinkRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) SetZoneId(v string) *CreateAIDBClusterShrinkRequest {
	s.ZoneId = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequest) Validate() error {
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

type CreateAIDBClusterShrinkRequestTimeSlices struct {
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

func (s CreateAIDBClusterShrinkRequestTimeSlices) String() string {
	return dara.Prettify(s)
}

func (s CreateAIDBClusterShrinkRequestTimeSlices) GoString() string {
	return s.String()
}

func (s *CreateAIDBClusterShrinkRequestTimeSlices) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *CreateAIDBClusterShrinkRequestTimeSlices) GetEndTime() *int64 {
	return s.EndTime
}

func (s *CreateAIDBClusterShrinkRequestTimeSlices) SetBeginTime(v int64) *CreateAIDBClusterShrinkRequestTimeSlices {
	s.BeginTime = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequestTimeSlices) SetEndTime(v int64) *CreateAIDBClusterShrinkRequestTimeSlices {
	s.EndTime = &v
	return s
}

func (s *CreateAIDBClusterShrinkRequestTimeSlices) Validate() error {
	return dara.Validate(s)
}
