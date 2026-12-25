// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateCustomAgentResponseBody
	GetCode() *string
	SetData(v *CreateCustomAgentResponseBodyData) *CreateCustomAgentResponseBody
	GetData() *CreateCustomAgentResponseBodyData
	SetHttpStatusCode(v int32) *CreateCustomAgentResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateCustomAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateCustomAgentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateCustomAgentResponseBody
	GetSuccess() *bool
}

type CreateCustomAgentResponseBody struct {
	// The result code of the request. The value is SUCCESS when the request succeeds.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The latest submitted configuration and status of the custom code or image agent. A successful response indicates that the request has been accepted, but the configuration may not have taken effect yet.
	//
	// This parameter is required.
	Data *CreateCustomAgentResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The value is 200 when the request succeeds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the request processing result. The value is success when the request succeeds.
	//
	// This parameter is required.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, used to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550E8400-E29B-41D4-A716-446655440000
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request was processed successfully. A value of true indicates that the request was processed successfully. However, a successful creation, update, or deletion does not mean that the backend operation is complete.
	//
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateCustomAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateCustomAgentResponseBody) GetData() *CreateCustomAgentResponseBodyData {
	return s.Data
}

func (s *CreateCustomAgentResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateCustomAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateCustomAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCustomAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateCustomAgentResponseBody) SetCode(v string) *CreateCustomAgentResponseBody {
	s.Code = &v
	return s
}

func (s *CreateCustomAgentResponseBody) SetData(v *CreateCustomAgentResponseBodyData) *CreateCustomAgentResponseBody {
	s.Data = v
	return s
}

func (s *CreateCustomAgentResponseBody) SetHttpStatusCode(v int32) *CreateCustomAgentResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateCustomAgentResponseBody) SetMessage(v string) *CreateCustomAgentResponseBody {
	s.Message = &v
	return s
}

func (s *CreateCustomAgentResponseBody) SetRequestId(v string) *CreateCustomAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCustomAgentResponseBody) SetSuccess(v bool) *CreateCustomAgentResponseBody {
	s.Success = &v
	return s
}

func (s *CreateCustomAgentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyData struct {
	// The inbound access mode.
	//
	// example:
	//
	// API_KEY
	AccessMode *string `json:"accessMode,omitempty" xml:"accessMode,omitempty"`
	// The user access scope.
	//
	// example:
	//
	// ALL
	AccessScope *string `json:"accessScope,omitempty" xml:"accessScope,omitempty"`
	// The unique identifier of the custom code or image agent. You can obtain this value from the response of CreateCustomAgent or ListCustomAgents.
	//
	// This parameter is required.
	//
	// example:
	//
	// agent-550e8400e29b41d4a716446655440000
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The NAS storage mount configuration. Currently, the AgenticFS type is supported, which is used to mount file directories in access points to agent runtime instances. This represents the latest submitted NAS mounts.
	AgenticFsMounts []*CreateCustomAgentResponseBodyDataAgenticFsMounts `json:"agenticFsMounts,omitempty" xml:"agenticFsMounts,omitempty" type:"Repeated"`
	// The latest submitted deployment artifact configuration, including the service listening port and ACR container image. To determine whether it has taken effect, check the latestVersionStatus field.
	Artifact *CreateCustomAgentResponseBodyDataArtifact `json:"artifact,omitempty" xml:"artifact,omitempty" type:"Struct"`
	// The currently saved code package information.
	CodePackageInfo *CreateCustomAgentResponseBodyDataCodePackageInfo `json:"codePackageInfo,omitempty" xml:"codePackageInfo,omitempty" type:"Struct"`
	// The creation method of the agent. For custom code or image agents, the value is CUSTOM.
	//
	// example:
	//
	// CUSTOM
	CreateMode *string `json:"createMode,omitempty" xml:"createMode,omitempty"`
	// The creation time of the agent, in ISO 8601 format. The trailing Z indicates the UTC time zone. Fractional seconds may be included.
	//
	// example:
	//
	// 2026-10-10T06:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The image source snapshot of the current active configuration version. This parameter is null before the first configuration takes effect and does not indicate the health status.
	CurrentImage *CreateCustomAgentResponseBodyDataCurrentImage `json:"currentImage,omitempty" xml:"currentImage,omitempty" type:"Struct"`
	// The recently saved source and the verified username for the source. The image may be in preparation or failed. The password is not returned.
	CustomImage *CreateCustomAgentResponseBodyDataCustomImage `json:"customImage,omitempty" xml:"customImage,omitempty" type:"Struct"`
	// The deployment method of the agent. Custom code or image agents are deployed and managed by the platform, and the value is MANAGED.
	//
	// example:
	//
	// MANAGED
	DeployType *string `json:"deployType,omitempty" xml:"deployType,omitempty"`
	// The description of the agent\"s purpose.
	//
	// example:
	//
	// A custom agent that provides conversation services
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The effective configuration version.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1
	EffectiveSpecVersion *int64 `json:"effectiveSpecVersion,omitempty" xml:"effectiveSpecVersion,omitempty"`
	// The environment variable configuration for the agent process.
	Environment *CreateCustomAgentResponseBodyDataEnvironment `json:"environment,omitempty" xml:"environment,omitempty" type:"Struct"`
	// The HTTP health check configuration for the agent. This parameter is empty if not configured.
	HealthCheck *CreateCustomAgentResponseBodyDataHealthCheck `json:"healthCheck,omitempty" xml:"healthCheck,omitempty" type:"Struct"`
	// The ID of the currently associated image cache.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// img-example
	ImageCacheId *string `json:"imageCacheId,omitempty" xml:"imageCacheId,omitempty"`
	// The cache preparation acceptance summary.
	ImageCachePreparation *CreateCustomAgentResponseBodyDataImageCachePreparation `json:"imageCachePreparation,omitempty" xml:"imageCachePreparation,omitempty" type:"Struct"`
	// The current associated image preparation task. The phase indicates the acceptance status. Query the preparation API for real-time progress. A normal save operation does not create an image preparation task.
	ImagePreparation *CreateCustomAgentResponseBodyDataImagePreparation `json:"imagePreparation,omitempty" xml:"imagePreparation,omitempty" type:"Struct"`
	// The waiting or execution error of the latest configuration version. This field is returned only when the version is waiting for retry or fails to execute.
	LatestExecutionError *CreateCustomAgentResponseBodyDataLatestExecutionError `json:"latestExecutionError,omitempty" xml:"latestExecutionError,omitempty" type:"Struct"`
	// The latest configuration version number. Updates with the same configuration may retain the original version number. This field does not indicate that the configuration has taken effect.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	LatestSpecVersion *int64 `json:"latestSpecVersion,omitempty" xml:"latestSpecVersion,omitempty"`
	// The execution status corresponding to latestSpecVersion. Valid values: pending: Waiting for execution. processing: Executing. waiting_retry: Waiting for retry. succeeded: Execution succeeded. failed: Execution failed. superseded: Superseded by a subsequent version.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// succeeded
	LatestVersionStatus *string `json:"latestVersionStatus,omitempty" xml:"latestVersionStatus,omitempty"`
	// The latest submitted log delivery configuration.
	Logging *CreateCustomAgentResponseBodyDataLogging `json:"logging,omitempty" xml:"logging,omitempty" type:"Struct"`
	// The name of the custom code or image agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-custom-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network access configuration for the agent. The actual access scope is also restricted by the workspace network configuration.
	Network *CreateCustomAgentResponseBodyDataNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The high-code agent observability configuration.
	Observability *CreateCustomAgentResponseBodyDataObservability `json:"observability,omitempty" xml:"observability,omitempty" type:"Struct"`
	// The latest submitted list of OSS directory mounts.
	OssMounts []*CreateCustomAgentResponseBodyDataOssMounts `json:"ossMounts,omitempty" xml:"ossMounts,omitempty" type:"Repeated"`
	// The list of invocation protocol configurations for the agent.
	Protocol []*CreateCustomAgentResponseBodyDataProtocol `json:"protocol,omitempty" xml:"protocol,omitempty" type:"Repeated"`
	// The region ID of the workspace to which the agent belongs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The ARN of the RAM role used by the agent to access user cloud resources.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/agentcore-runtime-role
	RoleArn *string `json:"roleArn,omitempty" xml:"roleArn,omitempty"`
	// The latest submitted runtime configuration, including compute specifications, session policy, and elastic policy.
	Runtime *CreateCustomAgentResponseBodyDataRuntime `json:"runtime,omitempty" xml:"runtime,omitempty" type:"Struct"`
	// The number of instances by sandbox phase. Keys include PENDING (creating or initializing), RUNNING (running), HIBERNATING (hibernating), HIBERNATED (hibernated), RESUMING (resuming), TERMINATING (terminating), and FAILED (failed). Only phases that actually occur are returned. Missing keys are treated as 0.
	SandboxPhaseCounts map[string]*int64 `json:"sandboxPhaseCounts,omitempty" xml:"sandboxPhaseCounts,omitempty"`
	// The overall status of the agent. Valid values: Creating: The agent is being created. Running: The agent is running. Failed: The agent failed. Updating: The agent is being updated. Deleting: The agent is being deleted. Deleted: The agent is deleted. To check the execution progress of the latest configuration, query latestVersionStatus.
	//
	// This parameter is required.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The time when the agent was last updated. The time is in ISO 8601 format, with a trailing Z indicating the UTC time zone. Fractional seconds may be included.
	//
	// example:
	//
	// 2026-10-10T06:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The image cache switch.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	UseImageCache *bool `json:"useImageCache,omitempty" xml:"useImageCache,omitempty"`
	// The ID of the workspace to which the custom code or image agent belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-a1b2c3d4e5f6
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s CreateCustomAgentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyData) GetAccessMode() *string {
	return s.AccessMode
}

func (s *CreateCustomAgentResponseBodyData) GetAccessScope() *string {
	return s.AccessScope
}

func (s *CreateCustomAgentResponseBodyData) GetAgentId() *string {
	return s.AgentId
}

func (s *CreateCustomAgentResponseBodyData) GetAgenticFsMounts() []*CreateCustomAgentResponseBodyDataAgenticFsMounts {
	return s.AgenticFsMounts
}

func (s *CreateCustomAgentResponseBodyData) GetArtifact() *CreateCustomAgentResponseBodyDataArtifact {
	return s.Artifact
}

func (s *CreateCustomAgentResponseBodyData) GetCodePackageInfo() *CreateCustomAgentResponseBodyDataCodePackageInfo {
	return s.CodePackageInfo
}

func (s *CreateCustomAgentResponseBodyData) GetCreateMode() *string {
	return s.CreateMode
}

func (s *CreateCustomAgentResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CreateCustomAgentResponseBodyData) GetCurrentImage() *CreateCustomAgentResponseBodyDataCurrentImage {
	return s.CurrentImage
}

func (s *CreateCustomAgentResponseBodyData) GetCustomImage() *CreateCustomAgentResponseBodyDataCustomImage {
	return s.CustomImage
}

func (s *CreateCustomAgentResponseBodyData) GetDeployType() *string {
	return s.DeployType
}

func (s *CreateCustomAgentResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *CreateCustomAgentResponseBodyData) GetEffectiveSpecVersion() *int64 {
	return s.EffectiveSpecVersion
}

func (s *CreateCustomAgentResponseBodyData) GetEnvironment() *CreateCustomAgentResponseBodyDataEnvironment {
	return s.Environment
}

func (s *CreateCustomAgentResponseBodyData) GetHealthCheck() *CreateCustomAgentResponseBodyDataHealthCheck {
	return s.HealthCheck
}

func (s *CreateCustomAgentResponseBodyData) GetImageCacheId() *string {
	return s.ImageCacheId
}

func (s *CreateCustomAgentResponseBodyData) GetImageCachePreparation() *CreateCustomAgentResponseBodyDataImageCachePreparation {
	return s.ImageCachePreparation
}

func (s *CreateCustomAgentResponseBodyData) GetImagePreparation() *CreateCustomAgentResponseBodyDataImagePreparation {
	return s.ImagePreparation
}

func (s *CreateCustomAgentResponseBodyData) GetLatestExecutionError() *CreateCustomAgentResponseBodyDataLatestExecutionError {
	return s.LatestExecutionError
}

func (s *CreateCustomAgentResponseBodyData) GetLatestSpecVersion() *int64 {
	return s.LatestSpecVersion
}

func (s *CreateCustomAgentResponseBodyData) GetLatestVersionStatus() *string {
	return s.LatestVersionStatus
}

func (s *CreateCustomAgentResponseBodyData) GetLogging() *CreateCustomAgentResponseBodyDataLogging {
	return s.Logging
}

func (s *CreateCustomAgentResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateCustomAgentResponseBodyData) GetNetwork() *CreateCustomAgentResponseBodyDataNetwork {
	return s.Network
}

func (s *CreateCustomAgentResponseBodyData) GetObservability() *CreateCustomAgentResponseBodyDataObservability {
	return s.Observability
}

func (s *CreateCustomAgentResponseBodyData) GetOssMounts() []*CreateCustomAgentResponseBodyDataOssMounts {
	return s.OssMounts
}

func (s *CreateCustomAgentResponseBodyData) GetProtocol() []*CreateCustomAgentResponseBodyDataProtocol {
	return s.Protocol
}

func (s *CreateCustomAgentResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateCustomAgentResponseBodyData) GetRoleArn() *string {
	return s.RoleArn
}

func (s *CreateCustomAgentResponseBodyData) GetRuntime() *CreateCustomAgentResponseBodyDataRuntime {
	return s.Runtime
}

func (s *CreateCustomAgentResponseBodyData) GetSandboxPhaseCounts() map[string]*int64 {
	return s.SandboxPhaseCounts
}

func (s *CreateCustomAgentResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CreateCustomAgentResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CreateCustomAgentResponseBodyData) GetUseImageCache() *bool {
	return s.UseImageCache
}

func (s *CreateCustomAgentResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateCustomAgentResponseBodyData) SetAccessMode(v string) *CreateCustomAgentResponseBodyData {
	s.AccessMode = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetAccessScope(v string) *CreateCustomAgentResponseBodyData {
	s.AccessScope = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetAgentId(v string) *CreateCustomAgentResponseBodyData {
	s.AgentId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetAgenticFsMounts(v []*CreateCustomAgentResponseBodyDataAgenticFsMounts) *CreateCustomAgentResponseBodyData {
	s.AgenticFsMounts = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetArtifact(v *CreateCustomAgentResponseBodyDataArtifact) *CreateCustomAgentResponseBodyData {
	s.Artifact = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCodePackageInfo(v *CreateCustomAgentResponseBodyDataCodePackageInfo) *CreateCustomAgentResponseBodyData {
	s.CodePackageInfo = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCreateMode(v string) *CreateCustomAgentResponseBodyData {
	s.CreateMode = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCreatedAt(v string) *CreateCustomAgentResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCurrentImage(v *CreateCustomAgentResponseBodyDataCurrentImage) *CreateCustomAgentResponseBodyData {
	s.CurrentImage = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCustomImage(v *CreateCustomAgentResponseBodyDataCustomImage) *CreateCustomAgentResponseBodyData {
	s.CustomImage = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetDeployType(v string) *CreateCustomAgentResponseBodyData {
	s.DeployType = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetDescription(v string) *CreateCustomAgentResponseBodyData {
	s.Description = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetEffectiveSpecVersion(v int64) *CreateCustomAgentResponseBodyData {
	s.EffectiveSpecVersion = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetEnvironment(v *CreateCustomAgentResponseBodyDataEnvironment) *CreateCustomAgentResponseBodyData {
	s.Environment = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetHealthCheck(v *CreateCustomAgentResponseBodyDataHealthCheck) *CreateCustomAgentResponseBodyData {
	s.HealthCheck = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetImageCacheId(v string) *CreateCustomAgentResponseBodyData {
	s.ImageCacheId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetImageCachePreparation(v *CreateCustomAgentResponseBodyDataImageCachePreparation) *CreateCustomAgentResponseBodyData {
	s.ImageCachePreparation = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetImagePreparation(v *CreateCustomAgentResponseBodyDataImagePreparation) *CreateCustomAgentResponseBodyData {
	s.ImagePreparation = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetLatestExecutionError(v *CreateCustomAgentResponseBodyDataLatestExecutionError) *CreateCustomAgentResponseBodyData {
	s.LatestExecutionError = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetLatestSpecVersion(v int64) *CreateCustomAgentResponseBodyData {
	s.LatestSpecVersion = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetLatestVersionStatus(v string) *CreateCustomAgentResponseBodyData {
	s.LatestVersionStatus = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetLogging(v *CreateCustomAgentResponseBodyDataLogging) *CreateCustomAgentResponseBodyData {
	s.Logging = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetName(v string) *CreateCustomAgentResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetNetwork(v *CreateCustomAgentResponseBodyDataNetwork) *CreateCustomAgentResponseBodyData {
	s.Network = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetObservability(v *CreateCustomAgentResponseBodyDataObservability) *CreateCustomAgentResponseBodyData {
	s.Observability = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetOssMounts(v []*CreateCustomAgentResponseBodyDataOssMounts) *CreateCustomAgentResponseBodyData {
	s.OssMounts = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetProtocol(v []*CreateCustomAgentResponseBodyDataProtocol) *CreateCustomAgentResponseBodyData {
	s.Protocol = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetRegionId(v string) *CreateCustomAgentResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetRoleArn(v string) *CreateCustomAgentResponseBodyData {
	s.RoleArn = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetRuntime(v *CreateCustomAgentResponseBodyDataRuntime) *CreateCustomAgentResponseBodyData {
	s.Runtime = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetSandboxPhaseCounts(v map[string]*int64) *CreateCustomAgentResponseBodyData {
	s.SandboxPhaseCounts = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetStatus(v string) *CreateCustomAgentResponseBodyData {
	s.Status = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetUpdatedAt(v string) *CreateCustomAgentResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetUseImageCache(v bool) *CreateCustomAgentResponseBodyData {
	s.UseImageCache = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetWorkspaceId(v string) *CreateCustomAgentResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) Validate() error {
	if s.AgenticFsMounts != nil {
		for _, item := range s.AgenticFsMounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Artifact != nil {
		if err := s.Artifact.Validate(); err != nil {
			return err
		}
	}
	if s.CodePackageInfo != nil {
		if err := s.CodePackageInfo.Validate(); err != nil {
			return err
		}
	}
	if s.CurrentImage != nil {
		if err := s.CurrentImage.Validate(); err != nil {
			return err
		}
	}
	if s.CustomImage != nil {
		if err := s.CustomImage.Validate(); err != nil {
			return err
		}
	}
	if s.Environment != nil {
		if err := s.Environment.Validate(); err != nil {
			return err
		}
	}
	if s.HealthCheck != nil {
		if err := s.HealthCheck.Validate(); err != nil {
			return err
		}
	}
	if s.ImageCachePreparation != nil {
		if err := s.ImageCachePreparation.Validate(); err != nil {
			return err
		}
	}
	if s.ImagePreparation != nil {
		if err := s.ImagePreparation.Validate(); err != nil {
			return err
		}
	}
	if s.LatestExecutionError != nil {
		if err := s.LatestExecutionError.Validate(); err != nil {
			return err
		}
	}
	if s.Logging != nil {
		if err := s.Logging.Validate(); err != nil {
			return err
		}
	}
	if s.Network != nil {
		if err := s.Network.Validate(); err != nil {
			return err
		}
	}
	if s.Observability != nil {
		if err := s.Observability.Validate(); err != nil {
			return err
		}
	}
	if s.OssMounts != nil {
		for _, item := range s.OssMounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Protocol != nil {
		for _, item := range s.Protocol {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Runtime != nil {
		if err := s.Runtime.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataAgenticFsMounts struct {
	// The NAS access point ID. Optional. Provided in pairs with fileSystemId. Must correspond to the server. Used for edit echo and RAM authorization.
	//
	// example:
	//
	// ap-0123456789abcdef0
	AccessPointId *string `json:"accessPointId,omitempty" xml:"accessPointId,omitempty"`
	// The NAS file system ID. Optional. Provided in pairs with accessPointId. Must correspond to the server. Used for edit echo and RAM authorization.
	//
	// example:
	//
	// 0123456789
	FileSystemId *string `json:"fileSystemId,omitempty" xml:"fileSystemId,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets cannot be duplicated or form parent-child overrides, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/agenticfs/data
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The relative directory within the mounted access point.
	//
	// example:
	//
	// workspace/data
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether the mount is read-only. A value of true indicates read-only, and a value of false indicates read and write.
	//
	// example:
	//
	// false
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
	// The AgenticFS access point domain name used for mounting.
	//
	// example:
	//
	// ap-0123456789abcdef0.0123456789-vlm36.cn-hangzhou.nas.aliyuncs.com
	Server *string `json:"server,omitempty" xml:"server,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataAgenticFsMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataAgenticFsMounts) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) GetPath() *string {
	return s.Path
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) GetServer() *string {
	return s.Server
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) SetAccessPointId(v string) *CreateCustomAgentResponseBodyDataAgenticFsMounts {
	s.AccessPointId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) SetFileSystemId(v string) *CreateCustomAgentResponseBodyDataAgenticFsMounts {
	s.FileSystemId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) SetMountPath(v string) *CreateCustomAgentResponseBodyDataAgenticFsMounts {
	s.MountPath = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) SetPath(v string) *CreateCustomAgentResponseBodyDataAgenticFsMounts {
	s.Path = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) SetReadOnly(v bool) *CreateCustomAgentResponseBodyDataAgenticFsMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) SetServer(v string) *CreateCustomAgentResponseBodyDataAgenticFsMounts {
	s.Server = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataAgenticFsMounts) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataArtifact struct {
	// The code package deployment configuration. This is mutually exclusive with container. The code package uses the ZIP or TAR.GZ format. Dependencies are packaged by the user. The platform does not install dependencies or perform online builds.
	Code *CreateCustomAgentResponseBodyDataArtifactCode `json:"code,omitempty" xml:"code,omitempty" type:"Struct"`
	// The latest submitted ACR container image configuration.
	Container *CreateCustomAgentResponseBodyDataArtifactContainer `json:"container,omitempty" xml:"container,omitempty" type:"Struct"`
	// The TCP port listened on by the agent service.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataArtifact) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataArtifact) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataArtifact) GetCode() *CreateCustomAgentResponseBodyDataArtifactCode {
	return s.Code
}

func (s *CreateCustomAgentResponseBodyDataArtifact) GetContainer() *CreateCustomAgentResponseBodyDataArtifactContainer {
	return s.Container
}

func (s *CreateCustomAgentResponseBodyDataArtifact) GetPort() *int32 {
	return s.Port
}

func (s *CreateCustomAgentResponseBodyDataArtifact) SetCode(v *CreateCustomAgentResponseBodyDataArtifactCode) *CreateCustomAgentResponseBodyDataArtifact {
	s.Code = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifact) SetContainer(v *CreateCustomAgentResponseBodyDataArtifactContainer) *CreateCustomAgentResponseBodyDataArtifact {
	s.Container = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifact) SetPort(v int32) *CreateCustomAgentResponseBodyDataArtifact {
	s.Port = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifact) Validate() error {
	if s.Code != nil {
		if err := s.Code.Validate(); err != nil {
			return err
		}
	}
	if s.Container != nil {
		if err := s.Container.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataArtifactCode struct {
	// The startup command for the code package. This parameter is required in code package mode. The working directory is the root directory of the extracted code, which is /code. Example: python main.py. Quotes and escape characters are supported. Environment variables, pipes, and logical operations are not automatically expanded. For complex commands, use a script within the package.
	//
	// This parameter is required.
	//
	// example:
	//
	// python main.py
	Entrypoint *string `json:"entrypoint,omitempty" xml:"entrypoint,omitempty"`
	// The identifier of the code runtime environment for the currently saved configuration. The runtime image uses a saved snapshot. Adding a new version to the catalog does not automatically change the existing configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// python3.12
	LanguageRuntime *string `json:"languageRuntime,omitempty" xml:"languageRuntime,omitempty"`
	// The oss:// address of the platform-fixed code package referenced by the currently saved configuration. It does not include the signature parameters of the source HTTPS link. You can use this to reuse an existing code package. To download the content, call GetAgentCodePackageDownloadUrl.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://agentcore-platform-example/code-packages/workspaces/ws-a1b2c3d4e5f6/550e8400-e29b-41d4-a716-446655440000/package.zip
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataArtifactCode) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataArtifactCode) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataArtifactCode) GetEntrypoint() *string {
	return s.Entrypoint
}

func (s *CreateCustomAgentResponseBodyDataArtifactCode) GetLanguageRuntime() *string {
	return s.LanguageRuntime
}

func (s *CreateCustomAgentResponseBodyDataArtifactCode) GetSourceUri() *string {
	return s.SourceUri
}

func (s *CreateCustomAgentResponseBodyDataArtifactCode) SetEntrypoint(v string) *CreateCustomAgentResponseBodyDataArtifactCode {
	s.Entrypoint = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactCode) SetLanguageRuntime(v string) *CreateCustomAgentResponseBodyDataArtifactCode {
	s.LanguageRuntime = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactCode) SetSourceUri(v string) *CreateCustomAgentResponseBodyDataArtifactCode {
	s.SourceUri = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactCode) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataArtifactContainer struct {
	// The account to which the ACR image belongs. By default, this parameter is processed as current. For cross-account access, use other.
	//
	// example:
	//
	// other
	AccountType *string `json:"accountType,omitempty" xml:"accountType,omitempty"`
	// The custom executable program and startup parameters. If not configured, the default startup method of the image is used.
	//
	// example:
	//
	// python app.py
	Entrypoint *string `json:"entrypoint,omitempty" xml:"entrypoint,omitempty"`
	// The original image address for cross-account ACR. This parameter is required when the source is explicitly submitted. Specify registry/namespace/repo:tag or registry/namespace/repo@sha256:<64-character lowercase hexadecimal>. Omit the protocol prefix. Both address formats support direct pull and caching.
	//
	// example:
	//
	// registry.example.cn-hangzhou.cr.aliyuncs.com/team/agent:v1
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The ID of the ACR instance to which the image repository belongs.
	//
	// example:
	//
	// cri-a1b2c3d4e5f6
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The instance name in the current workspace mapping. This field is empty if the mapping is missing.
	//
	// example:
	//
	// Production image instance
	InstanceName *string `json:"instanceName,omitempty" xml:"instanceName,omitempty"`
	// The namespace to which the ACR image repository belongs.
	//
	// example:
	//
	// my-agent
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The ARN of the pull role in the current workspace mapping. A new value is returned after the role is changed. This field is empty if the mapping is missing.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/acr-pull
	PullRoleArn *string `json:"pullRoleArn,omitempty" xml:"pullRoleArn,omitempty"`
	// The name of the image repository in the ACR namespace.
	//
	// example:
	//
	// chat-agent
	Repo *string `json:"repo,omitempty" xml:"repo,omitempty"`
	// The digest of the latest saved agent version. For tag sources, the digest resolved at submission is returned. For digest sources, the digest specified at submission is returned. The existence of the image is subject to the actual pull or cache task results. This field is empty if the digest is missing for historical versions.
	//
	// example:
	//
	// sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	ResolvedDigest *string `json:"resolvedDigest,omitempty" xml:"resolvedDigest,omitempty"`
	// The latest submitted image tag.
	//
	// example:
	//
	// v1.0.0
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty"`
	// The image source type. A value of acr indicates an ACR image, and custom indicates a custom image source. For the configuration of the corresponding source, refer to the descriptions of artifact.container and customImage.
	//
	// This parameter is required.
	//
	// example:
	//
	// acr
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataArtifactContainer) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataArtifactContainer) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetAccountType() *string {
	return s.AccountType
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetEntrypoint() *string {
	return s.Entrypoint
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetImage() *string {
	return s.Image
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetInstanceName() *string {
	return s.InstanceName
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetPullRoleArn() *string {
	return s.PullRoleArn
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetRepo() *string {
	return s.Repo
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetResolvedDigest() *string {
	return s.ResolvedDigest
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetTag() *string {
	return s.Tag
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetAccountType(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.AccountType = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetEntrypoint(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.Entrypoint = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetImage(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.Image = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetInstanceId(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.InstanceId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetInstanceName(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.InstanceName = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetNamespace(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.Namespace = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetPullRoleArn(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.PullRoleArn = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetRepo(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.Repo = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetResolvedDigest(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.ResolvedDigest = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetTag(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.Tag = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) SetType(v string) *CreateCustomAgentResponseBodyDataArtifactContainer {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataArtifactContainer) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataCodePackageInfo struct {
	// The CRC64 checksum of the code package object.
	//
	// example:
	//
	// 456
	Crc64 *string `json:"crc64,omitempty" xml:"crc64,omitempty"`
	// The ETag of the code package object.
	//
	// example:
	//
	// fixed-etag
	Etag *string `json:"etag,omitempty" xml:"etag,omitempty"`
	// The original file name of the code package.
	//
	// example:
	//
	// main.zip
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The compressed size of the code package.
	//
	// example:
	//
	// 123
	FileSize *int64 `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
	// The format of the code package.
	//
	// example:
	//
	// zip
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataCodePackageInfo) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataCodePackageInfo) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) GetCrc64() *string {
	return s.Crc64
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) GetEtag() *string {
	return s.Etag
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) GetFileName() *string {
	return s.FileName
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) GetFileSize() *int64 {
	return s.FileSize
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) GetFormat() *string {
	return s.Format
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) SetCrc64(v string) *CreateCustomAgentResponseBodyDataCodePackageInfo {
	s.Crc64 = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) SetEtag(v string) *CreateCustomAgentResponseBodyDataCodePackageInfo {
	s.Etag = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) SetFileName(v string) *CreateCustomAgentResponseBodyDataCodePackageInfo {
	s.FileName = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) SetFileSize(v int64) *CreateCustomAgentResponseBodyDataCodePackageInfo {
	s.FileSize = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) SetFormat(v string) *CreateCustomAgentResponseBodyDataCodePackageInfo {
	s.Format = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCodePackageInfo) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataCurrentImage struct {
	// The digest of the current active image. If the latest submission has not taken effect or has failed, the value of the active version is used. If there is no active version or the historical digest is unknown, this parameter is empty.
	//
	// example:
	//
	// sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	Digest *string `json:"digest,omitempty" xml:"digest,omitempty"`
	// The original image address for the custom source.
	//
	// example:
	//
	// registry.example.com/team/agent:v1
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The instance ID for the ACR source.
	//
	// example:
	//
	// cri-example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The namespace for the ACR source.
	//
	// example:
	//
	// team
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The dedicated pull network for the custom source.
	PullNetwork *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork `json:"pullNetwork,omitempty" xml:"pullNetwork,omitempty" type:"Struct"`
	// The repository name for the ACR source.
	//
	// example:
	//
	// agent
	Repo *string `json:"repo,omitempty" xml:"repo,omitempty"`
	// The certificate exception option for the custom source.
	//
	// example:
	//
	// false
	SkipTlsVerify *bool `json:"skipTlsVerify,omitempty" xml:"skipTlsVerify,omitempty"`
	// The image source type of the current active version.
	//
	// example:
	//
	// custom
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The tag for the ACR source.
	//
	// example:
	//
	// v1
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty"`
	// The source username for the valid image.
	//
	// example:
	//
	// reader
	Username *string `json:"username,omitempty" xml:"username,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataCurrentImage) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataCurrentImage) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetDigest() *string {
	return s.Digest
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetImage() *string {
	return s.Image
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetPullNetwork() *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	return s.PullNetwork
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetRepo() *string {
	return s.Repo
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetSkipTlsVerify() *bool {
	return s.SkipTlsVerify
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetTag() *string {
	return s.Tag
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) GetUsername() *string {
	return s.Username
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetDigest(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.Digest = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetImage(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.Image = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetInstanceId(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.InstanceId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetNamespace(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.Namespace = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetPullNetwork(v *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.PullNetwork = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetRepo(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.Repo = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetSkipTlsVerify(v bool) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.SkipTlsVerify = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetSourceType(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.SourceType = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetTag(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.Tag = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) SetUsername(v string) *CreateCustomAgentResponseBodyDataCurrentImage {
	s.Username = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImage) Validate() error {
	if s.PullNetwork != nil {
		if err := s.PullNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataCurrentImagePullNetwork struct {
	// The vSwitch ID. This parameter is required when type is set to vpc and must belong to the selected VPC.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The network type. This parameter is required when pullNetwork is submitted and is validated by the backend. A default public network is created, which is independent of the agent runtime network.
	//
	// example:
	//
	// public
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The vSwitch ID. This parameter is required when type is set to vpc and must belong to the selected VPC.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The VPC ID. This parameter is required when type is set to vpc. The associated account and region are validated by the backend.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetSecurityGroupId(v string) *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetType(v string) *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetVSwitchId(v string) *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.VSwitchId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetVpcId(v string) *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.VpcId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCurrentImagePullNetwork) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataCustomImage struct {
	// The latest saved source address, which may still be in preparation.
	//
	// example:
	//
	// registry.example.com/team/agent:v1
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The saved dedicated pull network.
	PullNetwork *CreateCustomAgentResponseBodyDataCustomImagePullNetwork `json:"pullNetwork,omitempty" xml:"pullNetwork,omitempty" type:"Struct"`
	// The saved HTTPS certificate exception option.
	//
	// example:
	//
	// false
	SkipTlsVerify *bool `json:"skipTlsVerify,omitempty" xml:"skipTlsVerify,omitempty"`
	// The verified source username.
	//
	// example:
	//
	// reader
	Username *string `json:"username,omitempty" xml:"username,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataCustomImage) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataCustomImage) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) GetImage() *string {
	return s.Image
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) GetPullNetwork() *CreateCustomAgentResponseBodyDataCustomImagePullNetwork {
	return s.PullNetwork
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) GetSkipTlsVerify() *bool {
	return s.SkipTlsVerify
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) GetUsername() *string {
	return s.Username
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) SetImage(v string) *CreateCustomAgentResponseBodyDataCustomImage {
	s.Image = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) SetPullNetwork(v *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) *CreateCustomAgentResponseBodyDataCustomImage {
	s.PullNetwork = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) SetSkipTlsVerify(v bool) *CreateCustomAgentResponseBodyDataCustomImage {
	s.SkipTlsVerify = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) SetUsername(v string) *CreateCustomAgentResponseBodyDataCustomImage {
	s.Username = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImage) Validate() error {
	if s.PullNetwork != nil {
		if err := s.PullNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataCustomImagePullNetwork struct {
	// The vSwitch ID. This parameter is required when type is set to vpc and must belong to the selected VPC.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The network type. This parameter is required when pullNetwork is submitted and is validated by the backend. A default public network is created, which is independent of the agent runtime network.
	//
	// example:
	//
	// public
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The vSwitch ID. This parameter is required when type is set to vpc and must belong to the selected VPC.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The VPC ID. This parameter is required when type is set to vpc. The associated account and region are validated by the backend.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataCustomImagePullNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataCustomImagePullNetwork) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) SetSecurityGroupId(v string) *CreateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) SetType(v string) *CreateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) SetVSwitchId(v string) *CreateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.VSwitchId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) SetVpcId(v string) *CreateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.VpcId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCustomImagePullNetwork) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataEnvironment struct {
	// The latest submitted list of environment variables.
	Variables []*CreateCustomAgentResponseBodyDataEnvironmentVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Repeated"`
}

func (s CreateCustomAgentResponseBodyDataEnvironment) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataEnvironment) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataEnvironment) GetVariables() []*CreateCustomAgentResponseBodyDataEnvironmentVariables {
	return s.Variables
}

func (s *CreateCustomAgentResponseBodyDataEnvironment) SetVariables(v []*CreateCustomAgentResponseBodyDataEnvironmentVariables) *CreateCustomAgentResponseBodyDataEnvironment {
	s.Variables = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataEnvironment) Validate() error {
	if s.Variables != nil {
		for _, item := range s.Variables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataEnvironmentVariables struct {
	// The name of the environment variable.
	//
	// This parameter is required.
	//
	// example:
	//
	// LOG_LEVEL
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The string value of the environment variable. Empty strings are allowed.
	//
	// This parameter is required.
	//
	// example:
	//
	// info
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataEnvironmentVariables) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataEnvironmentVariables) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataEnvironmentVariables) GetName() *string {
	return s.Name
}

func (s *CreateCustomAgentResponseBodyDataEnvironmentVariables) GetValue() *string {
	return s.Value
}

func (s *CreateCustomAgentResponseBodyDataEnvironmentVariables) SetName(v string) *CreateCustomAgentResponseBodyDataEnvironmentVariables {
	s.Name = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataEnvironmentVariables) SetValue(v string) *CreateCustomAgentResponseBodyDataEnvironmentVariables {
	s.Value = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataEnvironmentVariables) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataHealthCheck struct {
	// Deprecated
	//
	// This parameter does not take effect.
	//
	// example:
	//
	// 1
	HealthyThreshold *int32 `json:"healthyThreshold,omitempty" xml:"healthyThreshold,omitempty"`
	// The interval between two health checks, in seconds.
	//
	// example:
	//
	// 10
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// The HTTP Health Check Path.
	//
	// example:
	//
	// /healthz
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The port accessed for HTTP health checks.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The timeout period for a single health check, in seconds.
	//
	// example:
	//
	// 2
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The number of consecutive health check failures required to mark the agent as unhealthy.
	//
	// example:
	//
	// 3
	UnhealthyThreshold *int32 `json:"unhealthyThreshold,omitempty" xml:"unhealthyThreshold,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataHealthCheck) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataHealthCheck) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) GetPath() *string {
	return s.Path
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) GetPort() *int32 {
	return s.Port
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) SetHealthyThreshold(v int32) *CreateCustomAgentResponseBodyDataHealthCheck {
	s.HealthyThreshold = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) SetIntervalSeconds(v int32) *CreateCustomAgentResponseBodyDataHealthCheck {
	s.IntervalSeconds = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) SetPath(v string) *CreateCustomAgentResponseBodyDataHealthCheck {
	s.Path = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) SetPort(v int32) *CreateCustomAgentResponseBodyDataHealthCheck {
	s.Port = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) SetTimeoutSeconds(v int32) *CreateCustomAgentResponseBodyDataHealthCheck {
	s.TimeoutSeconds = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) SetUnhealthyThreshold(v int32) *CreateCustomAgentResponseBodyDataHealthCheck {
	s.UnhealthyThreshold = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataHealthCheck) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataImageCachePreparation struct {
	// The ID of the associated cache.
	//
	// This parameter is required.
	//
	// example:
	//
	// img-example
	ImageId *string `json:"imageId,omitempty" xml:"imageId,omitempty"`
	// The cache status at the time of acceptance.
	//
	// This parameter is required.
	//
	// example:
	//
	// PENDING
	StatusAtAcceptance *string `json:"statusAtAcceptance,omitempty" xml:"statusAtAcceptance,omitempty"`
	// The acceptance status of the cache preparation.
	//
	// This parameter is required.
	//
	// example:
	//
	// ACCEPTED
	SubmissionStatus *string `json:"submissionStatus,omitempty" xml:"submissionStatus,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataImageCachePreparation) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataImageCachePreparation) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataImageCachePreparation) GetImageId() *string {
	return s.ImageId
}

func (s *CreateCustomAgentResponseBodyDataImageCachePreparation) GetStatusAtAcceptance() *string {
	return s.StatusAtAcceptance
}

func (s *CreateCustomAgentResponseBodyDataImageCachePreparation) GetSubmissionStatus() *string {
	return s.SubmissionStatus
}

func (s *CreateCustomAgentResponseBodyDataImageCachePreparation) SetImageId(v string) *CreateCustomAgentResponseBodyDataImageCachePreparation {
	s.ImageId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataImageCachePreparation) SetStatusAtAcceptance(v string) *CreateCustomAgentResponseBodyDataImageCachePreparation {
	s.StatusAtAcceptance = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataImageCachePreparation) SetSubmissionStatus(v string) *CreateCustomAgentResponseBodyDataImageCachePreparation {
	s.SubmissionStatus = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataImageCachePreparation) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataImagePreparation struct {
	// The current image preparation phase. Configuration acceptance does not mean successful deployment.
	//
	// example:
	//
	// QUEUED
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// The task ID submitted from the console. This is not the RM operation ID.
	//
	// example:
	//
	// agent-example:1
	PreparationId *string `json:"preparationId,omitempty" xml:"preparationId,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataImagePreparation) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataImagePreparation) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataImagePreparation) GetPhase() *string {
	return s.Phase
}

func (s *CreateCustomAgentResponseBodyDataImagePreparation) GetPreparationId() *string {
	return s.PreparationId
}

func (s *CreateCustomAgentResponseBodyDataImagePreparation) SetPhase(v string) *CreateCustomAgentResponseBodyDataImagePreparation {
	s.Phase = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataImagePreparation) SetPreparationId(v string) *CreateCustomAgentResponseBodyDataImagePreparation {
	s.PreparationId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataImagePreparation) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataLatestExecutionError struct {
	// The reason code for the waiting or execution failure of the latest configuration, used to determine the subsequent processing method.
	//
	// This parameter is required.
	//
	// example:
	//
	// AgentExecutionFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The description of the reason why the latest configuration is waiting or failed to execute. Refer to code and retryable to determine what to do next.
	//
	// This parameter is required.
	//
	// example:
	//
	// Agent execution failed. Check the configuration and resubmit
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Specifies whether automatic retry is enabled. If the value is true, you can query again later. If the value is false, check and fix the configuration based on the reason, and then resubmit.
	//
	// This parameter is required.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataLatestExecutionError) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataLatestExecutionError) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataLatestExecutionError) GetCode() *string {
	return s.Code
}

func (s *CreateCustomAgentResponseBodyDataLatestExecutionError) GetMessage() *string {
	return s.Message
}

func (s *CreateCustomAgentResponseBodyDataLatestExecutionError) GetRetryable() *bool {
	return s.Retryable
}

func (s *CreateCustomAgentResponseBodyDataLatestExecutionError) SetCode(v string) *CreateCustomAgentResponseBodyDataLatestExecutionError {
	s.Code = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataLatestExecutionError) SetMessage(v string) *CreateCustomAgentResponseBodyDataLatestExecutionError {
	s.Message = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataLatestExecutionError) SetRetryable(v bool) *CreateCustomAgentResponseBodyDataLatestExecutionError {
	s.Retryable = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataLatestExecutionError) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataLogging struct {
	// The SLS log delivery destination.
	Sls *CreateCustomAgentResponseBodyDataLoggingSls `json:"sls,omitempty" xml:"sls,omitempty" type:"Struct"`
}

func (s CreateCustomAgentResponseBodyDataLogging) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataLogging) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataLogging) GetSls() *CreateCustomAgentResponseBodyDataLoggingSls {
	return s.Sls
}

func (s *CreateCustomAgentResponseBodyDataLogging) SetSls(v *CreateCustomAgentResponseBodyDataLoggingSls) *CreateCustomAgentResponseBodyDataLogging {
	s.Sls = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataLogging) Validate() error {
	if s.Sls != nil {
		if err := s.Sls.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataLoggingSls struct {
	// The name of the SLS Logstore that receives agent logs.
	//
	// example:
	//
	// agent-runtime
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The name of the SLS project that receives agent logs.
	//
	// example:
	//
	// my-agent-logs
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataLoggingSls) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataLoggingSls) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataLoggingSls) GetLogstore() *string {
	return s.Logstore
}

func (s *CreateCustomAgentResponseBodyDataLoggingSls) GetProject() *string {
	return s.Project
}

func (s *CreateCustomAgentResponseBodyDataLoggingSls) SetLogstore(v string) *CreateCustomAgentResponseBodyDataLoggingSls {
	s.Logstore = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataLoggingSls) SetProject(v string) *CreateCustomAgentResponseBodyDataLoggingSls {
	s.Project = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataLoggingSls) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataNetwork struct {
	// The Internet access configuration for the agent. If this parameter is not configured, Internet access is allowed on the agent side but remains restricted by the workspace configuration.
	AccessInternet *CreateCustomAgentResponseBodyDataNetworkAccessInternet `json:"accessInternet,omitempty" xml:"accessInternet,omitempty" type:"Struct"`
	// The user VPC access configuration for the agent. If this parameter is not configured, user VPC access is allowed on the agent side but remains restricted by the workspace configuration.
	AccessVpc *CreateCustomAgentResponseBodyDataNetworkAccessVpc `json:"accessVpc,omitempty" xml:"accessVpc,omitempty" type:"Struct"`
}

func (s CreateCustomAgentResponseBodyDataNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataNetwork) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataNetwork) GetAccessInternet() *CreateCustomAgentResponseBodyDataNetworkAccessInternet {
	return s.AccessInternet
}

func (s *CreateCustomAgentResponseBodyDataNetwork) GetAccessVpc() *CreateCustomAgentResponseBodyDataNetworkAccessVpc {
	return s.AccessVpc
}

func (s *CreateCustomAgentResponseBodyDataNetwork) SetAccessInternet(v *CreateCustomAgentResponseBodyDataNetworkAccessInternet) *CreateCustomAgentResponseBodyDataNetwork {
	s.AccessInternet = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataNetwork) SetAccessVpc(v *CreateCustomAgentResponseBodyDataNetworkAccessVpc) *CreateCustomAgentResponseBodyDataNetwork {
	s.AccessVpc = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataNetwork) Validate() error {
	if s.AccessInternet != nil {
		if err := s.AccessInternet.Validate(); err != nil {
			return err
		}
	}
	if s.AccessVpc != nil {
		if err := s.AccessVpc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataNetworkAccessInternet struct {
	// Specifies whether Internet access is allowed on the agent side. The actual access remains restricted by the workspace configuration.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataNetworkAccessInternet) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataNetworkAccessInternet) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataNetworkAccessInternet) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentResponseBodyDataNetworkAccessInternet) SetEnabled(v bool) *CreateCustomAgentResponseBodyDataNetworkAccessInternet {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataNetworkAccessInternet) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataNetworkAccessVpc struct {
	// Specifies whether access to the user VPC configured for the workspace is allowed on the agent side. The actual access remains restricted by the workspace configuration.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataNetworkAccessVpc) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataNetworkAccessVpc) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataNetworkAccessVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentResponseBodyDataNetworkAccessVpc) SetEnabled(v bool) *CreateCustomAgentResponseBodyDataNetworkAccessVpc {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataNetworkAccessVpc) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataObservability struct {
	// Specifies whether to enable agent observability.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataObservability) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataObservability) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataObservability) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentResponseBodyDataObservability) SetEnabled(v bool) *CreateCustomAgentResponseBodyDataObservability {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataObservability) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataOssMounts struct {
	// The name of the mounted OSS bucket.
	//
	// example:
	//
	// my-agent-data
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets cannot be duplicated or form parent-child overrides, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/oss/train
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The non-empty relative directory prefix within the currently configured bucket.
	//
	// example:
	//
	// datasets/train
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether the mount is read-only. A value of true indicates read-only, and a value of false indicates read and write.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataOssMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataOssMounts) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) GetBucketName() *string {
	return s.BucketName
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) GetPath() *string {
	return s.Path
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) SetBucketName(v string) *CreateCustomAgentResponseBodyDataOssMounts {
	s.BucketName = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) SetMountPath(v string) *CreateCustomAgentResponseBodyDataOssMounts {
	s.MountPath = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) SetPath(v string) *CreateCustomAgentResponseBodyDataOssMounts {
	s.Path = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) SetReadOnly(v bool) *CreateCustomAgentResponseBodyDataOssMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataOssMounts) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataProtocol struct {
	// The request header configuration for the current protocol, where the key is the name and the value is a string.
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The list of API paths corresponding to the current protocol.
	Paths []*CreateCustomAgentResponseBodyDataProtocolPaths `json:"paths,omitempty" xml:"paths,omitempty" type:"Repeated"`
	// The invocation protocol type. Valid values: agui (AG-UI protocol), openai-chat-completion (OpenAI Chat Completions compatible protocol), and custom (custom protocol).
	//
	// This parameter is required.
	//
	// example:
	//
	// agui
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataProtocol) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataProtocol) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataProtocol) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCustomAgentResponseBodyDataProtocol) GetPaths() []*CreateCustomAgentResponseBodyDataProtocolPaths {
	return s.Paths
}

func (s *CreateCustomAgentResponseBodyDataProtocol) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentResponseBodyDataProtocol) SetHeaders(v map[string]*string) *CreateCustomAgentResponseBodyDataProtocol {
	s.Headers = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataProtocol) SetPaths(v []*CreateCustomAgentResponseBodyDataProtocolPaths) *CreateCustomAgentResponseBodyDataProtocol {
	s.Paths = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataProtocol) SetType(v string) *CreateCustomAgentResponseBodyDataProtocol {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataProtocol) Validate() error {
	if s.Paths != nil {
		for _, item := range s.Paths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataProtocolPaths struct {
	// The purpose description of the current API path.
	//
	// example:
	//
	// AG-UI conversation API
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The API path for the current protocol.
	//
	// This parameter is required.
	//
	// example:
	//
	// /agui
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataProtocolPaths) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataProtocolPaths) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataProtocolPaths) GetDescription() *string {
	return s.Description
}

func (s *CreateCustomAgentResponseBodyDataProtocolPaths) GetName() *string {
	return s.Name
}

func (s *CreateCustomAgentResponseBodyDataProtocolPaths) SetDescription(v string) *CreateCustomAgentResponseBodyDataProtocolPaths {
	s.Description = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataProtocolPaths) SetName(v string) *CreateCustomAgentResponseBodyDataProtocolPaths {
	s.Name = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataProtocolPaths) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataRuntime struct {
	// The compute resource configuration for the agent runtime instance.
	//
	// This parameter is required.
	Compute *CreateCustomAgentResponseBodyDataRuntimeCompute `json:"compute,omitempty" xml:"compute,omitempty" type:"Struct"`
	// The elastic policy configuration of the agent.
	Hpa *CreateCustomAgentResponseBodyDataRuntimeHpa `json:"hpa,omitempty" xml:"hpa,omitempty" type:"Struct"`
	// The session policy configuration of the agent.
	//
	// This parameter is required.
	SessionPolicy *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy `json:"sessionPolicy,omitempty" xml:"sessionPolicy,omitempty" type:"Struct"`
}

func (s CreateCustomAgentResponseBodyDataRuntime) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataRuntime) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataRuntime) GetCompute() *CreateCustomAgentResponseBodyDataRuntimeCompute {
	return s.Compute
}

func (s *CreateCustomAgentResponseBodyDataRuntime) GetHpa() *CreateCustomAgentResponseBodyDataRuntimeHpa {
	return s.Hpa
}

func (s *CreateCustomAgentResponseBodyDataRuntime) GetSessionPolicy() *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy {
	return s.SessionPolicy
}

func (s *CreateCustomAgentResponseBodyDataRuntime) SetCompute(v *CreateCustomAgentResponseBodyDataRuntimeCompute) *CreateCustomAgentResponseBodyDataRuntime {
	s.Compute = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntime) SetHpa(v *CreateCustomAgentResponseBodyDataRuntimeHpa) *CreateCustomAgentResponseBodyDataRuntime {
	s.Hpa = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntime) SetSessionPolicy(v *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) *CreateCustomAgentResponseBodyDataRuntime {
	s.SessionPolicy = v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntime) Validate() error {
	if s.Compute != nil {
		if err := s.Compute.Validate(); err != nil {
			return err
		}
	}
	if s.Hpa != nil {
		if err := s.Hpa.Validate(); err != nil {
			return err
		}
	}
	if s.SessionPolicy != nil {
		if err := s.SessionPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyDataRuntimeCompute struct {
	// The compute specification. INTERACTIVE provides 1 vCPU and 2 GiB of memory. STANDARD provides 2 vCPUs and 4 GiB of memory. HEAVY provides 4 vCPUs and 8 GiB of memory.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	ComputeClass *string `json:"computeClass,omitempty" xml:"computeClass,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataRuntimeCompute) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataRuntimeCompute) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataRuntimeCompute) GetComputeClass() *string {
	return s.ComputeClass
}

func (s *CreateCustomAgentResponseBodyDataRuntimeCompute) SetComputeClass(v string) *CreateCustomAgentResponseBodyDataRuntimeCompute {
	s.ComputeClass = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeCompute) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataRuntimeHpa struct {
	// Specifies whether elastic scaling is enabled in the current configuration.
	//
	// This parameter is required.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The maximum number of concurrent sessions per instance in the current configuration.
	//
	// example:
	//
	// 20
	MaxConcurrentSessionsPerSandbox *int32 `json:"maxConcurrentSessionsPerSandbox,omitempty" xml:"maxConcurrentSessionsPerSandbox,omitempty"`
	// The maximum number of instances in the current configuration.
	//
	// example:
	//
	// 10
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// The minimum number of instances in the current configuration.
	//
	// example:
	//
	// 1
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
	// The configured maximum session idle time, in seconds.
	//
	// example:
	//
	// 600
	SessionTtlSeconds *int32 `json:"sessionTtlSeconds,omitempty" xml:"sessionTtlSeconds,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataRuntimeHpa) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataRuntimeHpa) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) GetMaxConcurrentSessionsPerSandbox() *int32 {
	return s.MaxConcurrentSessionsPerSandbox
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) GetSessionTtlSeconds() *int32 {
	return s.SessionTtlSeconds
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) SetEnabled(v bool) *CreateCustomAgentResponseBodyDataRuntimeHpa {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) SetMaxConcurrentSessionsPerSandbox(v int32) *CreateCustomAgentResponseBodyDataRuntimeHpa {
	s.MaxConcurrentSessionsPerSandbox = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) SetMaxSandboxCount(v int32) *CreateCustomAgentResponseBodyDataRuntimeHpa {
	s.MaxSandboxCount = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) SetMinSandboxCount(v int32) *CreateCustomAgentResponseBodyDataRuntimeHpa {
	s.MinSandboxCount = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) SetSessionTtlSeconds(v int32) *CreateCustomAgentResponseBodyDataRuntimeHpa {
	s.SessionTtlSeconds = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeHpa) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataRuntimeSessionPolicy struct {
	// The name of the HTTP request header used by the session policy. This applies to ISOLATED_HEADER_FIELD.
	//
	// example:
	//
	// X-Session-Id
	HeaderName *string `json:"headerName,omitempty" xml:"headerName,omitempty"`
	// The session policy type. Valid values:
	//
	// - AFFINITY: Session affinity.
	//
	// - ISOLATED_HEADER_FIELD: Associates sessions by using the request header specified by headerName.
	//
	// ISOLATED_COOKIE is not recommended. The compatible value DISABLED in a request is returned as AFFINITY.
	//
	// This parameter is required.
	//
	// example:
	//
	// AFFINITY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) GetHeaderName() *string {
	return s.HeaderName
}

func (s *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) SetHeaderName(v string) *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy {
	s.HeaderName = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) SetType(v string) *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataRuntimeSessionPolicy) Validate() error {
	return dara.Validate(s)
}
