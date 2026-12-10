// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAIDBClusterModelShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomOssBucketName(v string) *ModifyAIDBClusterModelShrinkRequest
	GetCustomOssBucketName() *string
	SetCustomOssBucketPath(v string) *ModifyAIDBClusterModelShrinkRequest
	GetCustomOssBucketPath() *string
	SetDBClusterId(v string) *ModifyAIDBClusterModelShrinkRequest
	GetDBClusterId() *string
	SetDirectCommand(v string) *ModifyAIDBClusterModelShrinkRequest
	GetDirectCommand() *string
	SetDisplayModelName(v string) *ModifyAIDBClusterModelShrinkRequest
	GetDisplayModelName() *string
	SetDryRun(v bool) *ModifyAIDBClusterModelShrinkRequest
	GetDryRun() *bool
	SetEnvironmentVariablesShrink(v string) *ModifyAIDBClusterModelShrinkRequest
	GetEnvironmentVariablesShrink() *string
	SetExpectedRegistrationVersion(v string) *ModifyAIDBClusterModelShrinkRequest
	GetExpectedRegistrationVersion() *string
	SetModelName(v string) *ModifyAIDBClusterModelShrinkRequest
	GetModelName() *string
	SetRegionId(v string) *ModifyAIDBClusterModelShrinkRequest
	GetRegionId() *string
	SetRegistryPassword(v string) *ModifyAIDBClusterModelShrinkRequest
	GetRegistryPassword() *string
	SetRegistryUsername(v string) *ModifyAIDBClusterModelShrinkRequest
	GetRegistryUsername() *string
	SetRemoveEnvironmentVariablesShrink(v string) *ModifyAIDBClusterModelShrinkRequest
	GetRemoveEnvironmentVariablesShrink() *string
	SetResetInstanceOverride(v bool) *ModifyAIDBClusterModelShrinkRequest
	GetResetInstanceOverride() *bool
	SetRestartMode(v string) *ModifyAIDBClusterModelShrinkRequest
	GetRestartMode() *string
	SetScope(v string) *ModifyAIDBClusterModelShrinkRequest
	GetScope() *string
	SetUserImage(v string) *ModifyAIDBClusterModelShrinkRequest
	GetUserImage() *string
	SetWorkerBatchSize(v int64) *ModifyAIDBClusterModelShrinkRequest
	GetWorkerBatchSize() *int64
}

type ModifyAIDBClusterModelShrinkRequest struct {
	// The name of the OSS bucket for unregistered models. This parameter must be submitted together with the bucket path.
	//
	// example:
	//
	// model-bucket
	CustomOssBucketName *string `json:"CustomOssBucketName,omitempty" xml:"CustomOssBucketName,omitempty"`
	// The path in the OSS bucket for unregistered models. This parameter must be submitted together with the bucket name.
	//
	// example:
	//
	// models/qwen
	CustomOssBucketPath *string `json:"CustomOssBucketPath,omitempty" xml:"CustomOssBucketPath,omitempty"`
	// The PolarDB AI 3.0 logical instance ID. Usage notes: This operation is supported only for clusters with RayCluster-pod-based workers. MaaS clusters in the Bailian resource pool do not support this operation. Call the DescribeAIDBClusterAttribute operation to verify cluster compatibility.
	//
	// This parameter is required.
	//
	// example:
	//
	// pm-2ze4x2mwo81knj08a
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The complete startup command, which replaces the current command.
	//
	// example:
	//
	// serve --model qwen
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The new display name. If you do not specify this parameter, the existing display name is retained.
	//
	// example:
	//
	// my-flagship-chat
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// Specifies whether to only preview the changes.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The environment variables to set incrementally. An empty string indicates that the value is set to null.
	//
	// example:
	//
	// {"MODE":"fast"}
	EnvironmentVariablesShrink *string `json:"EnvironmentVariables,omitempty" xml:"EnvironmentVariables,omitempty"`
	// The registration version token required for model-level changes.
	//
	// example:
	//
	// OVERRIDE
	ExpectedRegistrationVersion *string `json:"ExpectedRegistrationVersion,omitempty" xml:"ExpectedRegistrationVersion,omitempty"`
	// The target model name. Select a value from the ModelName parameter returned by the DescribeAvailableModels operation.
	//
	// example:
	//
	// Qwen3-32B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The password or temporary token for the custom image registry. The value is not returned in the response.
	//
	// example:
	//
	// temporary-token
	RegistryPassword *string `json:"RegistryPassword,omitempty" xml:"RegistryPassword,omitempty"`
	// The username for the custom image registry. This parameter must be submitted together with the password.
	//
	// example:
	//
	// reader
	RegistryUsername *string `json:"RegistryUsername,omitempty" xml:"RegistryUsername,omitempty"`
	// The names of the environment variables to explicitly remove.
	//
	// example:
	//
	// ["OLD_MODE"]
	RemoveEnvironmentVariablesShrink *string `json:"RemoveEnvironmentVariables,omitempty" xml:"RemoveEnvironmentVariables,omitempty"`
	// Clears the instance overrides and reverts to the model configuration.
	//
	// example:
	//
	// true
	ResetInstanceOverride *bool `json:"ResetInstanceOverride,omitempty" xml:"ResetInstanceOverride,omitempty"`
	// The worker restart mode. Valid values: inPlace and recreate.
	//
	// example:
	//
	// inPlace
	RestartMode *string `json:"RestartMode,omitempty" xml:"RestartMode,omitempty"`
	// The configuration scope. Valid values: model and instance. Default value: instance.
	//
	// example:
	//
	// instance
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The full reference of the custom source image. This parameter is available only for dedicated deployments.
	//
	// example:
	//
	// registry.example.com/team/model:v2
	UserImage *string `json:"UserImage,omitempty" xml:"UserImage,omitempty"`
	// The maximum number of workers restarted per batch in a single MSD. Valid values: 1 to 30. This parameter takes effect only when RestartMode is set to inPlace.
	//
	// example:
	//
	// 8
	WorkerBatchSize *int64 `json:"WorkerBatchSize,omitempty" xml:"WorkerBatchSize,omitempty"`
}

func (s ModifyAIDBClusterModelShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAIDBClusterModelShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetCustomOssBucketName() *string {
	return s.CustomOssBucketName
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetCustomOssBucketPath() *string {
	return s.CustomOssBucketPath
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetEnvironmentVariablesShrink() *string {
	return s.EnvironmentVariablesShrink
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetExpectedRegistrationVersion() *string {
	return s.ExpectedRegistrationVersion
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetModelName() *string {
	return s.ModelName
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetRegistryPassword() *string {
	return s.RegistryPassword
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetRegistryUsername() *string {
	return s.RegistryUsername
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetRemoveEnvironmentVariablesShrink() *string {
	return s.RemoveEnvironmentVariablesShrink
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetResetInstanceOverride() *bool {
	return s.ResetInstanceOverride
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetRestartMode() *string {
	return s.RestartMode
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetScope() *string {
	return s.Scope
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetUserImage() *string {
	return s.UserImage
}

func (s *ModifyAIDBClusterModelShrinkRequest) GetWorkerBatchSize() *int64 {
	return s.WorkerBatchSize
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetCustomOssBucketName(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.CustomOssBucketName = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetCustomOssBucketPath(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.CustomOssBucketPath = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetDBClusterId(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetDirectCommand(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.DirectCommand = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetDisplayModelName(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.DisplayModelName = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetDryRun(v bool) *ModifyAIDBClusterModelShrinkRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetEnvironmentVariablesShrink(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.EnvironmentVariablesShrink = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetExpectedRegistrationVersion(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.ExpectedRegistrationVersion = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetModelName(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.ModelName = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetRegionId(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetRegistryPassword(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.RegistryPassword = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetRegistryUsername(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.RegistryUsername = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetRemoveEnvironmentVariablesShrink(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.RemoveEnvironmentVariablesShrink = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetResetInstanceOverride(v bool) *ModifyAIDBClusterModelShrinkRequest {
	s.ResetInstanceOverride = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetRestartMode(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.RestartMode = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetScope(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.Scope = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetUserImage(v string) *ModifyAIDBClusterModelShrinkRequest {
	s.UserImage = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) SetWorkerBatchSize(v int64) *ModifyAIDBClusterModelShrinkRequest {
	s.WorkerBatchSize = &v
	return s
}

func (s *ModifyAIDBClusterModelShrinkRequest) Validate() error {
	return dara.Validate(s)
}
