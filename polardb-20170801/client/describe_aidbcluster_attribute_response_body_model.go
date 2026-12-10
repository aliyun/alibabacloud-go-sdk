// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAIDBClusterAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAiNodeType(v string) *DescribeAIDBClusterAttributeResponseBody
	GetAiNodeType() *string
	SetApiKey(v string) *DescribeAIDBClusterAttributeResponseBody
	GetApiKey() *string
	SetBaseModelName(v string) *DescribeAIDBClusterAttributeResponseBody
	GetBaseModelName() *string
	SetCommand(v string) *DescribeAIDBClusterAttributeResponseBody
	GetCommand() *string
	SetContainerEnv(v map[string]*string) *DescribeAIDBClusterAttributeResponseBody
	GetContainerEnv() map[string]*string
	SetCreationTime(v string) *DescribeAIDBClusterAttributeResponseBody
	GetCreationTime() *string
	SetCurrentCapacity(v int64) *DescribeAIDBClusterAttributeResponseBody
	GetCurrentCapacity() *int64
	SetCustomModelName(v string) *DescribeAIDBClusterAttributeResponseBody
	GetCustomModelName() *string
	SetCustomOssBucketName(v string) *DescribeAIDBClusterAttributeResponseBody
	GetCustomOssBucketName() *string
	SetCustomOssBucketPath(v string) *DescribeAIDBClusterAttributeResponseBody
	GetCustomOssBucketPath() *string
	SetCustomOssPath(v string) *DescribeAIDBClusterAttributeResponseBody
	GetCustomOssPath() *string
	SetDBClusterDescription(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDBClusterDescription() *string
	SetDBClusterId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDBClusterId() *string
	SetDBClusterStatus(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDBClusterStatus() *string
	SetDBInstanceStatusDesc(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDBInstanceStatusDesc() *string
	SetDBNodes(v []*DescribeAIDBClusterAttributeResponseBodyDBNodes) *DescribeAIDBClusterAttributeResponseBody
	GetDBNodes() []*DescribeAIDBClusterAttributeResponseBodyDBNodes
	SetDBVersion(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDBVersion() *string
	SetDedicatedHostModel(v bool) *DescribeAIDBClusterAttributeResponseBody
	GetDedicatedHostModel() *bool
	SetDeployForm(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDeployForm() *string
	SetDirectCommand(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDirectCommand() *string
	SetDisplayModelName(v string) *DescribeAIDBClusterAttributeResponseBody
	GetDisplayModelName() *string
	SetEcsSecurityGroupId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetEcsSecurityGroupId() *string
	SetEndpointList(v []*DescribeAIDBClusterAttributeResponseBodyEndpointList) *DescribeAIDBClusterAttributeResponseBody
	GetEndpointList() []*DescribeAIDBClusterAttributeResponseBodyEndpointList
	SetEngineMetricCollectEnabled(v bool) *DescribeAIDBClusterAttributeResponseBody
	GetEngineMetricCollectEnabled() *bool
	SetExpireTime(v string) *DescribeAIDBClusterAttributeResponseBody
	GetExpireTime() *string
	SetExpired(v bool) *DescribeAIDBClusterAttributeResponseBody
	GetExpired() *bool
	SetGatewayId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetGatewayId() *string
	SetGpuMetricCollectEnabled(v bool) *DescribeAIDBClusterAttributeResponseBody
	GetGpuMetricCollectEnabled() *bool
	SetImageName(v string) *DescribeAIDBClusterAttributeResponseBody
	GetImageName() *string
	SetInferenceEngine(v string) *DescribeAIDBClusterAttributeResponseBody
	GetInferenceEngine() *string
	SetInternalIp(v string) *DescribeAIDBClusterAttributeResponseBody
	GetInternalIp() *string
	SetItems(v []*DescribeAIDBClusterAttributeResponseBodyItems) *DescribeAIDBClusterAttributeResponseBody
	GetItems() []*DescribeAIDBClusterAttributeResponseBodyItems
	SetKVCacheInstanceId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetKVCacheInstanceId() *string
	SetKubeClusterId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetKubeClusterId() *string
	SetLockMode(v string) *DescribeAIDBClusterAttributeResponseBody
	GetLockMode() *string
	SetMaxQPM(v string) *DescribeAIDBClusterAttributeResponseBody
	GetMaxQPM() *string
	SetMaxTPM(v string) *DescribeAIDBClusterAttributeResponseBody
	GetMaxTPM() *string
	SetModelId(v interface{}) *DescribeAIDBClusterAttributeResponseBody
	GetModelId() interface{}
	SetModelName(v string) *DescribeAIDBClusterAttributeResponseBody
	GetModelName() *string
	SetModelParams(v map[string]interface{}) *DescribeAIDBClusterAttributeResponseBody
	GetModelParams() map[string]interface{}
	SetModelSpaceName(v string) *DescribeAIDBClusterAttributeResponseBody
	GetModelSpaceName() *string
	SetModelType(v string) *DescribeAIDBClusterAttributeResponseBody
	GetModelType() *string
	SetOssPath(v string) *DescribeAIDBClusterAttributeResponseBody
	GetOssPath() *string
	SetPayType(v string) *DescribeAIDBClusterAttributeResponseBody
	GetPayType() *string
	SetPfsInstanceId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetPfsInstanceId() *string
	SetPfsPath(v string) *DescribeAIDBClusterAttributeResponseBody
	GetPfsPath() *string
	SetPreviousCustomOssPath(v string) *DescribeAIDBClusterAttributeResponseBody
	GetPreviousCustomOssPath() *string
	SetPublicIp(v string) *DescribeAIDBClusterAttributeResponseBody
	GetPublicIp() *string
	SetPublicWeightId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetPublicWeightId() *string
	SetRegionId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetRegionId() *string
	SetRequestId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetRequestId() *string
	SetRunType(v string) *DescribeAIDBClusterAttributeResponseBody
	GetRunType() *string
	SetSecurityIPGroups(v []*DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) *DescribeAIDBClusterAttributeResponseBody
	GetSecurityIPGroups() []*DescribeAIDBClusterAttributeResponseBodySecurityIPGroups
	SetSource(v string) *DescribeAIDBClusterAttributeResponseBody
	GetSource() *string
	SetStorageType(v string) *DescribeAIDBClusterAttributeResponseBody
	GetStorageType() *string
	SetSupportedApis(v []*DescribeAIDBClusterAttributeResponseBodySupportedApis) *DescribeAIDBClusterAttributeResponseBody
	GetSupportedApis() []*DescribeAIDBClusterAttributeResponseBodySupportedApis
	SetTimeSlicesInfo(v *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo) *DescribeAIDBClusterAttributeResponseBody
	GetTimeSlicesInfo() *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo
	SetTimeSlicesType(v string) *DescribeAIDBClusterAttributeResponseBody
	GetTimeSlicesType() *string
	SetVPCId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetVPCId() *string
	SetVSwitchId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetVSwitchId() *string
	SetVnodeKubernetesConfig(v *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) *DescribeAIDBClusterAttributeResponseBody
	GetVnodeKubernetesConfig() *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig
	SetVolumes(v []*DescribeAIDBClusterAttributeResponseBodyVolumes) *DescribeAIDBClusterAttributeResponseBody
	GetVolumes() []*DescribeAIDBClusterAttributeResponseBodyVolumes
	SetZoneId(v string) *DescribeAIDBClusterAttributeResponseBody
	GetZoneId() *string
	SetZoneIds(v string) *DescribeAIDBClusterAttributeResponseBody
	GetZoneIds() *string
}

type DescribeAIDBClusterAttributeResponseBody struct {
	// The node type. Valid values:
	//
	// - **vnode**: ACK-managed.
	//
	// - **container**: logon-enabled container.
	//
	// - **maas**: model service.
	//
	// example:
	//
	// vnode
	AiNodeType *string `json:"AiNodeType,omitempty" xml:"AiNodeType,omitempty"`
	// The API key.
	//
	// example:
	//
	// example-api-key-123456
	ApiKey *string `json:"ApiKey,omitempty" xml:"ApiKey,omitempty"`
	// The name of the registered foundation model.
	//
	// example:
	//
	// qwen3-32b
	BaseModelName *string `json:"BaseModelName,omitempty" xml:"BaseModelName,omitempty"`
	// The startup command currently used by the model service.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The container environment variable dictionary. The case of business keys and the nested JSON value types are preserved.
	ContainerEnv map[string]*string `json:"ContainerEnv,omitempty" xml:"ContainerEnv,omitempty"`
	// The time when the cluster was created. The time is displayed in ISO 8601 format in UTC (YYYY-MM-DDTHH:mm:ssZ).
	//
	// example:
	//
	// 2020-08-14T05:58:42Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The current measured model capacity of the instance. The abstract capacity unit is 1000, which is equivalent to one L20N card.
	//
	// example:
	//
	// 8000
	CurrentCapacity *int64 `json:"CurrentCapacity,omitempty" xml:"CurrentCapacity,omitempty"`
	// The registered asset name of the custom model.
	//
	// example:
	//
	// Qwen3-32B
	CustomModelName *string `json:"CustomModelName,omitempty" xml:"CustomModelName,omitempty"`
	// The name of the OSS bucket for weights.
	//
	// example:
	//
	// model-bucket
	CustomOssBucketName *string `json:"CustomOssBucketName,omitempty" xml:"CustomOssBucketName,omitempty"`
	// The path within the OSS bucket for weights.
	//
	// example:
	//
	// /models/qwen3
	CustomOssBucketPath *string `json:"CustomOssBucketPath,omitempty" xml:"CustomOssBucketPath,omitempty"`
	// The custom model OSS path currently used by the instance.
	//
	// example:
	//
	// /my-model-bucket/models/qwen3
	CustomOssPath *string `json:"CustomOssPath,omitempty" xml:"CustomOssPath,omitempty"`
	// The cluster description. Fuzzy match is supported.
	//
	// example:
	//
	// test
	DBClusterDescription *string `json:"DBClusterDescription,omitempty" xml:"DBClusterDescription,omitempty"`
	// The cluster ID.
	//
	// example:
	//
	// pc-**************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The cluster status. Valid values:
	//
	// - **Creating**: The cluster is being created.
	//
	// - **Running**: The cluster is running.
	//
	// - **Deleting**: The cluster is being released.
	//
	// - **DBNodeCreating**: Nodes are being added.
	//
	// - **DBNodeDeleting**: Nodes are being deleted.
	//
	// - **ClassChanging**: The node specifications are being changed.
	//
	// - **Deleted**: The cluster is released.
	//
	// example:
	//
	// Running
	DBClusterStatus *string `json:"DBClusterStatus,omitempty" xml:"DBClusterStatus,omitempty"`
	// The database instance status description. ACTIVATION indicates that the instance is running.
	//
	// example:
	//
	// ACTIVATION
	DBInstanceStatusDesc *string `json:"DBInstanceStatusDesc,omitempty" xml:"DBInstanceStatusDesc,omitempty"`
	// The details of the node information.
	DBNodes []*DescribeAIDBClusterAttributeResponseBodyDBNodes `json:"DBNodes,omitempty" xml:"DBNodes,omitempty" type:"Repeated"`
	// The cluster version. Valid values:
	//
	// - **1.0**
	//
	// - **2.0**
	//
	// - **3.0**
	//
	// example:
	//
	// 1.0
	DBVersion *string `json:"DBVersion,omitempty" xml:"DBVersion,omitempty"`
	// Indicates whether the dedicated host mode is used.
	//
	// example:
	//
	// true
	DedicatedHostModel *bool `json:"DedicatedHostModel,omitempty" xml:"DedicatedHostModel,omitempty"`
	// The deployment mode. Valid values: shared or dedicated. This field is independent of the ModelType asset type.
	//
	// example:
	//
	// dedicated
	DeployForm *string `json:"DeployForm,omitempty" xml:"DeployForm,omitempty"`
	// The direct startup command registered for the dedicated model.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The current client-facing invocation name of the model instance.
	//
	// example:
	//
	// PFC
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// The ID of the security group.
	//
	// example:
	//
	// sg-xxxxxx
	EcsSecurityGroupId *string `json:"EcsSecurityGroupId,omitempty" xml:"EcsSecurityGroupId,omitempty"`
	// The list of network endpoint addresses of the instance.
	EndpointList []*DescribeAIDBClusterAttributeResponseBodyEndpointList `json:"EndpointList,omitempty" xml:"EndpointList,omitempty" type:"Repeated"`
	// Indicates whether engine metric collection is enabled. This field is not returned if the status is unknown.
	//
	// example:
	//
	// true
	EngineMetricCollectEnabled *bool `json:"EngineMetricCollectEnabled,omitempty" xml:"EngineMetricCollectEnabled,omitempty"`
	// The expiration time of the cluster.
	//
	// > A specific value is returned only for clusters whose billing method is **Prepaid*	- (subscription). For **Postpaid*	- (pay-as-you-go) clusters, an empty value is returned.
	//
	// The time is displayed in ISO 8601 format in UTC (YYYY-MM-DDTHH:mm:ssZ).
	//
	// example:
	//
	// 2020-11-14T16:00:00Z
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// Indicates whether the cluster has expired. Valid values:
	//
	// - **true**
	//
	// - **false**
	//
	// example:
	//
	// false
	Expired *bool `json:"Expired,omitempty" xml:"Expired,omitempty"`
	// The AI gateway instance ID.
	//
	// example:
	//
	// pg-2ze24rr575j5b18cg
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// Indicates whether GPU metric collection is enabled. This field is not returned if the status is unknown.
	//
	// example:
	//
	// true
	GpuMetricCollectEnabled *bool `json:"GpuMetricCollectEnabled,omitempty" xml:"GpuMetricCollectEnabled,omitempty"`
	// The current running image of the single model. This field is empty if the image cannot be determined.
	//
	// example:
	//
	// registry.example.com/customer/model:v1
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The model inference engine.
	//
	// example:
	//
	// sglang
	InferenceEngine *string `json:"InferenceEngine,omitempty" xml:"InferenceEngine,omitempty"`
	// The internal IP address.
	//
	// example:
	//
	// 10.*.*.72
	InternalIp *string `json:"InternalIp,omitempty" xml:"InternalIp,omitempty"`
	// The list of models returned in the space view, or the list of worker nodes returned in the single model view.
	Items []*DescribeAIDBClusterAttributeResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The ID of the KVCache instance.
	//
	// example:
	//
	// pkv-xxxxx
	KVCacheInstanceId *string `json:"KVCacheInstanceId,omitempty" xml:"KVCacheInstanceId,omitempty"`
	// The ACK cluster ID.
	//
	// example:
	//
	// ack-example-cluster-id
	KubeClusterId *string `json:"KubeClusterId,omitempty" xml:"KubeClusterId,omitempty"`
	// The lock mode of the instance. Valid value: **lock**, which indicates that the instance has automatically expired or has an overdue payment.
	//
	// example:
	//
	// Unlock
	LockMode *string `json:"LockMode,omitempty" xml:"LockMode,omitempty"`
	// The maximum number of requests per minute.
	//
	// example:
	//
	// 20
	MaxQPM *string `json:"MaxQPM,omitempty" xml:"MaxQPM,omitempty"`
	// The maximum number of tokens allowed per minute.
	//
	// example:
	//
	// 10000
	MaxTPM *string `json:"MaxTPM,omitempty" xml:"MaxTPM,omitempty"`
	// The valid registration ID of the custom model. This parameter is empty for public models or when the ID is unknown.
	//
	// example:
	//
	// 35
	ModelId interface{} `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The model name.
	//
	// example:
	//
	// Qwen3-Embedding-8B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model parameter dictionary. The case of business keys and the nested JSON value types are preserved.
	//
	// example:
	//
	// {"--context-length":"32768"}
	ModelParams map[string]interface{} `json:"ModelParams,omitempty" xml:"ModelParams,omitempty"`
	// The name of the space to which the model belongs.
	//
	// example:
	//
	// my-model-space
	ModelSpaceName *string `json:"ModelSpaceName,omitempty" xml:"ModelSpaceName,omitempty"`
	// The model type.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The OSS weight path of the model.
	//
	// example:
	//
	// /model-bucket/models/qwen3
	OssPath *string `json:"OssPath,omitempty" xml:"OssPath,omitempty"`
	// The billing method. Valid values:
	//
	// - **Postpaid**: pay-as-you-go.
	//
	// - **Prepaid**: subscription.
	//
	// example:
	//
	// Postpaid
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The ID of the PFS instance for the weight source.
	//
	// example:
	//
	// pfs-example
	PfsInstanceId *string `json:"PfsInstanceId,omitempty" xml:"PfsInstanceId,omitempty"`
	// The absolute path of the weights in PFS.
	//
	// example:
	//
	// /weights/qwen3
	PfsPath *string `json:"PfsPath,omitempty" xml:"PfsPath,omitempty"`
	// The custom model OSS path used before the last change.
	//
	// example:
	//
	// /my-model-bucket/models/qwen2
	PreviousCustomOssPath *string `json:"PreviousCustomOssPath,omitempty" xml:"PreviousCustomOssPath,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// 8.xxx.xxx.xxx
	PublicIp *string `json:"PublicIp,omitempty" xml:"PublicIp,omitempty"`
	// The identifier of the public weight model.
	//
	// example:
	//
	// qwen3-32b
	PublicWeightId *string `json:"PublicWeightId,omitempty" xml:"PublicWeightId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EBEAA83D-1734-42E3-85E3-E25F6E******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The architecture type. Valid values:
	//
	// - **container**: AI container.
	//
	// - **ainode**: AI node.
	//
	// example:
	//
	// container
	RunType *string `json:"RunType,omitempty" xml:"RunType,omitempty"`
	// The IP address whitelist groups of the model instance.
	SecurityIPGroups []*DescribeAIDBClusterAttributeResponseBodySecurityIPGroups `json:"SecurityIPGroups,omitempty" xml:"SecurityIPGroups,omitempty" type:"Repeated"`
	// The weight source. Valid values: oss, pfs, or public.
	//
	// example:
	//
	// pfs
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The storage type. Valid values for Enterprise Edition:
	//
	// - **PSL5**
	//
	// - **PSL4**
	//
	// Valid values for Standard Edition:
	//
	// - **ESSDPL0**
	//
	// - **ESSDPL1**
	//
	// - **ESSDPL2**
	//
	// - **ESSDPL3**
	//
	// - **ESSDAUTOPL**
	//
	// example:
	//
	// essdpl1
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The list of APIs supported by the model.
	SupportedApis []*DescribeAIDBClusterAttributeResponseBodySupportedApis `json:"SupportedApis,omitempty" xml:"SupportedApis,omitempty" type:"Repeated"`
	// The time slice configuration for pay-as-you-go billing.
	TimeSlicesInfo *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo `json:"TimeSlicesInfo,omitempty" xml:"TimeSlicesInfo,omitempty" type:"Struct"`
	// The cycle type of the time slice configuration, such as daily. This field represents the name of the cycle type, not a date or timestamp, and is not subject to time zones or time formats.
	//
	// example:
	//
	// daily
	TimeSlicesType *string `json:"TimeSlicesType,omitempty" xml:"TimeSlicesType,omitempty"`
	// The ID of the virtual private cloud (VPC) specified for zone switching.
	//
	// example:
	//
	// vpc-*******************
	VPCId *string `json:"VPCId,omitempty" xml:"VPCId,omitempty"`
	// The vSwitch ID.
	//
	// > If VPCId is specified, VSwitchId is required.
	//
	// example:
	//
	// vsw-*********************
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The Kubernetes configuration of the virtual node.
	VnodeKubernetesConfig *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig `json:"VnodeKubernetesConfig,omitempty" xml:"VnodeKubernetesConfig,omitempty" type:"Struct"`
	// The list of data cloud disks.
	Volumes []*DescribeAIDBClusterAttributeResponseBodyVolumes `json:"Volumes,omitempty" xml:"Volumes,omitempty" type:"Repeated"`
	// The zone ID of the PolarDB cluster node.
	//
	// example:
	//
	// cn-hangzhou-d
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-i,cn-hangzhou-g
	ZoneIds *string `json:"ZoneIds,omitempty" xml:"ZoneIds,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetAiNodeType() *string {
	return s.AiNodeType
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetApiKey() *string {
	return s.ApiKey
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetBaseModelName() *string {
	return s.BaseModelName
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetCommand() *string {
	return s.Command
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetContainerEnv() map[string]*string {
	return s.ContainerEnv
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetCurrentCapacity() *int64 {
	return s.CurrentCapacity
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetCustomModelName() *string {
	return s.CustomModelName
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetCustomOssBucketName() *string {
	return s.CustomOssBucketName
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetCustomOssBucketPath() *string {
	return s.CustomOssBucketPath
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetCustomOssPath() *string {
	return s.CustomOssPath
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDBClusterDescription() *string {
	return s.DBClusterDescription
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDBClusterStatus() *string {
	return s.DBClusterStatus
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDBInstanceStatusDesc() *string {
	return s.DBInstanceStatusDesc
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDBNodes() []*DescribeAIDBClusterAttributeResponseBodyDBNodes {
	return s.DBNodes
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDBVersion() *string {
	return s.DBVersion
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDedicatedHostModel() *bool {
	return s.DedicatedHostModel
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDeployForm() *string {
	return s.DeployForm
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetEcsSecurityGroupId() *string {
	return s.EcsSecurityGroupId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetEndpointList() []*DescribeAIDBClusterAttributeResponseBodyEndpointList {
	return s.EndpointList
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetEngineMetricCollectEnabled() *bool {
	return s.EngineMetricCollectEnabled
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetExpired() *bool {
	return s.Expired
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetGpuMetricCollectEnabled() *bool {
	return s.GpuMetricCollectEnabled
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetInferenceEngine() *string {
	return s.InferenceEngine
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetInternalIp() *string {
	return s.InternalIp
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetItems() []*DescribeAIDBClusterAttributeResponseBodyItems {
	return s.Items
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetKVCacheInstanceId() *string {
	return s.KVCacheInstanceId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetKubeClusterId() *string {
	return s.KubeClusterId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetLockMode() *string {
	return s.LockMode
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetMaxQPM() *string {
	return s.MaxQPM
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetMaxTPM() *string {
	return s.MaxTPM
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetModelId() interface{} {
	return s.ModelId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetModelName() *string {
	return s.ModelName
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetModelParams() map[string]interface{} {
	return s.ModelParams
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetModelSpaceName() *string {
	return s.ModelSpaceName
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetModelType() *string {
	return s.ModelType
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetOssPath() *string {
	return s.OssPath
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetPayType() *string {
	return s.PayType
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetPfsInstanceId() *string {
	return s.PfsInstanceId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetPfsPath() *string {
	return s.PfsPath
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetPreviousCustomOssPath() *string {
	return s.PreviousCustomOssPath
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetPublicIp() *string {
	return s.PublicIp
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetPublicWeightId() *string {
	return s.PublicWeightId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetRunType() *string {
	return s.RunType
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetSecurityIPGroups() []*DescribeAIDBClusterAttributeResponseBodySecurityIPGroups {
	return s.SecurityIPGroups
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetSource() *string {
	return s.Source
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetSupportedApis() []*DescribeAIDBClusterAttributeResponseBodySupportedApis {
	return s.SupportedApis
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetTimeSlicesInfo() *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo {
	return s.TimeSlicesInfo
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetTimeSlicesType() *string {
	return s.TimeSlicesType
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetVPCId() *string {
	return s.VPCId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetVnodeKubernetesConfig() *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig {
	return s.VnodeKubernetesConfig
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetVolumes() []*DescribeAIDBClusterAttributeResponseBodyVolumes {
	return s.Volumes
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeAIDBClusterAttributeResponseBody) GetZoneIds() *string {
	return s.ZoneIds
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetAiNodeType(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.AiNodeType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetApiKey(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ApiKey = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetBaseModelName(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.BaseModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetCommand(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.Command = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetContainerEnv(v map[string]*string) *DescribeAIDBClusterAttributeResponseBody {
	s.ContainerEnv = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetCreationTime(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.CreationTime = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetCurrentCapacity(v int64) *DescribeAIDBClusterAttributeResponseBody {
	s.CurrentCapacity = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetCustomModelName(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.CustomModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetCustomOssBucketName(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.CustomOssBucketName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetCustomOssBucketPath(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.CustomOssBucketPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetCustomOssPath(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.CustomOssPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDBClusterDescription(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DBClusterDescription = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDBClusterId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DBClusterId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDBClusterStatus(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DBClusterStatus = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDBInstanceStatusDesc(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DBInstanceStatusDesc = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDBNodes(v []*DescribeAIDBClusterAttributeResponseBodyDBNodes) *DescribeAIDBClusterAttributeResponseBody {
	s.DBNodes = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDBVersion(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DBVersion = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDedicatedHostModel(v bool) *DescribeAIDBClusterAttributeResponseBody {
	s.DedicatedHostModel = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDeployForm(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DeployForm = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDirectCommand(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DirectCommand = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetDisplayModelName(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.DisplayModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetEcsSecurityGroupId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.EcsSecurityGroupId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetEndpointList(v []*DescribeAIDBClusterAttributeResponseBodyEndpointList) *DescribeAIDBClusterAttributeResponseBody {
	s.EndpointList = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetEngineMetricCollectEnabled(v bool) *DescribeAIDBClusterAttributeResponseBody {
	s.EngineMetricCollectEnabled = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetExpireTime(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ExpireTime = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetExpired(v bool) *DescribeAIDBClusterAttributeResponseBody {
	s.Expired = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetGatewayId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.GatewayId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetGpuMetricCollectEnabled(v bool) *DescribeAIDBClusterAttributeResponseBody {
	s.GpuMetricCollectEnabled = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetImageName(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ImageName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetInferenceEngine(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.InferenceEngine = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetInternalIp(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.InternalIp = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetItems(v []*DescribeAIDBClusterAttributeResponseBodyItems) *DescribeAIDBClusterAttributeResponseBody {
	s.Items = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetKVCacheInstanceId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.KVCacheInstanceId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetKubeClusterId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.KubeClusterId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetLockMode(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.LockMode = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetMaxQPM(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.MaxQPM = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetMaxTPM(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.MaxTPM = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetModelId(v interface{}) *DescribeAIDBClusterAttributeResponseBody {
	s.ModelId = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetModelName(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetModelParams(v map[string]interface{}) *DescribeAIDBClusterAttributeResponseBody {
	s.ModelParams = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetModelSpaceName(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ModelSpaceName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetModelType(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ModelType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetOssPath(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.OssPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetPayType(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.PayType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetPfsInstanceId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.PfsInstanceId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetPfsPath(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.PfsPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetPreviousCustomOssPath(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.PreviousCustomOssPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetPublicIp(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.PublicIp = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetPublicWeightId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.PublicWeightId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetRegionId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.RegionId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetRequestId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetRunType(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.RunType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetSecurityIPGroups(v []*DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) *DescribeAIDBClusterAttributeResponseBody {
	s.SecurityIPGroups = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetSource(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.Source = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetStorageType(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.StorageType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetSupportedApis(v []*DescribeAIDBClusterAttributeResponseBodySupportedApis) *DescribeAIDBClusterAttributeResponseBody {
	s.SupportedApis = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetTimeSlicesInfo(v *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo) *DescribeAIDBClusterAttributeResponseBody {
	s.TimeSlicesInfo = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetTimeSlicesType(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.TimeSlicesType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetVPCId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.VPCId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetVSwitchId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.VSwitchId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetVnodeKubernetesConfig(v *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) *DescribeAIDBClusterAttributeResponseBody {
	s.VnodeKubernetesConfig = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetVolumes(v []*DescribeAIDBClusterAttributeResponseBodyVolumes) *DescribeAIDBClusterAttributeResponseBody {
	s.Volumes = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetZoneId(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ZoneId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) SetZoneIds(v string) *DescribeAIDBClusterAttributeResponseBody {
	s.ZoneIds = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBody) Validate() error {
	if s.DBNodes != nil {
		for _, item := range s.DBNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EndpointList != nil {
		for _, item := range s.EndpointList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SecurityIPGroups != nil {
		for _, item := range s.SecurityIPGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SupportedApis != nil {
		for _, item := range s.SupportedApis {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TimeSlicesInfo != nil {
		if err := s.TimeSlicesInfo.Validate(); err != nil {
			return err
		}
	}
	if s.VnodeKubernetesConfig != nil {
		if err := s.VnodeKubernetesConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Volumes != nil {
		for _, item := range s.Volumes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAIDBClusterAttributeResponseBodyDBNodes struct {
	// The list of data cloud disks.
	ChildVolumes []*DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes `json:"ChildVolumes,omitempty" xml:"ChildVolumes,omitempty" type:"Repeated"`
	// The startup command currently used by the model. This field is an empty string if no record exists.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The container environment variable dictionary. The case of business keys and the nested JSON value types are preserved.
	ContainerEnv map[string]*string `json:"ContainerEnv,omitempty" xml:"ContainerEnv,omitempty"`
	// The number of CPU cores of the node.
	//
	// example:
	//
	// 2
	CpuCores *string `json:"CpuCores,omitempty" xml:"CpuCores,omitempty"`
	// The creation time.
	//
	// The time follows the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time is displayed in UTC.
	//
	// example:
	//
	// 2020-08-14T05:58:42Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The capacity of the model instance. This field is not returned if the read operation fails.
	//
	// example:
	//
	// 8000
	CurrentCapacity *int64 `json:"CurrentCapacity,omitempty" xml:"CurrentCapacity,omitempty"`
	// The registered asset name of the custom model.
	//
	// example:
	//
	// Qwen3-32B
	CustomModelName *string `json:"CustomModelName,omitempty" xml:"CustomModelName,omitempty"`
	// The specification code of the model instance. This parameter is empty when the code cannot be determined.
	//
	// example:
	//
	// polar.ai.g8.2xlarge
	DBInstanceClass *string `json:"DBInstanceClass,omitempty" xml:"DBInstanceClass,omitempty"`
	// The model instance status. This uses the same criteria as the single-instance view.
	//
	// example:
	//
	// Running
	DBInstanceStatus *string `json:"DBInstanceStatus,omitempty" xml:"DBInstanceStatus,omitempty"`
	// The description of the model instance status.
	//
	// example:
	//
	// Running
	DBInstanceStatusDesc *string `json:"DBInstanceStatusDesc,omitempty" xml:"DBInstanceStatusDesc,omitempty"`
	// The cluster specifications.
	//
	// example:
	//
	// polar.pg.g8.8xlarge.gu30
	DBNodeClass *string `json:"DBNodeClass,omitempty" xml:"DBNodeClass,omitempty"`
	// The node description.
	//
	// example:
	//
	// test
	DBNodeDescription *string `json:"DBNodeDescription,omitempty" xml:"DBNodeDescription,omitempty"`
	// The node ID.
	//
	// example:
	//
	// pi-****************
	DBNodeId *string `json:"DBNodeId,omitempty" xml:"DBNodeId,omitempty"`
	// The node status. Valid values:
	//
	// 	- **Creating**: The node is being created.
	//
	// 	- **Running**: The node is running.
	//
	// 	- **Deleting**: The node is being deleted.
	//
	// 	- **Rebooting**: The node is being restarted.
	//
	// 	- **DBNodeCreating**: Nodes are being added.
	//
	// 	- **DBNodeDeleting**: Nodes are being deleted.
	//
	// 	- **ClassChanging**: The node specifications are being modified.
	//
	// 	- **MinorVersionUpgrading**: The minor version is being upgraded.
	//
	// 	- **Maintaining**: The instance is being maintained.
	//
	// 	- **Switching**: The node is being switched.
	//
	// example:
	//
	// Running
	DBNodeStatus *string `json:"DBNodeStatus,omitempty" xml:"DBNodeStatus,omitempty"`
	// The collection gating identifier of the dedicated model. For the deployment form, see DeployForm. This parameter is not returned when the identifier is unknown.
	//
	// example:
	//
	// true
	DedicatedHostModel *bool `json:"DedicatedHostModel,omitempty" xml:"DedicatedHostModel,omitempty"`
	// The deployment form. Valid values: shared and dedicated. This value is not inferred from DedicatedHostModel.
	//
	// example:
	//
	// dedicated
	DeployForm *string `json:"DeployForm,omitempty" xml:"DeployForm,omitempty"`
	// The direct startup command registered for the dedicated model.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The current client-facing invocation name of the model instance.
	//
	// example:
	//
	// PFC
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// The number of GPUs.
	//
	// example:
	//
	// 2
	GPU *string `json:"GPU,omitempty" xml:"GPU,omitempty"`
	// The current running image of the single model. This parameter is empty when the image is unknown, and no fallback image is registered.
	//
	// example:
	//
	// registry.example.com/customer/model:v1
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The private IP address.
	//
	// example:
	//
	// 10.*.*12
	LinkIP *string `json:"LinkIP,omitempty" xml:"LinkIP,omitempty"`
	// The log indexing of the worker node.
	//
	// example:
	//
	// worker-0
	LogIndex *string `json:"LogIndex,omitempty" xml:"LogIndex,omitempty"`
	// The memory size of the node. Unit: MB.
	//
	// example:
	//
	// 8192
	MemorySize *string `json:"MemorySize,omitempty" xml:"MemorySize,omitempty"`
	// The valid registration ID of the custom model. This parameter is empty for public models or when the ID is unknown.
	//
	// example:
	//
	// 35
	ModelId interface{} `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The model name.
	//
	// example:
	//
	// Qwen3-Embedding-8B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model parameter dictionary. The case of business keys and the nested JSON value types are preserved.
	//
	// example:
	//
	// {"--context-length":"32768"}
	ModelParams map[string]interface{} `json:"ModelParams,omitempty" xml:"ModelParams,omitempty"`
	// The name of the space to which the model belongs.
	//
	// example:
	//
	// my-model-space
	ModelSpaceName *string `json:"ModelSpaceName,omitempty" xml:"ModelSpaceName,omitempty"`
	// The model type.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// 101.101.101.101
	PublicIp *string `json:"PublicIp,omitempty" xml:"PublicIp,omitempty"`
	// The supported APIs.
	SupportedApis []*DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis `json:"SupportedApis,omitempty" xml:"SupportedApis,omitempty" type:"Repeated"`
	// The ID of the Kubernetes virtual node.
	//
	// example:
	//
	// vn-***************
	VNodeId *string `json:"VNodeId,omitempty" xml:"VNodeId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-*******************
	VPCId *string `json:"VPCId,omitempty" xml:"VPCId,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-*********************
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone.
	//
	// example:
	//
	// cn-hangzhou-d
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyDBNodes) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyDBNodes) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetChildVolumes() []*DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes {
	return s.ChildVolumes
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetCommand() *string {
	return s.Command
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetContainerEnv() map[string]*string {
	return s.ContainerEnv
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetCpuCores() *string {
	return s.CpuCores
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetCurrentCapacity() *int64 {
	return s.CurrentCapacity
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetCustomModelName() *string {
	return s.CustomModelName
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDBInstanceClass() *string {
	return s.DBInstanceClass
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDBInstanceStatus() *string {
	return s.DBInstanceStatus
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDBInstanceStatusDesc() *string {
	return s.DBInstanceStatusDesc
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDBNodeClass() *string {
	return s.DBNodeClass
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDBNodeDescription() *string {
	return s.DBNodeDescription
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDBNodeId() *string {
	return s.DBNodeId
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDBNodeStatus() *string {
	return s.DBNodeStatus
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDedicatedHostModel() *bool {
	return s.DedicatedHostModel
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDeployForm() *string {
	return s.DeployForm
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetGPU() *string {
	return s.GPU
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetLinkIP() *string {
	return s.LinkIP
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetLogIndex() *string {
	return s.LogIndex
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetMemorySize() *string {
	return s.MemorySize
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetModelId() interface{} {
	return s.ModelId
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetModelName() *string {
	return s.ModelName
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetModelParams() map[string]interface{} {
	return s.ModelParams
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetModelSpaceName() *string {
	return s.ModelSpaceName
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetModelType() *string {
	return s.ModelType
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetPublicIp() *string {
	return s.PublicIp
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetSupportedApis() []*DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis {
	return s.SupportedApis
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetVNodeId() *string {
	return s.VNodeId
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetVPCId() *string {
	return s.VPCId
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetChildVolumes(v []*DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ChildVolumes = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetCommand(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.Command = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetContainerEnv(v map[string]*string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ContainerEnv = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetCpuCores(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.CpuCores = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetCreationTime(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.CreationTime = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetCurrentCapacity(v int64) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.CurrentCapacity = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetCustomModelName(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.CustomModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDBInstanceClass(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DBInstanceClass = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDBInstanceStatus(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DBInstanceStatus = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDBInstanceStatusDesc(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DBInstanceStatusDesc = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDBNodeClass(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DBNodeClass = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDBNodeDescription(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DBNodeDescription = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDBNodeId(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DBNodeId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDBNodeStatus(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DBNodeStatus = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDedicatedHostModel(v bool) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DedicatedHostModel = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDeployForm(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DeployForm = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDirectCommand(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DirectCommand = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetDisplayModelName(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.DisplayModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetGPU(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.GPU = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetImageName(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ImageName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetLinkIP(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.LinkIP = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetLogIndex(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.LogIndex = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetMemorySize(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.MemorySize = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetModelId(v interface{}) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ModelId = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetModelName(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetModelParams(v map[string]interface{}) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ModelParams = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetModelSpaceName(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ModelSpaceName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetModelType(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ModelType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetPublicIp(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.PublicIp = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetSupportedApis(v []*DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.SupportedApis = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetVNodeId(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.VNodeId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetVPCId(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.VPCId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetVSwitchId(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.VSwitchId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) SetZoneId(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodes {
	s.ZoneId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodes) Validate() error {
	if s.ChildVolumes != nil {
		for _, item := range s.ChildVolumes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SupportedApis != nil {
		for _, item := range s.SupportedApis {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes struct {
	// The actual mount path.
	//
	// example:
	//
	// /tmp/CrowdStrike
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
	// The name of the cloud disk.
	//
	// example:
	//
	// jueming
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The size of the cloud disk.
	//
	// example:
	//
	// 8192
	SizeGB *string `json:"SizeGB,omitempty" xml:"SizeGB,omitempty"`
	// The storage type.
	//
	// example:
	//
	// PolarFs
	StorageCategory *string `json:"StorageCategory,omitempty" xml:"StorageCategory,omitempty"`
	// The storage class.
	//
	// example:
	//
	// PL1
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) GetMountPath() *string {
	return s.MountPath
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) GetName() *string {
	return s.Name
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) GetSizeGB() *string {
	return s.SizeGB
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) GetStorageCategory() *string {
	return s.StorageCategory
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) SetMountPath(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes {
	s.MountPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) SetName(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes {
	s.Name = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) SetSizeGB(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes {
	s.SizeGB = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) SetStorageCategory(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes {
	s.StorageCategory = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) SetStorageType(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes {
	s.StorageType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesChildVolumes) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis struct {
	// The name of the API supported by the database node.
	//
	// example:
	//
	// Completions
	ApiName *string `json:"ApiName,omitempty" xml:"ApiName,omitempty"`
	// The generation mode of the API.
	//
	// example:
	//
	// stream
	GenerationMode *string `json:"GenerationMode,omitempty" xml:"GenerationMode,omitempty"`
	// The path of the supported API.
	//
	// example:
	//
	// /v1/chat/completions
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The protocol type of the supported API.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) GetApiName() *string {
	return s.ApiName
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) GetGenerationMode() *string {
	return s.GenerationMode
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) GetPath() *string {
	return s.Path
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) GetProtocol() *string {
	return s.Protocol
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) SetApiName(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis {
	s.ApiName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) SetGenerationMode(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis {
	s.GenerationMode = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) SetPath(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis {
	s.Path = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) SetProtocol(v string) *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis {
	s.Protocol = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyDBNodesSupportedApis) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyEndpointList struct {
	// The list of network information of the instance.
	NetInfoItems []*DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems `json:"NetInfoItems,omitempty" xml:"NetInfoItems,omitempty" type:"Repeated"`
}

func (s DescribeAIDBClusterAttributeResponseBodyEndpointList) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyEndpointList) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointList) GetNetInfoItems() []*DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems {
	return s.NetInfoItems
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointList) SetNetInfoItems(v []*DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) *DescribeAIDBClusterAttributeResponseBodyEndpointList {
	s.NetInfoItems = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointList) Validate() error {
	if s.NetInfoItems != nil {
		for _, item := range s.NetInfoItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems struct {
	// The database endpoint.
	//
	// example:
	//
	// pc-**********.rwlb.rds.aliyuncs.com
	ConnectionString *string `json:"ConnectionString,omitempty" xml:"ConnectionString,omitempty"`
	// The network type of the connection string. Valid values:
	//
	// - **Public**: public endpoint.
	//
	// - **Private**: private endpoint.
	//
	// - **Inner**: private endpoint (classic network).
	//
	// example:
	//
	// Public
	NetType *string `json:"NetType,omitempty" xml:"NetType,omitempty"`
	// The port number.
	//
	// example:
	//
	// 3306
	Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) GetConnectionString() *string {
	return s.ConnectionString
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) GetNetType() *string {
	return s.NetType
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) GetPort() *string {
	return s.Port
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) SetConnectionString(v string) *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems {
	s.ConnectionString = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) SetNetType(v string) *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems {
	s.NetType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) SetPort(v string) *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems {
	s.Port = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyEndpointListNetInfoItems) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyItems struct {
	// The list of data cloud disks.
	ChildVolumes []*DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes `json:"ChildVolumes,omitempty" xml:"ChildVolumes,omitempty" type:"Repeated"`
	// The startup command currently used by the model. This field is an empty string if no record exists.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The container environment variable dictionary. The case of business keys and the nested JSON value types are preserved.
	ContainerEnv map[string]*string `json:"ContainerEnv,omitempty" xml:"ContainerEnv,omitempty"`
	// The number of CPU cores of the node.
	//
	// example:
	//
	// 2
	CpuCores *string `json:"CpuCores,omitempty" xml:"CpuCores,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2020-08-14T05:58:42Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The capacity of the model instance. This field is not returned if the read operation fails.
	//
	// example:
	//
	// 8000
	CurrentCapacity *int64 `json:"CurrentCapacity,omitempty" xml:"CurrentCapacity,omitempty"`
	// The registered asset name of the custom model.
	//
	// example:
	//
	// Qwen3-32B
	CustomModelName *string `json:"CustomModelName,omitempty" xml:"CustomModelName,omitempty"`
	// The specification code of the model instance. This parameter is empty when the code cannot be determined.
	//
	// example:
	//
	// polar.ai.g8.2xlarge
	DBInstanceClass *string `json:"DBInstanceClass,omitempty" xml:"DBInstanceClass,omitempty"`
	// The instance status of the model. This field uses the same criteria as the single instance view.
	//
	// example:
	//
	// Running
	DBInstanceStatus *string `json:"DBInstanceStatus,omitempty" xml:"DBInstanceStatus,omitempty"`
	// The description of the model instance status.
	//
	// example:
	//
	// Running
	DBInstanceStatusDesc *string `json:"DBInstanceStatusDesc,omitempty" xml:"DBInstanceStatusDesc,omitempty"`
	// The cluster specifications.
	//
	// example:
	//
	// polar.pg.g8.8xlarge.gu30
	DBNodeClass *string `json:"DBNodeClass,omitempty" xml:"DBNodeClass,omitempty"`
	// The node description.
	//
	// example:
	//
	// test
	DBNodeDescription *string `json:"DBNodeDescription,omitempty" xml:"DBNodeDescription,omitempty"`
	// The node ID.
	//
	// example:
	//
	// pi-****************
	DBNodeId *string `json:"DBNodeId,omitempty" xml:"DBNodeId,omitempty"`
	// The node status. Valid values:
	//
	// 	- **Creating**: The node is being created.
	//
	// 	- **Running**: The node is running.
	//
	// 	- **Deleting**: The node is being deleted.
	//
	// 	- **Rebooting**: The node is being restarted.
	//
	// 	- **DBNodeCreating**: Nodes are being added.
	//
	// 	- **DBNodeDeleting**: Nodes are being deleted.
	//
	// 	- **ClassChanging**: The node specifications are being modified.
	//
	// 	- **MinorVersionUpgrading**: The minor version is being upgraded.
	//
	// 	- **Maintaining**: The instance is being maintained.
	//
	// 	- **Switching**: The node is being switched.
	//
	// example:
	//
	// Running
	DBNodeStatus *string `json:"DBNodeStatus,omitempty" xml:"DBNodeStatus,omitempty"`
	// The collection gating identifier of the dedicated model. For the deployment form, see DeployForm. This parameter is not returned when the identifier is unknown.
	//
	// example:
	//
	// true
	DedicatedHostModel *bool `json:"DedicatedHostModel,omitempty" xml:"DedicatedHostModel,omitempty"`
	// The deployment form. Valid values: shared and dedicated. This value is not inferred from DedicatedHostModel.
	//
	// example:
	//
	// dedicated
	DeployForm *string `json:"DeployForm,omitempty" xml:"DeployForm,omitempty"`
	// The direct startup command registered for the dedicated model.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The current client-facing invocation name of the model instance.
	//
	// example:
	//
	// PFC
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// The number of GPUs.
	//
	// example:
	//
	// 2
	GPU *string `json:"GPU,omitempty" xml:"GPU,omitempty"`
	// The current running image of the single model. This parameter is empty when the image is unknown, and no fallback image is registered.
	//
	// example:
	//
	// registry.example.com/customer/model:v1
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The private IP address.
	//
	// example:
	//
	// 10.*.*12
	LinkIP *string `json:"LinkIP,omitempty" xml:"LinkIP,omitempty"`
	// The worker node log indexing.
	//
	// example:
	//
	// worker-0
	LogIndex *string `json:"LogIndex,omitempty" xml:"LogIndex,omitempty"`
	// The memory size of the node. Unit: MB.
	//
	// example:
	//
	// 8192
	MemorySize *string `json:"MemorySize,omitempty" xml:"MemorySize,omitempty"`
	// The valid registration ID of the custom model. This parameter is empty for public models or when the ID is unknown.
	//
	// example:
	//
	// 35
	ModelId interface{} `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The original name of the model asset. For the invocation name, refer to DisplayModelName.
	//
	// example:
	//
	// Qwen3-Embedding-8B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model parameter dictionary. The case of business keys and the nested JSON value types are preserved.
	//
	// example:
	//
	// {"--context-length":"32768"}
	ModelParams map[string]interface{} `json:"ModelParams,omitempty" xml:"ModelParams,omitempty"`
	// The name of the space to which the model belongs.
	//
	// example:
	//
	// my-model-space
	ModelSpaceName *string `json:"ModelSpaceName,omitempty" xml:"ModelSpaceName,omitempty"`
	// The model type.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// 101.101.101.101
	PublicIp *string `json:"PublicIp,omitempty" xml:"PublicIp,omitempty"`
	// The supported APIs.
	SupportedApis []*DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis `json:"SupportedApis,omitempty" xml:"SupportedApis,omitempty" type:"Repeated"`
	// The ID of the Kubernetes virtual node.
	//
	// example:
	//
	// vn-***************
	VNodeId *string `json:"VNodeId,omitempty" xml:"VNodeId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-*******************
	VPCId *string `json:"VPCId,omitempty" xml:"VPCId,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-*********************
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone.
	//
	// example:
	//
	// cn-hangzhou-d
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetChildVolumes() []*DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes {
	return s.ChildVolumes
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetCommand() *string {
	return s.Command
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetContainerEnv() map[string]*string {
	return s.ContainerEnv
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetCpuCores() *string {
	return s.CpuCores
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetCurrentCapacity() *int64 {
	return s.CurrentCapacity
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetCustomModelName() *string {
	return s.CustomModelName
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDBInstanceClass() *string {
	return s.DBInstanceClass
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDBInstanceStatus() *string {
	return s.DBInstanceStatus
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDBInstanceStatusDesc() *string {
	return s.DBInstanceStatusDesc
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDBNodeClass() *string {
	return s.DBNodeClass
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDBNodeDescription() *string {
	return s.DBNodeDescription
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDBNodeId() *string {
	return s.DBNodeId
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDBNodeStatus() *string {
	return s.DBNodeStatus
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDedicatedHostModel() *bool {
	return s.DedicatedHostModel
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDeployForm() *string {
	return s.DeployForm
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetGPU() *string {
	return s.GPU
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetLinkIP() *string {
	return s.LinkIP
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetLogIndex() *string {
	return s.LogIndex
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetMemorySize() *string {
	return s.MemorySize
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetModelId() interface{} {
	return s.ModelId
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetModelName() *string {
	return s.ModelName
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetModelParams() map[string]interface{} {
	return s.ModelParams
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetModelSpaceName() *string {
	return s.ModelSpaceName
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetModelType() *string {
	return s.ModelType
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetPublicIp() *string {
	return s.PublicIp
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetSupportedApis() []*DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis {
	return s.SupportedApis
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetVNodeId() *string {
	return s.VNodeId
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetVPCId() *string {
	return s.VPCId
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetChildVolumes(v []*DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ChildVolumes = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetCommand(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.Command = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetContainerEnv(v map[string]*string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ContainerEnv = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetCpuCores(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.CpuCores = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetCreationTime(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.CreationTime = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetCurrentCapacity(v int64) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.CurrentCapacity = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetCustomModelName(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.CustomModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDBInstanceClass(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DBInstanceClass = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDBInstanceStatus(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DBInstanceStatus = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDBInstanceStatusDesc(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DBInstanceStatusDesc = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDBNodeClass(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DBNodeClass = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDBNodeDescription(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DBNodeDescription = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDBNodeId(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DBNodeId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDBNodeStatus(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DBNodeStatus = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDedicatedHostModel(v bool) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DedicatedHostModel = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDeployForm(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DeployForm = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDirectCommand(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DirectCommand = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetDisplayModelName(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.DisplayModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetGPU(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.GPU = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetImageName(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ImageName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetLinkIP(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.LinkIP = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetLogIndex(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.LogIndex = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetMemorySize(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.MemorySize = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetModelId(v interface{}) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ModelId = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetModelName(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ModelName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetModelParams(v map[string]interface{}) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ModelParams = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetModelSpaceName(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ModelSpaceName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetModelType(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ModelType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetPublicIp(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.PublicIp = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetSupportedApis(v []*DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.SupportedApis = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetVNodeId(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.VNodeId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetVPCId(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.VPCId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetVSwitchId(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.VSwitchId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) SetZoneId(v string) *DescribeAIDBClusterAttributeResponseBodyItems {
	s.ZoneId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItems) Validate() error {
	if s.ChildVolumes != nil {
		for _, item := range s.ChildVolumes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SupportedApis != nil {
		for _, item := range s.SupportedApis {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes struct {
	// The actual mount path.
	//
	// example:
	//
	// /tmp/CrowdStrike
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
	// The name of the cloud disk.
	//
	// example:
	//
	// jueming
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The size of the cloud disk.
	//
	// example:
	//
	// 8192
	SizeGB *string `json:"SizeGB,omitempty" xml:"SizeGB,omitempty"`
	// The storage type.
	//
	// example:
	//
	// PolarFs
	StorageCategory *string `json:"StorageCategory,omitempty" xml:"StorageCategory,omitempty"`
	// The storage class.
	//
	// example:
	//
	// PL1
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) GetMountPath() *string {
	return s.MountPath
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) GetName() *string {
	return s.Name
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) GetSizeGB() *string {
	return s.SizeGB
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) GetStorageCategory() *string {
	return s.StorageCategory
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) SetMountPath(v string) *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes {
	s.MountPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) SetName(v string) *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes {
	s.Name = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) SetSizeGB(v string) *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes {
	s.SizeGB = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) SetStorageCategory(v string) *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes {
	s.StorageCategory = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) SetStorageType(v string) *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes {
	s.StorageType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsChildVolumes) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis struct {
	// The name of the API supported by the database node.
	//
	// example:
	//
	// Completions
	ApiName *string `json:"ApiName,omitempty" xml:"ApiName,omitempty"`
	// The generation mode of the API.
	//
	// example:
	//
	// stream
	GenerationMode *string `json:"GenerationMode,omitempty" xml:"GenerationMode,omitempty"`
	// The path of the supported API.
	//
	// example:
	//
	// /v1/chat/completions
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The protocol type of the supported API.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) GetApiName() *string {
	return s.ApiName
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) GetGenerationMode() *string {
	return s.GenerationMode
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) GetPath() *string {
	return s.Path
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) GetProtocol() *string {
	return s.Protocol
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) SetApiName(v string) *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis {
	s.ApiName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) SetGenerationMode(v string) *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis {
	s.GenerationMode = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) SetPath(v string) *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis {
	s.Path = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) SetProtocol(v string) *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis {
	s.Protocol = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyItemsSupportedApis) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodySecurityIPGroups struct {
	// The attribute of the whitelist group.
	//
	// example:
	//
	// default
	DBInstanceIPArrayAttribute *string `json:"DBInstanceIPArrayAttribute,omitempty" xml:"DBInstanceIPArrayAttribute,omitempty"`
	// The name of the whitelist group.
	//
	// example:
	//
	// default
	DBInstanceIPArrayName *string `json:"DBInstanceIPArrayName,omitempty" xml:"DBInstanceIPArrayName,omitempty"`
	// The list of IP addresses in the whitelist.
	//
	// example:
	//
	// 127.0.0.1
	SecurityIps *string `json:"SecurityIps,omitempty" xml:"SecurityIps,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) GetDBInstanceIPArrayAttribute() *string {
	return s.DBInstanceIPArrayAttribute
}

func (s *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) GetDBInstanceIPArrayName() *string {
	return s.DBInstanceIPArrayName
}

func (s *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) GetSecurityIps() *string {
	return s.SecurityIps
}

func (s *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) SetDBInstanceIPArrayAttribute(v string) *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups {
	s.DBInstanceIPArrayAttribute = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) SetDBInstanceIPArrayName(v string) *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups {
	s.DBInstanceIPArrayName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) SetSecurityIps(v string) *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups {
	s.SecurityIps = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodySecurityIPGroups) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodySupportedApis struct {
	// The name of the API supported by the database node.
	//
	// example:
	//
	// Completions
	ApiName *string `json:"ApiName,omitempty" xml:"ApiName,omitempty"`
	// The generation mode of the API.
	//
	// example:
	//
	// stream
	GenerationMode *string `json:"GenerationMode,omitempty" xml:"GenerationMode,omitempty"`
	// The path of the supported API.
	//
	// example:
	//
	// /v1/chat/completions
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The protocol type of the supported API.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodySupportedApis) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodySupportedApis) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) GetApiName() *string {
	return s.ApiName
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) GetGenerationMode() *string {
	return s.GenerationMode
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) GetPath() *string {
	return s.Path
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) GetProtocol() *string {
	return s.Protocol
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) SetApiName(v string) *DescribeAIDBClusterAttributeResponseBodySupportedApis {
	s.ApiName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) SetGenerationMode(v string) *DescribeAIDBClusterAttributeResponseBodySupportedApis {
	s.GenerationMode = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) SetPath(v string) *DescribeAIDBClusterAttributeResponseBodySupportedApis {
	s.Path = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) SetProtocol(v string) *DescribeAIDBClusterAttributeResponseBodySupportedApis {
	s.Protocol = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodySupportedApis) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo struct {
	// The list of time slices for pay-as-you-go billing.
	TimeSlices []*DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices `json:"TimeSlices,omitempty" xml:"TimeSlices,omitempty" type:"Repeated"`
}

func (s DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo) GetTimeSlices() []*DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices {
	return s.TimeSlices
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo) SetTimeSlices(v []*DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo {
	s.TimeSlices = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfo) Validate() error {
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

type DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices struct {
	// The start time of the time slice, in HH:mm format.
	//
	// example:
	//
	// 08:00
	BeginTime *string `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The end time of the time slice, in HH:mm format.
	//
	// example:
	//
	// 18:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) GetBeginTime() *string {
	return s.BeginTime
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) SetBeginTime(v string) *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices {
	s.BeginTime = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) SetEndTime(v string) *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices {
	s.EndTime = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyTimeSlicesInfoTimeSlices) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig struct {
	// The list of Kubernetes node labels.
	Labels []*DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels `json:"Labels,omitempty" xml:"Labels,omitempty" type:"Repeated"`
	// The list of Kubernetes node taints.
	Taints []*DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints `json:"Taints,omitempty" xml:"Taints,omitempty" type:"Repeated"`
}

func (s DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) GetLabels() []*DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels {
	return s.Labels
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) GetTaints() []*DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints {
	return s.Taints
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) SetLabels(v []*DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig {
	s.Labels = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) SetTaints(v []*DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig {
	s.Taints = v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfig) Validate() error {
	if s.Labels != nil {
		for _, item := range s.Labels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Taints != nil {
		for _, item := range s.Taints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels struct {
	// The key of the node label.
	//
	// example:
	//
	// environment
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the node label.
	//
	// example:
	//
	// production
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) GetKey() *string {
	return s.Key
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) GetValue() *string {
	return s.Value
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) SetKey(v string) *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels {
	s.Key = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) SetValue(v string) *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels {
	s.Value = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigLabels) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints struct {
	// The scheduling effect of the node taint.
	//
	// example:
	//
	// NoSchedule
	Effect *string `json:"Effect,omitempty" xml:"Effect,omitempty"`
	// The key of the node taint.
	//
	// example:
	//
	// dedicated
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the node taint.
	//
	// example:
	//
	// groupName
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) GetEffect() *string {
	return s.Effect
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) GetKey() *string {
	return s.Key
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) GetValue() *string {
	return s.Value
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) SetEffect(v string) *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints {
	s.Effect = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) SetKey(v string) *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints {
	s.Key = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) SetValue(v string) *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints {
	s.Value = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVnodeKubernetesConfigTaints) Validate() error {
	return dara.Validate(s)
}

type DescribeAIDBClusterAttributeResponseBodyVolumes struct {
	// The mount path in the container.
	//
	// example:
	//
	// /var/run/secrets/kubernetes.io/serviceaccount
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
	// The name of the cloud disk.
	//
	// example:
	//
	// jueming
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The storage size.
	//
	// example:
	//
	// 8192
	SizeGB *string `json:"SizeGB,omitempty" xml:"SizeGB,omitempty"`
	// The storage type.
	//
	// example:
	//
	// PL1
	StorageCategory *string `json:"StorageCategory,omitempty" xml:"StorageCategory,omitempty"`
	// The storage class.
	//
	// example:
	//
	// PolarFs
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
}

func (s DescribeAIDBClusterAttributeResponseBodyVolumes) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeResponseBodyVolumes) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) GetMountPath() *string {
	return s.MountPath
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) GetName() *string {
	return s.Name
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) GetSizeGB() *string {
	return s.SizeGB
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) GetStorageCategory() *string {
	return s.StorageCategory
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) SetMountPath(v string) *DescribeAIDBClusterAttributeResponseBodyVolumes {
	s.MountPath = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) SetName(v string) *DescribeAIDBClusterAttributeResponseBodyVolumes {
	s.Name = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) SetSizeGB(v string) *DescribeAIDBClusterAttributeResponseBodyVolumes {
	s.SizeGB = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) SetStorageCategory(v string) *DescribeAIDBClusterAttributeResponseBodyVolumes {
	s.StorageCategory = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) SetStorageType(v string) *DescribeAIDBClusterAttributeResponseBodyVolumes {
	s.StorageType = &v
	return s
}

func (s *DescribeAIDBClusterAttributeResponseBodyVolumes) Validate() error {
	return dara.Validate(s)
}
