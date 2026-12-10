// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAIDBClusterModelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomOssBucketName(v string) *ModifyAIDBClusterModelRequest
	GetCustomOssBucketName() *string
	SetCustomOssBucketPath(v string) *ModifyAIDBClusterModelRequest
	GetCustomOssBucketPath() *string
	SetDBClusterId(v string) *ModifyAIDBClusterModelRequest
	GetDBClusterId() *string
	SetDirectCommand(v string) *ModifyAIDBClusterModelRequest
	GetDirectCommand() *string
	SetDisplayModelName(v string) *ModifyAIDBClusterModelRequest
	GetDisplayModelName() *string
	SetDryRun(v bool) *ModifyAIDBClusterModelRequest
	GetDryRun() *bool
	SetEnvironmentVariables(v map[string]*string) *ModifyAIDBClusterModelRequest
	GetEnvironmentVariables() map[string]*string
	SetExpectedRegistrationVersion(v string) *ModifyAIDBClusterModelRequest
	GetExpectedRegistrationVersion() *string
	SetModelName(v string) *ModifyAIDBClusterModelRequest
	GetModelName() *string
	SetRegionId(v string) *ModifyAIDBClusterModelRequest
	GetRegionId() *string
	SetRegistryPassword(v string) *ModifyAIDBClusterModelRequest
	GetRegistryPassword() *string
	SetRegistryUsername(v string) *ModifyAIDBClusterModelRequest
	GetRegistryUsername() *string
	SetRemoveEnvironmentVariables(v []*string) *ModifyAIDBClusterModelRequest
	GetRemoveEnvironmentVariables() []*string
	SetResetInstanceOverride(v bool) *ModifyAIDBClusterModelRequest
	GetResetInstanceOverride() *bool
	SetRestartMode(v string) *ModifyAIDBClusterModelRequest
	GetRestartMode() *string
	SetScope(v string) *ModifyAIDBClusterModelRequest
	GetScope() *string
	SetUserImage(v string) *ModifyAIDBClusterModelRequest
	GetUserImage() *string
	SetWorkerBatchSize(v int64) *ModifyAIDBClusterModelRequest
	GetWorkerBatchSize() *int64
}

type ModifyAIDBClusterModelRequest struct {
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
	EnvironmentVariables map[string]*string `json:"EnvironmentVariables,omitempty" xml:"EnvironmentVariables,omitempty"`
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
	RemoveEnvironmentVariables []*string `json:"RemoveEnvironmentVariables,omitempty" xml:"RemoveEnvironmentVariables,omitempty" type:"Repeated"`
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

func (s ModifyAIDBClusterModelRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAIDBClusterModelRequest) GoString() string {
	return s.String()
}

func (s *ModifyAIDBClusterModelRequest) GetCustomOssBucketName() *string {
	return s.CustomOssBucketName
}

func (s *ModifyAIDBClusterModelRequest) GetCustomOssBucketPath() *string {
	return s.CustomOssBucketPath
}

func (s *ModifyAIDBClusterModelRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyAIDBClusterModelRequest) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *ModifyAIDBClusterModelRequest) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *ModifyAIDBClusterModelRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyAIDBClusterModelRequest) GetEnvironmentVariables() map[string]*string {
	return s.EnvironmentVariables
}

func (s *ModifyAIDBClusterModelRequest) GetExpectedRegistrationVersion() *string {
	return s.ExpectedRegistrationVersion
}

func (s *ModifyAIDBClusterModelRequest) GetModelName() *string {
	return s.ModelName
}

func (s *ModifyAIDBClusterModelRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyAIDBClusterModelRequest) GetRegistryPassword() *string {
	return s.RegistryPassword
}

func (s *ModifyAIDBClusterModelRequest) GetRegistryUsername() *string {
	return s.RegistryUsername
}

func (s *ModifyAIDBClusterModelRequest) GetRemoveEnvironmentVariables() []*string {
	return s.RemoveEnvironmentVariables
}

func (s *ModifyAIDBClusterModelRequest) GetResetInstanceOverride() *bool {
	return s.ResetInstanceOverride
}

func (s *ModifyAIDBClusterModelRequest) GetRestartMode() *string {
	return s.RestartMode
}

func (s *ModifyAIDBClusterModelRequest) GetScope() *string {
	return s.Scope
}

func (s *ModifyAIDBClusterModelRequest) GetUserImage() *string {
	return s.UserImage
}

func (s *ModifyAIDBClusterModelRequest) GetWorkerBatchSize() *int64 {
	return s.WorkerBatchSize
}

func (s *ModifyAIDBClusterModelRequest) SetCustomOssBucketName(v string) *ModifyAIDBClusterModelRequest {
	s.CustomOssBucketName = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetCustomOssBucketPath(v string) *ModifyAIDBClusterModelRequest {
	s.CustomOssBucketPath = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetDBClusterId(v string) *ModifyAIDBClusterModelRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetDirectCommand(v string) *ModifyAIDBClusterModelRequest {
	s.DirectCommand = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetDisplayModelName(v string) *ModifyAIDBClusterModelRequest {
	s.DisplayModelName = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetDryRun(v bool) *ModifyAIDBClusterModelRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetEnvironmentVariables(v map[string]*string) *ModifyAIDBClusterModelRequest {
	s.EnvironmentVariables = v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetExpectedRegistrationVersion(v string) *ModifyAIDBClusterModelRequest {
	s.ExpectedRegistrationVersion = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetModelName(v string) *ModifyAIDBClusterModelRequest {
	s.ModelName = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetRegionId(v string) *ModifyAIDBClusterModelRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetRegistryPassword(v string) *ModifyAIDBClusterModelRequest {
	s.RegistryPassword = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetRegistryUsername(v string) *ModifyAIDBClusterModelRequest {
	s.RegistryUsername = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetRemoveEnvironmentVariables(v []*string) *ModifyAIDBClusterModelRequest {
	s.RemoveEnvironmentVariables = v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetResetInstanceOverride(v bool) *ModifyAIDBClusterModelRequest {
	s.ResetInstanceOverride = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetRestartMode(v string) *ModifyAIDBClusterModelRequest {
	s.RestartMode = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetScope(v string) *ModifyAIDBClusterModelRequest {
	s.Scope = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetUserImage(v string) *ModifyAIDBClusterModelRequest {
	s.UserImage = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) SetWorkerBatchSize(v int64) *ModifyAIDBClusterModelRequest {
	s.WorkerBatchSize = &v
	return s
}

func (s *ModifyAIDBClusterModelRequest) Validate() error {
	return dara.Validate(s)
}
