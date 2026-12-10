// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterAIDBClusterCustomModelShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBaseModel(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetBaseModel() *string
	SetContainerEnvShrink(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetContainerEnvShrink() *string
	SetCustomOssBucketName(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetCustomOssBucketName() *string
	SetCustomOssBucketPath(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetCustomOssBucketPath() *string
	SetDBInstanceClass(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetDBInstanceClass() *string
	SetDirectCommand(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetDirectCommand() *string
	SetDisplayModelName(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetDisplayModelName() *string
	SetImageName(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetImageName() *string
	SetInferenceEngine(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetInferenceEngine() *string
	SetModelName(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetModelName() *string
	SetModelParamsShrink(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetModelParamsShrink() *string
	SetPfsInstanceId(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetPfsInstanceId() *string
	SetPfsPath(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetPfsPath() *string
	SetPublicWeightId(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetPublicWeightId() *string
	SetRegionId(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetRegionId() *string
	SetRegistryPassword(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetRegistryPassword() *string
	SetRegistryUsername(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetRegistryUsername() *string
	SetSource(v string) *RegisterAIDBClusterCustomModelShrinkRequest
	GetSource() *string
}

type RegisterAIDBClusterCustomModelShrinkRequest struct {
	// The foundation model. Required for new registrations. If omitted during an update, the original value is retained.
	//
	// example:
	//
	// qwen3.6-plus
	BaseModel *string `json:"BaseModel,omitempty" xml:"BaseModel,omitempty"`
	// The container startup environment variables. Variable names cannot be empty or contain whitespace. Variable values can be empty strings.
	//
	// example:
	//
	// {"HF_HOME":"/cache/hf","EMPTY_VALUE":""}
	ContainerEnvShrink *string `json:"ContainerEnv,omitempty" xml:"ContainerEnv,omitempty"`
	// The name of the OSS bucket. Required only when Source is set to oss.
	//
	// example:
	//
	// my-model-bucket
	CustomOssBucketName *string `json:"CustomOssBucketName,omitempty" xml:"CustomOssBucketName,omitempty"`
	// The model path in the OSS bucket. Required only when Source is set to oss. The path must start with a forward slash (/).
	//
	// example:
	//
	// models/qwen3
	CustomOssBucketPath *string `json:"CustomOssBucketPath,omitempty" xml:"CustomOssBucketPath,omitempty"`
	// The GPU instance type used for model deployment. Required when configuring deployment parameters.
	//
	// example:
	//
	// polardb.gpu.gn8is.4xlarge
	DBInstanceClass *string `json:"DBInstanceClass,omitempty" xml:"DBInstanceClass,omitempty"`
	// The direct startup command for the model container.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The display name in the candidate list and the initial name for client invocation.
	//
	// example:
	//
	// my-qwen3
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// The full reference of the customer-owned inference image, in the format of registry/repository:tag.
	//
	// example:
	//
	// registry.example.com/customer/model:v1
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The inference engine. Required when configuring deployment parameters. Valid values: vllm and sglang.
	//
	// example:
	//
	// vllm
	InferenceEngine *string `json:"InferenceEngine,omitempty" xml:"InferenceEngine,omitempty"`
	// The custom model registration key and model directory name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Qwen3-32B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model startup parameters. Parameter keys must start with --.
	//
	// example:
	//
	// {"--max-model-len":"32768"}
	ModelParamsShrink *string `json:"ModelParams,omitempty" xml:"ModelParams,omitempty"`
	// The ID of the AI cache instance for the PFS source.
	//
	// example:
	//
	// pfs-example
	PfsInstanceId *string `json:"PfsInstanceId,omitempty" xml:"PfsInstanceId,omitempty"`
	// The absolute weight directory for the PFS source.
	//
	// example:
	//
	// /weights/my-qwen
	PfsPath *string `json:"PfsPath,omitempty" xml:"PfsPath,omitempty"`
	// The exact model name in the public weight directory.
	//
	// example:
	//
	// qwen3.6-plus
	PublicWeightId *string `json:"PublicWeightId,omitempty" xml:"PublicWeightId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The password or temporary token for the customer image repository. Required when ImageName is specified. Can be omitted for anonymous images, but must be provided in pairs with the username.
	//
	// example:
	//
	// temporary-token
	RegistryPassword *string `json:"RegistryPassword,omitempty" xml:"RegistryPassword,omitempty"`
	// The username for the customer image repository. Required when ImageName is specified. Can be omitted for anonymous images, but must be provided in pairs with the password.
	//
	// example:
	//
	// temporary-user
	RegistryUsername *string `json:"RegistryUsername,omitempty" xml:"RegistryUsername,omitempty"`
	// The source of the model weights. Valid values: oss, pfs, and public. If omitted, the default value is oss.
	//
	// example:
	//
	// pfs
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s RegisterAIDBClusterCustomModelShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RegisterAIDBClusterCustomModelShrinkRequest) GoString() string {
	return s.String()
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetBaseModel() *string {
	return s.BaseModel
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetContainerEnvShrink() *string {
	return s.ContainerEnvShrink
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetCustomOssBucketName() *string {
	return s.CustomOssBucketName
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetCustomOssBucketPath() *string {
	return s.CustomOssBucketPath
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetDBInstanceClass() *string {
	return s.DBInstanceClass
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetImageName() *string {
	return s.ImageName
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetInferenceEngine() *string {
	return s.InferenceEngine
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetModelName() *string {
	return s.ModelName
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetModelParamsShrink() *string {
	return s.ModelParamsShrink
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetPfsInstanceId() *string {
	return s.PfsInstanceId
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetPfsPath() *string {
	return s.PfsPath
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetPublicWeightId() *string {
	return s.PublicWeightId
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetRegistryPassword() *string {
	return s.RegistryPassword
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetRegistryUsername() *string {
	return s.RegistryUsername
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) GetSource() *string {
	return s.Source
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetBaseModel(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.BaseModel = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetContainerEnvShrink(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.ContainerEnvShrink = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetCustomOssBucketName(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.CustomOssBucketName = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetCustomOssBucketPath(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.CustomOssBucketPath = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetDBInstanceClass(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.DBInstanceClass = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetDirectCommand(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.DirectCommand = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetDisplayModelName(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.DisplayModelName = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetImageName(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.ImageName = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetInferenceEngine(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.InferenceEngine = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetModelName(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.ModelName = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetModelParamsShrink(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.ModelParamsShrink = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetPfsInstanceId(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.PfsInstanceId = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetPfsPath(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.PfsPath = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetPublicWeightId(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.PublicWeightId = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetRegionId(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetRegistryPassword(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.RegistryPassword = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetRegistryUsername(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.RegistryUsername = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) SetSource(v string) *RegisterAIDBClusterCustomModelShrinkRequest {
	s.Source = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelShrinkRequest) Validate() error {
	return dara.Validate(s)
}
