// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCustomAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateCustomAgentResponseBody
	GetCode() *string
	SetData(v *UpdateCustomAgentResponseBodyData) *UpdateCustomAgentResponseBody
	GetData() *UpdateCustomAgentResponseBodyData
	SetHttpStatusCode(v int32) *UpdateCustomAgentResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateCustomAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateCustomAgentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateCustomAgentResponseBody
	GetSuccess() *bool
}

type UpdateCustomAgentResponseBody struct {
	// The result code of the request. The value is SUCCESS if the request succeeds.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The latest submitted configuration and status of the custom code or image agent. A successful response indicates that the request is accepted, but the configuration may not have taken effect.
	//
	// This parameter is required.
	Data *UpdateCustomAgentResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The value is 200 if the request succeeds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The result description of the request. The value is success if the request succeeds.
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
	// Indicates whether the request was successful. A value of true indicates that the request was successful. A successful creation, update, or deletion does not mean that the background operation is complete.
	//
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateCustomAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateCustomAgentResponseBody) GetData() *UpdateCustomAgentResponseBodyData {
	return s.Data
}

func (s *UpdateCustomAgentResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateCustomAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateCustomAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateCustomAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateCustomAgentResponseBody) SetCode(v string) *UpdateCustomAgentResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateCustomAgentResponseBody) SetData(v *UpdateCustomAgentResponseBodyData) *UpdateCustomAgentResponseBody {
	s.Data = v
	return s
}

func (s *UpdateCustomAgentResponseBody) SetHttpStatusCode(v int32) *UpdateCustomAgentResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateCustomAgentResponseBody) SetMessage(v string) *UpdateCustomAgentResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateCustomAgentResponseBody) SetRequestId(v string) *UpdateCustomAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateCustomAgentResponseBody) SetSuccess(v bool) *UpdateCustomAgentResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateCustomAgentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCustomAgentResponseBodyData struct {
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
	// The unique identifier of the custom code or image agent. You can obtain it from the response of CreateCustomAgent or ListCustomAgents.
	//
	// This parameter is required.
	//
	// example:
	//
	// agent-550e8400e29b41d4a716446655440000
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The NAS storage mount configuration. Currently, the AgenticFS type is supported, which is used to mount file directories in access points to agent runtime instances. This is the latest submitted NAS mount.
	AgenticFsMounts []*UpdateCustomAgentResponseBodyDataAgenticFsMounts `json:"agenticFsMounts,omitempty" xml:"agenticFsMounts,omitempty" type:"Repeated"`
	// The latest submitted deployment artifact configuration, including the service listening port and ACR container image. Refer to latestVersionStatus to determine whether it has taken effect.
	Artifact *UpdateCustomAgentResponseBodyDataArtifact `json:"artifact,omitempty" xml:"artifact,omitempty" type:"Struct"`
	// The currently saved code package information.
	CodePackageInfo *UpdateCustomAgentResponseBodyDataCodePackageInfo `json:"codePackageInfo,omitempty" xml:"codePackageInfo,omitempty" type:"Struct"`
	// The creation method of the agent. For custom code or image agents, the value is CUSTOM.
	//
	// example:
	//
	// CUSTOM
	CreateMode *string `json:"createMode,omitempty" xml:"createMode,omitempty"`
	// The time when the agent was created. The time is in ISO 8601 format, with a trailing Z indicating the UTC time zone. Fractional seconds may be included.
	//
	// example:
	//
	// 2026-10-10T06:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The image source snapshot of the current active configuration version. This parameter is null before the initial configuration takes effect and does not indicate the health status.
	CurrentImage *UpdateCustomAgentResponseBodyDataCurrentImage `json:"currentImage,omitempty" xml:"currentImage,omitempty" type:"Struct"`
	// The recently saved source and the verified username for the source. The source may be in preparation or failed. The password is not returned.
	CustomImage *UpdateCustomAgentResponseBodyDataCustomImage `json:"customImage,omitempty" xml:"customImage,omitempty" type:"Struct"`
	// The deployment method of the agent. For custom code or image agents deployed and managed by the platform, the value is MANAGED.
	//
	// example:
	//
	// MANAGED
	DeployType *string `json:"deployType,omitempty" xml:"deployType,omitempty"`
	// The purpose description of the agent.
	//
	// example:
	//
	// Custom agent that provides conversation services
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The effective configuration version.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1
	EffectiveSpecVersion *int64 `json:"effectiveSpecVersion,omitempty" xml:"effectiveSpecVersion,omitempty"`
	// The environment variable configuration for the agent process.
	Environment *UpdateCustomAgentResponseBodyDataEnvironment `json:"environment,omitempty" xml:"environment,omitempty" type:"Struct"`
	// The HTTP health check configuration for the agent. This parameter is empty if not configured.
	HealthCheck *UpdateCustomAgentResponseBodyDataHealthCheck `json:"healthCheck,omitempty" xml:"healthCheck,omitempty" type:"Struct"`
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
	// The summary of the image cache preparation acceptance.
	ImageCachePreparation *UpdateCustomAgentResponseBodyDataImageCachePreparation `json:"imageCachePreparation,omitempty" xml:"imageCachePreparation,omitempty" type:"Struct"`
	// The current associated image preparation task. The phase indicates the acceptance status. Query the preparation API for real-time progress. A normal save operation does not create an image preparation task.
	ImagePreparation *UpdateCustomAgentResponseBodyDataImagePreparation `json:"imagePreparation,omitempty" xml:"imagePreparation,omitempty" type:"Struct"`
	// The waiting or execution error of the latest configuration version. This field is returned only when the version is waiting for a retry or has failed to execute.
	LatestExecutionError *UpdateCustomAgentResponseBodyDataLatestExecutionError `json:"latestExecutionError,omitempty" xml:"latestExecutionError,omitempty" type:"Struct"`
	// The latest configuration version number. Updates to the same configuration may retain the original version number. This field does not indicate that the configuration has taken effect.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	LatestSpecVersion *int64 `json:"latestSpecVersion,omitempty" xml:"latestSpecVersion,omitempty"`
	// The execution status corresponding to latestSpecVersion. Valid values:
	//
	// - pending: Waiting for execution.
	//
	// - processing: Executing.
	//
	// - waiting_retry: Waiting for a retry.
	//
	// - succeeded: Execution succeeded.
	//
	// - failed: Execution failed.
	//
	// - superseded: Superseded by a subsequent version.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// succeeded
	LatestVersionStatus *string `json:"latestVersionStatus,omitempty" xml:"latestVersionStatus,omitempty"`
	// The recently submitted log delivery configuration.
	Logging *UpdateCustomAgentResponseBodyDataLogging `json:"logging,omitempty" xml:"logging,omitempty" type:"Struct"`
	// The name of the custom code or image agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-custom-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network access configuration for the agent. The actual access scope is also restricted by the workspace network configuration.
	Network *UpdateCustomAgentResponseBodyDataNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The high-code agent observability configuration.
	Observability *UpdateCustomAgentResponseBodyDataObservability `json:"observability,omitempty" xml:"observability,omitempty" type:"Struct"`
	// The latest submitted list of OSS directory mounts.
	OssMounts []*UpdateCustomAgentResponseBodyDataOssMounts `json:"ossMounts,omitempty" xml:"ossMounts,omitempty" type:"Repeated"`
	// The list of invocation protocol configurations for the agent.
	Protocol []*UpdateCustomAgentResponseBodyDataProtocol `json:"protocol,omitempty" xml:"protocol,omitempty" type:"Repeated"`
	// The region ID of the workspace to which the agent belongs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The ARN of the RAM role used when the agent accesses user cloud resources.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/agentcore-runtime-role
	RoleArn *string `json:"roleArn,omitempty" xml:"roleArn,omitempty"`
	// The latest committed runtime configuration, including compute specifications, session policy, and elastic policy.
	Runtime *UpdateCustomAgentResponseBodyDataRuntime `json:"runtime,omitempty" xml:"runtime,omitempty" type:"Struct"`
	// The count of instances by running phase. Keys include PENDING (creating or initializing), RUNNING (running), HIBERNATING (hibernating), HIBERNATED (hibernated), RESUMING (resuming), TERMINATING (terminating), and FAILED (failed). Only phases that actually occur are returned. Missing keys are treated as 0.
	SandboxPhaseCounts map[string]*int64 `json:"sandboxPhaseCounts,omitempty" xml:"sandboxPhaseCounts,omitempty"`
	// The overall status of the agent. Valid values:
	//
	// - Creating: The agent is being created.
	//
	// - Running: The agent is running.
	//
	// - Failed: The agent failed.
	//
	// - Updating: The agent is being updated.
	//
	// - Deleting: The agent is being deleted.
	//
	// - Deleted: The agent is deleted.
	//
	// To check the execution progress of the latest configuration, query latestVersionStatus.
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

func (s UpdateCustomAgentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyData) GetAccessMode() *string {
	return s.AccessMode
}

func (s *UpdateCustomAgentResponseBodyData) GetAccessScope() *string {
	return s.AccessScope
}

func (s *UpdateCustomAgentResponseBodyData) GetAgentId() *string {
	return s.AgentId
}

func (s *UpdateCustomAgentResponseBodyData) GetAgenticFsMounts() []*UpdateCustomAgentResponseBodyDataAgenticFsMounts {
	return s.AgenticFsMounts
}

func (s *UpdateCustomAgentResponseBodyData) GetArtifact() *UpdateCustomAgentResponseBodyDataArtifact {
	return s.Artifact
}

func (s *UpdateCustomAgentResponseBodyData) GetCodePackageInfo() *UpdateCustomAgentResponseBodyDataCodePackageInfo {
	return s.CodePackageInfo
}

func (s *UpdateCustomAgentResponseBodyData) GetCreateMode() *string {
	return s.CreateMode
}

func (s *UpdateCustomAgentResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UpdateCustomAgentResponseBodyData) GetCurrentImage() *UpdateCustomAgentResponseBodyDataCurrentImage {
	return s.CurrentImage
}

func (s *UpdateCustomAgentResponseBodyData) GetCustomImage() *UpdateCustomAgentResponseBodyDataCustomImage {
	return s.CustomImage
}

func (s *UpdateCustomAgentResponseBodyData) GetDeployType() *string {
	return s.DeployType
}

func (s *UpdateCustomAgentResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *UpdateCustomAgentResponseBodyData) GetEffectiveSpecVersion() *int64 {
	return s.EffectiveSpecVersion
}

func (s *UpdateCustomAgentResponseBodyData) GetEnvironment() *UpdateCustomAgentResponseBodyDataEnvironment {
	return s.Environment
}

func (s *UpdateCustomAgentResponseBodyData) GetHealthCheck() *UpdateCustomAgentResponseBodyDataHealthCheck {
	return s.HealthCheck
}

func (s *UpdateCustomAgentResponseBodyData) GetImageCacheId() *string {
	return s.ImageCacheId
}

func (s *UpdateCustomAgentResponseBodyData) GetImageCachePreparation() *UpdateCustomAgentResponseBodyDataImageCachePreparation {
	return s.ImageCachePreparation
}

func (s *UpdateCustomAgentResponseBodyData) GetImagePreparation() *UpdateCustomAgentResponseBodyDataImagePreparation {
	return s.ImagePreparation
}

func (s *UpdateCustomAgentResponseBodyData) GetLatestExecutionError() *UpdateCustomAgentResponseBodyDataLatestExecutionError {
	return s.LatestExecutionError
}

func (s *UpdateCustomAgentResponseBodyData) GetLatestSpecVersion() *int64 {
	return s.LatestSpecVersion
}

func (s *UpdateCustomAgentResponseBodyData) GetLatestVersionStatus() *string {
	return s.LatestVersionStatus
}

func (s *UpdateCustomAgentResponseBodyData) GetLogging() *UpdateCustomAgentResponseBodyDataLogging {
	return s.Logging
}

func (s *UpdateCustomAgentResponseBodyData) GetName() *string {
	return s.Name
}

func (s *UpdateCustomAgentResponseBodyData) GetNetwork() *UpdateCustomAgentResponseBodyDataNetwork {
	return s.Network
}

func (s *UpdateCustomAgentResponseBodyData) GetObservability() *UpdateCustomAgentResponseBodyDataObservability {
	return s.Observability
}

func (s *UpdateCustomAgentResponseBodyData) GetOssMounts() []*UpdateCustomAgentResponseBodyDataOssMounts {
	return s.OssMounts
}

func (s *UpdateCustomAgentResponseBodyData) GetProtocol() []*UpdateCustomAgentResponseBodyDataProtocol {
	return s.Protocol
}

func (s *UpdateCustomAgentResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateCustomAgentResponseBodyData) GetRoleArn() *string {
	return s.RoleArn
}

func (s *UpdateCustomAgentResponseBodyData) GetRuntime() *UpdateCustomAgentResponseBodyDataRuntime {
	return s.Runtime
}

func (s *UpdateCustomAgentResponseBodyData) GetSandboxPhaseCounts() map[string]*int64 {
	return s.SandboxPhaseCounts
}

func (s *UpdateCustomAgentResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateCustomAgentResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateCustomAgentResponseBodyData) GetUseImageCache() *bool {
	return s.UseImageCache
}

func (s *UpdateCustomAgentResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateCustomAgentResponseBodyData) SetAccessMode(v string) *UpdateCustomAgentResponseBodyData {
	s.AccessMode = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetAccessScope(v string) *UpdateCustomAgentResponseBodyData {
	s.AccessScope = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetAgentId(v string) *UpdateCustomAgentResponseBodyData {
	s.AgentId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetAgenticFsMounts(v []*UpdateCustomAgentResponseBodyDataAgenticFsMounts) *UpdateCustomAgentResponseBodyData {
	s.AgenticFsMounts = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetArtifact(v *UpdateCustomAgentResponseBodyDataArtifact) *UpdateCustomAgentResponseBodyData {
	s.Artifact = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetCodePackageInfo(v *UpdateCustomAgentResponseBodyDataCodePackageInfo) *UpdateCustomAgentResponseBodyData {
	s.CodePackageInfo = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetCreateMode(v string) *UpdateCustomAgentResponseBodyData {
	s.CreateMode = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetCreatedAt(v string) *UpdateCustomAgentResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetCurrentImage(v *UpdateCustomAgentResponseBodyDataCurrentImage) *UpdateCustomAgentResponseBodyData {
	s.CurrentImage = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetCustomImage(v *UpdateCustomAgentResponseBodyDataCustomImage) *UpdateCustomAgentResponseBodyData {
	s.CustomImage = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetDeployType(v string) *UpdateCustomAgentResponseBodyData {
	s.DeployType = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetDescription(v string) *UpdateCustomAgentResponseBodyData {
	s.Description = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetEffectiveSpecVersion(v int64) *UpdateCustomAgentResponseBodyData {
	s.EffectiveSpecVersion = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetEnvironment(v *UpdateCustomAgentResponseBodyDataEnvironment) *UpdateCustomAgentResponseBodyData {
	s.Environment = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetHealthCheck(v *UpdateCustomAgentResponseBodyDataHealthCheck) *UpdateCustomAgentResponseBodyData {
	s.HealthCheck = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetImageCacheId(v string) *UpdateCustomAgentResponseBodyData {
	s.ImageCacheId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetImageCachePreparation(v *UpdateCustomAgentResponseBodyDataImageCachePreparation) *UpdateCustomAgentResponseBodyData {
	s.ImageCachePreparation = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetImagePreparation(v *UpdateCustomAgentResponseBodyDataImagePreparation) *UpdateCustomAgentResponseBodyData {
	s.ImagePreparation = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetLatestExecutionError(v *UpdateCustomAgentResponseBodyDataLatestExecutionError) *UpdateCustomAgentResponseBodyData {
	s.LatestExecutionError = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetLatestSpecVersion(v int64) *UpdateCustomAgentResponseBodyData {
	s.LatestSpecVersion = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetLatestVersionStatus(v string) *UpdateCustomAgentResponseBodyData {
	s.LatestVersionStatus = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetLogging(v *UpdateCustomAgentResponseBodyDataLogging) *UpdateCustomAgentResponseBodyData {
	s.Logging = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetName(v string) *UpdateCustomAgentResponseBodyData {
	s.Name = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetNetwork(v *UpdateCustomAgentResponseBodyDataNetwork) *UpdateCustomAgentResponseBodyData {
	s.Network = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetObservability(v *UpdateCustomAgentResponseBodyDataObservability) *UpdateCustomAgentResponseBodyData {
	s.Observability = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetOssMounts(v []*UpdateCustomAgentResponseBodyDataOssMounts) *UpdateCustomAgentResponseBodyData {
	s.OssMounts = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetProtocol(v []*UpdateCustomAgentResponseBodyDataProtocol) *UpdateCustomAgentResponseBodyData {
	s.Protocol = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetRegionId(v string) *UpdateCustomAgentResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetRoleArn(v string) *UpdateCustomAgentResponseBodyData {
	s.RoleArn = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetRuntime(v *UpdateCustomAgentResponseBodyDataRuntime) *UpdateCustomAgentResponseBodyData {
	s.Runtime = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetSandboxPhaseCounts(v map[string]*int64) *UpdateCustomAgentResponseBodyData {
	s.SandboxPhaseCounts = v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetStatus(v string) *UpdateCustomAgentResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetUpdatedAt(v string) *UpdateCustomAgentResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetUseImageCache(v bool) *UpdateCustomAgentResponseBodyData {
	s.UseImageCache = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) SetWorkspaceId(v string) *UpdateCustomAgentResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyData) Validate() error {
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

type UpdateCustomAgentResponseBodyDataAgenticFsMounts struct {
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or form parent-child directory overwrites, and must avoid platform reserved directories.
	//
	// example:
	//
	// /mnt/agenticfs/data
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The relative directory in the mounted access point.
	//
	// example:
	//
	// workspace/data
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether the mount is read-only. A value of true indicates that the mount is read-only. A value of false indicates that the mount is readable and writable.
	//
	// example:
	//
	// false
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
	// The domain name of the AgenticFS access point used for mounting.
	//
	// example:
	//
	// ap-0123456789abcdef0.0123456789-vlm36.cn-hangzhou.nas.aliyuncs.com
	Server *string `json:"server,omitempty" xml:"server,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataAgenticFsMounts) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataAgenticFsMounts) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) GetPath() *string {
	return s.Path
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) GetServer() *string {
	return s.Server
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) SetMountPath(v string) *UpdateCustomAgentResponseBodyDataAgenticFsMounts {
	s.MountPath = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) SetPath(v string) *UpdateCustomAgentResponseBodyDataAgenticFsMounts {
	s.Path = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) SetReadOnly(v bool) *UpdateCustomAgentResponseBodyDataAgenticFsMounts {
	s.ReadOnly = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) SetServer(v string) *UpdateCustomAgentResponseBodyDataAgenticFsMounts {
	s.Server = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataAgenticFsMounts) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataArtifact struct {
	// The code package deployment configuration. This field is mutually exclusive with container. The code package uses the ZIP or TAR.GZ format. Dependencies are packaged by the user. The platform does not install dependencies or build online.
	Code *UpdateCustomAgentResponseBodyDataArtifactCode `json:"code,omitempty" xml:"code,omitempty" type:"Struct"`
	// The latest submitted ACR container image configuration.
	Container *UpdateCustomAgentResponseBodyDataArtifactContainer `json:"container,omitempty" xml:"container,omitempty" type:"Struct"`
	// The TCP port listened on by the agent service.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataArtifact) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataArtifact) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataArtifact) GetCode() *UpdateCustomAgentResponseBodyDataArtifactCode {
	return s.Code
}

func (s *UpdateCustomAgentResponseBodyDataArtifact) GetContainer() *UpdateCustomAgentResponseBodyDataArtifactContainer {
	return s.Container
}

func (s *UpdateCustomAgentResponseBodyDataArtifact) GetPort() *int32 {
	return s.Port
}

func (s *UpdateCustomAgentResponseBodyDataArtifact) SetCode(v *UpdateCustomAgentResponseBodyDataArtifactCode) *UpdateCustomAgentResponseBodyDataArtifact {
	s.Code = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifact) SetContainer(v *UpdateCustomAgentResponseBodyDataArtifactContainer) *UpdateCustomAgentResponseBodyDataArtifact {
	s.Container = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifact) SetPort(v int32) *UpdateCustomAgentResponseBodyDataArtifact {
	s.Port = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifact) Validate() error {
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

type UpdateCustomAgentResponseBodyDataArtifactCode struct {
	// The startup command of the code package. This parameter is required in code package mode. The working directory is the root directory of the extracted code, which is /code. Example: python main.py. Quotes and escape characters are supported. Environment variables, pipes, and logical operations are not automatically expanded. For complex commands, use scripts within the package.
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
	// The oss:// address of the platform-fixed code package referenced by the currently saved configuration. This address does not include the signature parameters of the source HTTPS link. You can use it to reuse existing code packages. To download the content, call GetAgentCodePackageDownloadUrl.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://agentcore-platform-example/code-packages/workspaces/ws-a1b2c3d4e5f6/550e8400-e29b-41d4-a716-446655440000/package.zip
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataArtifactCode) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataArtifactCode) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataArtifactCode) GetEntrypoint() *string {
	return s.Entrypoint
}

func (s *UpdateCustomAgentResponseBodyDataArtifactCode) GetLanguageRuntime() *string {
	return s.LanguageRuntime
}

func (s *UpdateCustomAgentResponseBodyDataArtifactCode) GetSourceUri() *string {
	return s.SourceUri
}

func (s *UpdateCustomAgentResponseBodyDataArtifactCode) SetEntrypoint(v string) *UpdateCustomAgentResponseBodyDataArtifactCode {
	s.Entrypoint = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactCode) SetLanguageRuntime(v string) *UpdateCustomAgentResponseBodyDataArtifactCode {
	s.LanguageRuntime = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactCode) SetSourceUri(v string) *UpdateCustomAgentResponseBodyDataArtifactCode {
	s.SourceUri = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactCode) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataArtifactContainer struct {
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
	// The original image address for cross-account ACR. This parameter is required when you explicitly submit the source. Specify the address in the registry/namespace/repo:tag or registry/namespace/repo@sha256:<64-character lowercase hexadecimal> format, and omit the protocol prefix. Both address formats support direct pull and caching.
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
	// The digest of the latest saved agent version. For tag sources, the digest resolved at submission is returned. For digest sources, the digest specified at submission is returned. The existence of the image is subject to the actual pull or cache task result. This field is empty if the digest is missing for historical versions.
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
	// The type of the image source. Valid values:
	//
	// - acr: ACR image.
	//
	// - custom: Custom image source.
	//
	// For the corresponding source configurations, refer to the descriptions of artifact.container and customImage.
	//
	// This parameter is required.
	//
	// example:
	//
	// acr
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataArtifactContainer) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataArtifactContainer) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetAccountType() *string {
	return s.AccountType
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetEntrypoint() *string {
	return s.Entrypoint
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetImage() *string {
	return s.Image
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetInstanceName() *string {
	return s.InstanceName
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetNamespace() *string {
	return s.Namespace
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetPullRoleArn() *string {
	return s.PullRoleArn
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetRepo() *string {
	return s.Repo
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetResolvedDigest() *string {
	return s.ResolvedDigest
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetTag() *string {
	return s.Tag
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) GetType() *string {
	return s.Type
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetAccountType(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.AccountType = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetEntrypoint(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.Entrypoint = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetImage(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.Image = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetInstanceId(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.InstanceId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetInstanceName(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.InstanceName = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetNamespace(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.Namespace = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetPullRoleArn(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.PullRoleArn = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetRepo(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.Repo = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetResolvedDigest(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.ResolvedDigest = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetTag(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.Tag = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) SetType(v string) *UpdateCustomAgentResponseBodyDataArtifactContainer {
	s.Type = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataArtifactContainer) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataCodePackageInfo struct {
	// The CRC64 value of the code package object.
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
	// The original code package file name.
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
	// The code package format.
	//
	// example:
	//
	// zip
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataCodePackageInfo) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataCodePackageInfo) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) GetCrc64() *string {
	return s.Crc64
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) GetEtag() *string {
	return s.Etag
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) GetFileName() *string {
	return s.FileName
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) GetFileSize() *int64 {
	return s.FileSize
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) GetFormat() *string {
	return s.Format
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) SetCrc64(v string) *UpdateCustomAgentResponseBodyDataCodePackageInfo {
	s.Crc64 = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) SetEtag(v string) *UpdateCustomAgentResponseBodyDataCodePackageInfo {
	s.Etag = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) SetFileName(v string) *UpdateCustomAgentResponseBodyDataCodePackageInfo {
	s.FileName = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) SetFileSize(v int64) *UpdateCustomAgentResponseBodyDataCodePackageInfo {
	s.FileSize = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) SetFormat(v string) *UpdateCustomAgentResponseBodyDataCodePackageInfo {
	s.Format = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCodePackageInfo) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataCurrentImage struct {
	// The digest of the current active image. If the latest submission has not taken effect or has failed, the value of the active version is used. This parameter is empty if no active version exists or the historical digest is unknown.
	//
	// example:
	//
	// sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	Digest *string `json:"digest,omitempty" xml:"digest,omitempty"`
	// The original image address of the custom source.
	//
	// example:
	//
	// registry.example.com/team/agent:v1
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The instance ID for ACR sources.
	//
	// example:
	//
	// cri-example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The namespace for ACR sources.
	//
	// example:
	//
	// team
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The dedicated pull network for custom sources.
	PullNetwork *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork `json:"pullNetwork,omitempty" xml:"pullNetwork,omitempty" type:"Struct"`
	// The repository name for ACR sources.
	//
	// example:
	//
	// agent
	Repo *string `json:"repo,omitempty" xml:"repo,omitempty"`
	// The certificate exception option for custom sources.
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
	// The tag for ACR sources.
	//
	// example:
	//
	// v1
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty"`
	// The source username of the active image.
	//
	// example:
	//
	// reader
	Username *string `json:"username,omitempty" xml:"username,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataCurrentImage) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataCurrentImage) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetDigest() *string {
	return s.Digest
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetImage() *string {
	return s.Image
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetNamespace() *string {
	return s.Namespace
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetPullNetwork() *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	return s.PullNetwork
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetRepo() *string {
	return s.Repo
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetSkipTlsVerify() *bool {
	return s.SkipTlsVerify
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetSourceType() *string {
	return s.SourceType
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetTag() *string {
	return s.Tag
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) GetUsername() *string {
	return s.Username
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetDigest(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.Digest = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetImage(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.Image = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetInstanceId(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.InstanceId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetNamespace(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.Namespace = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetPullNetwork(v *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.PullNetwork = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetRepo(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.Repo = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetSkipTlsVerify(v bool) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.SkipTlsVerify = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetSourceType(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.SourceType = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetTag(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.Tag = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) SetUsername(v string) *UpdateCustomAgentResponseBodyDataCurrentImage {
	s.Username = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImage) Validate() error {
	if s.PullNetwork != nil {
		if err := s.PullNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork struct {
	// The vSwitch ID. This parameter is required when type is set to vpc. It must belong to the selected VPC.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The type of the pull network. This parameter is required and verified by the backend when submitting `pullNetwork`. The default value for new creations is public network, which is independent of the agent runtime network.
	//
	// example:
	//
	// public
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The vSwitch ID. This parameter is required when type is set to vpc. It must belong to the selected VPC.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The VPC ID. This parameter is required when type is set to vpc. The associated account and region are verified by the backend.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetType() *string {
	return s.Type
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetSecurityGroupId(v string) *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetType(v string) *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.Type = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetVSwitchId(v string) *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.VSwitchId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) SetVpcId(v string) *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork {
	s.VpcId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCurrentImagePullNetwork) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataCustomImage struct {
	// The recently saved source address, which may still be in preparation.
	//
	// example:
	//
	// registry.example.com/team/agent:v1
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The saved dedicated pull network.
	PullNetwork *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork `json:"pullNetwork,omitempty" xml:"pullNetwork,omitempty" type:"Struct"`
	// The saved HTTPS certificate exception option.
	//
	// example:
	//
	// false
	SkipTlsVerify *bool `json:"skipTlsVerify,omitempty" xml:"skipTlsVerify,omitempty"`
	// The verified username for the source.
	//
	// example:
	//
	// reader
	Username *string `json:"username,omitempty" xml:"username,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataCustomImage) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataCustomImage) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) GetImage() *string {
	return s.Image
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) GetPullNetwork() *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork {
	return s.PullNetwork
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) GetSkipTlsVerify() *bool {
	return s.SkipTlsVerify
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) GetUsername() *string {
	return s.Username
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) SetImage(v string) *UpdateCustomAgentResponseBodyDataCustomImage {
	s.Image = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) SetPullNetwork(v *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) *UpdateCustomAgentResponseBodyDataCustomImage {
	s.PullNetwork = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) SetSkipTlsVerify(v bool) *UpdateCustomAgentResponseBodyDataCustomImage {
	s.SkipTlsVerify = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) SetUsername(v string) *UpdateCustomAgentResponseBodyDataCustomImage {
	s.Username = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImage) Validate() error {
	if s.PullNetwork != nil {
		if err := s.PullNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCustomAgentResponseBodyDataCustomImagePullNetwork struct {
	// The vSwitch ID. This parameter is required when type is set to vpc. It must belong to the selected VPC.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The type of the pull network. This parameter is required and verified by the backend when submitting `pullNetwork`. The default value for new creations is public network, which is independent of the agent runtime network.
	//
	// example:
	//
	// public
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The vSwitch ID. This parameter is required when type is set to vpc. It must belong to the selected VPC.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The VPC ID. This parameter is required when type is set to vpc. The associated account and region are verified by the backend.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) GetType() *string {
	return s.Type
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) SetSecurityGroupId(v string) *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) SetType(v string) *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.Type = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) SetVSwitchId(v string) *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.VSwitchId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) SetVpcId(v string) *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork {
	s.VpcId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataCustomImagePullNetwork) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataEnvironment struct {
	// The list of recently submitted environment variables.
	Variables []*UpdateCustomAgentResponseBodyDataEnvironmentVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Repeated"`
}

func (s UpdateCustomAgentResponseBodyDataEnvironment) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataEnvironment) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataEnvironment) GetVariables() []*UpdateCustomAgentResponseBodyDataEnvironmentVariables {
	return s.Variables
}

func (s *UpdateCustomAgentResponseBodyDataEnvironment) SetVariables(v []*UpdateCustomAgentResponseBodyDataEnvironmentVariables) *UpdateCustomAgentResponseBodyDataEnvironment {
	s.Variables = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataEnvironment) Validate() error {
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

type UpdateCustomAgentResponseBodyDataEnvironmentVariables struct {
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

func (s UpdateCustomAgentResponseBodyDataEnvironmentVariables) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataEnvironmentVariables) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataEnvironmentVariables) GetName() *string {
	return s.Name
}

func (s *UpdateCustomAgentResponseBodyDataEnvironmentVariables) GetValue() *string {
	return s.Value
}

func (s *UpdateCustomAgentResponseBodyDataEnvironmentVariables) SetName(v string) *UpdateCustomAgentResponseBodyDataEnvironmentVariables {
	s.Name = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataEnvironmentVariables) SetValue(v string) *UpdateCustomAgentResponseBodyDataEnvironmentVariables {
	s.Value = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataEnvironmentVariables) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataHealthCheck struct {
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
	// The HTTP health check path.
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

func (s UpdateCustomAgentResponseBodyDataHealthCheck) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataHealthCheck) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) GetPath() *string {
	return s.Path
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) GetPort() *int32 {
	return s.Port
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) SetHealthyThreshold(v int32) *UpdateCustomAgentResponseBodyDataHealthCheck {
	s.HealthyThreshold = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) SetIntervalSeconds(v int32) *UpdateCustomAgentResponseBodyDataHealthCheck {
	s.IntervalSeconds = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) SetPath(v string) *UpdateCustomAgentResponseBodyDataHealthCheck {
	s.Path = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) SetPort(v int32) *UpdateCustomAgentResponseBodyDataHealthCheck {
	s.Port = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) SetTimeoutSeconds(v int32) *UpdateCustomAgentResponseBodyDataHealthCheck {
	s.TimeoutSeconds = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) SetUnhealthyThreshold(v int32) *UpdateCustomAgentResponseBodyDataHealthCheck {
	s.UnhealthyThreshold = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataHealthCheck) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataImageCachePreparation struct {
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

func (s UpdateCustomAgentResponseBodyDataImageCachePreparation) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataImageCachePreparation) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataImageCachePreparation) GetImageId() *string {
	return s.ImageId
}

func (s *UpdateCustomAgentResponseBodyDataImageCachePreparation) GetStatusAtAcceptance() *string {
	return s.StatusAtAcceptance
}

func (s *UpdateCustomAgentResponseBodyDataImageCachePreparation) GetSubmissionStatus() *string {
	return s.SubmissionStatus
}

func (s *UpdateCustomAgentResponseBodyDataImageCachePreparation) SetImageId(v string) *UpdateCustomAgentResponseBodyDataImageCachePreparation {
	s.ImageId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataImageCachePreparation) SetStatusAtAcceptance(v string) *UpdateCustomAgentResponseBodyDataImageCachePreparation {
	s.StatusAtAcceptance = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataImageCachePreparation) SetSubmissionStatus(v string) *UpdateCustomAgentResponseBodyDataImageCachePreparation {
	s.SubmissionStatus = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataImageCachePreparation) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataImagePreparation struct {
	// The image preparation phase for this task. Configuration acceptance does not mean successful deployment.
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

func (s UpdateCustomAgentResponseBodyDataImagePreparation) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataImagePreparation) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataImagePreparation) GetPhase() *string {
	return s.Phase
}

func (s *UpdateCustomAgentResponseBodyDataImagePreparation) GetPreparationId() *string {
	return s.PreparationId
}

func (s *UpdateCustomAgentResponseBodyDataImagePreparation) SetPhase(v string) *UpdateCustomAgentResponseBodyDataImagePreparation {
	s.Phase = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataImagePreparation) SetPreparationId(v string) *UpdateCustomAgentResponseBodyDataImagePreparation {
	s.PreparationId = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataImagePreparation) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataLatestExecutionError struct {
	// The reason code for the waiting or execution failure of the latest configuration. This code is used to determine the subsequent handling method.
	//
	// This parameter is required.
	//
	// example:
	//
	// AgentExecutionFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The description of the reason why the latest configuration is waiting or failed to execute. Refer to the code and retryable fields to determine what to do next.
	//
	// This parameter is required.
	//
	// example:
	//
	// Agent execution failed. Check the configuration and resubmit
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Specifies whether automatic retry is enabled. If true, you can query again later. If false, check and fix the configuration based on the reason, and then resubmit.
	//
	// This parameter is required.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataLatestExecutionError) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataLatestExecutionError) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataLatestExecutionError) GetCode() *string {
	return s.Code
}

func (s *UpdateCustomAgentResponseBodyDataLatestExecutionError) GetMessage() *string {
	return s.Message
}

func (s *UpdateCustomAgentResponseBodyDataLatestExecutionError) GetRetryable() *bool {
	return s.Retryable
}

func (s *UpdateCustomAgentResponseBodyDataLatestExecutionError) SetCode(v string) *UpdateCustomAgentResponseBodyDataLatestExecutionError {
	s.Code = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataLatestExecutionError) SetMessage(v string) *UpdateCustomAgentResponseBodyDataLatestExecutionError {
	s.Message = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataLatestExecutionError) SetRetryable(v bool) *UpdateCustomAgentResponseBodyDataLatestExecutionError {
	s.Retryable = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataLatestExecutionError) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataLogging struct {
	// The Simple Log Service (SLS) log delivery destination.
	Sls *UpdateCustomAgentResponseBodyDataLoggingSls `json:"sls,omitempty" xml:"sls,omitempty" type:"Struct"`
}

func (s UpdateCustomAgentResponseBodyDataLogging) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataLogging) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataLogging) GetSls() *UpdateCustomAgentResponseBodyDataLoggingSls {
	return s.Sls
}

func (s *UpdateCustomAgentResponseBodyDataLogging) SetSls(v *UpdateCustomAgentResponseBodyDataLoggingSls) *UpdateCustomAgentResponseBodyDataLogging {
	s.Sls = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataLogging) Validate() error {
	if s.Sls != nil {
		if err := s.Sls.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCustomAgentResponseBodyDataLoggingSls struct {
	// The name of the Simple Log Service Logstore that receives agent logs.
	//
	// example:
	//
	// agent-runtime
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The name of the Simple Log Service project that receives agent logs.
	//
	// example:
	//
	// my-agent-logs
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataLoggingSls) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataLoggingSls) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataLoggingSls) GetLogstore() *string {
	return s.Logstore
}

func (s *UpdateCustomAgentResponseBodyDataLoggingSls) GetProject() *string {
	return s.Project
}

func (s *UpdateCustomAgentResponseBodyDataLoggingSls) SetLogstore(v string) *UpdateCustomAgentResponseBodyDataLoggingSls {
	s.Logstore = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataLoggingSls) SetProject(v string) *UpdateCustomAgentResponseBodyDataLoggingSls {
	s.Project = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataLoggingSls) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataNetwork struct {
	// The Internet access configuration for the agent. If this parameter is not configured, Internet access is allowed on the agent side but remains restricted by the workspace configuration.
	AccessInternet *UpdateCustomAgentResponseBodyDataNetworkAccessInternet `json:"accessInternet,omitempty" xml:"accessInternet,omitempty" type:"Struct"`
	// The user VPC access configuration for the agent. If this parameter is not configured, user VPC access is allowed on the agent side but remains restricted by the workspace configuration.
	AccessVpc *UpdateCustomAgentResponseBodyDataNetworkAccessVpc `json:"accessVpc,omitempty" xml:"accessVpc,omitempty" type:"Struct"`
}

func (s UpdateCustomAgentResponseBodyDataNetwork) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataNetwork) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataNetwork) GetAccessInternet() *UpdateCustomAgentResponseBodyDataNetworkAccessInternet {
	return s.AccessInternet
}

func (s *UpdateCustomAgentResponseBodyDataNetwork) GetAccessVpc() *UpdateCustomAgentResponseBodyDataNetworkAccessVpc {
	return s.AccessVpc
}

func (s *UpdateCustomAgentResponseBodyDataNetwork) SetAccessInternet(v *UpdateCustomAgentResponseBodyDataNetworkAccessInternet) *UpdateCustomAgentResponseBodyDataNetwork {
	s.AccessInternet = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataNetwork) SetAccessVpc(v *UpdateCustomAgentResponseBodyDataNetworkAccessVpc) *UpdateCustomAgentResponseBodyDataNetwork {
	s.AccessVpc = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataNetwork) Validate() error {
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

type UpdateCustomAgentResponseBodyDataNetworkAccessInternet struct {
	// Specifies whether Internet access is allowed on the agent side. The actual access remains restricted by the workspace configuration.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataNetworkAccessInternet) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataNetworkAccessInternet) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataNetworkAccessInternet) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateCustomAgentResponseBodyDataNetworkAccessInternet) SetEnabled(v bool) *UpdateCustomAgentResponseBodyDataNetworkAccessInternet {
	s.Enabled = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataNetworkAccessInternet) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataNetworkAccessVpc struct {
	// Specifies whether access to the user VPC configured for the workspace is allowed on the agent side. The actual access remains restricted by the workspace configuration.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataNetworkAccessVpc) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataNetworkAccessVpc) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataNetworkAccessVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateCustomAgentResponseBodyDataNetworkAccessVpc) SetEnabled(v bool) *UpdateCustomAgentResponseBodyDataNetworkAccessVpc {
	s.Enabled = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataNetworkAccessVpc) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataObservability struct {
	// Specifies whether to enable agent observability.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataObservability) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataObservability) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataObservability) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateCustomAgentResponseBodyDataObservability) SetEnabled(v bool) *UpdateCustomAgentResponseBodyDataObservability {
	s.Enabled = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataObservability) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataOssMounts struct {
	// The name of the mounted OSS bucket.
	//
	// example:
	//
	// my-agent-data
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or form parent-child directory overwrites, and must avoid platform reserved directories.
	//
	// example:
	//
	// /mnt/oss/train
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The non-empty relative directory prefix in the currently configured bucket.
	//
	// example:
	//
	// datasets/train
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether the mount is read-only. A value of true indicates that the mount is read-only. A value of false indicates that the mount is readable and writable.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataOssMounts) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataOssMounts) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) GetBucketName() *string {
	return s.BucketName
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) GetPath() *string {
	return s.Path
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) SetBucketName(v string) *UpdateCustomAgentResponseBodyDataOssMounts {
	s.BucketName = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) SetMountPath(v string) *UpdateCustomAgentResponseBodyDataOssMounts {
	s.MountPath = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) SetPath(v string) *UpdateCustomAgentResponseBodyDataOssMounts {
	s.Path = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) SetReadOnly(v bool) *UpdateCustomAgentResponseBodyDataOssMounts {
	s.ReadOnly = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataOssMounts) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataProtocol struct {
	// The request header configuration for the current protocol. The key is the header name and the value is a string.
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The list of API paths corresponding to the current protocol.
	Paths []*UpdateCustomAgentResponseBodyDataProtocolPaths `json:"paths,omitempty" xml:"paths,omitempty" type:"Repeated"`
	// The invocation protocol type. Valid values:
	//
	// - agui: AG-UI protocol
	//
	// - openai-chat-completion: OpenAI Chat Completions compatible protocol
	//
	// - custom: custom protocol
	//
	// This parameter is required.
	//
	// example:
	//
	// agui
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataProtocol) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataProtocol) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataProtocol) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateCustomAgentResponseBodyDataProtocol) GetPaths() []*UpdateCustomAgentResponseBodyDataProtocolPaths {
	return s.Paths
}

func (s *UpdateCustomAgentResponseBodyDataProtocol) GetType() *string {
	return s.Type
}

func (s *UpdateCustomAgentResponseBodyDataProtocol) SetHeaders(v map[string]*string) *UpdateCustomAgentResponseBodyDataProtocol {
	s.Headers = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataProtocol) SetPaths(v []*UpdateCustomAgentResponseBodyDataProtocolPaths) *UpdateCustomAgentResponseBodyDataProtocol {
	s.Paths = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataProtocol) SetType(v string) *UpdateCustomAgentResponseBodyDataProtocol {
	s.Type = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataProtocol) Validate() error {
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

type UpdateCustomAgentResponseBodyDataProtocolPaths struct {
	// The usage description of the current API path.
	//
	// example:
	//
	// AG-UI conversation API
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The API path corresponding to the current protocol.
	//
	// This parameter is required.
	//
	// example:
	//
	// /agui
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataProtocolPaths) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataProtocolPaths) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataProtocolPaths) GetDescription() *string {
	return s.Description
}

func (s *UpdateCustomAgentResponseBodyDataProtocolPaths) GetName() *string {
	return s.Name
}

func (s *UpdateCustomAgentResponseBodyDataProtocolPaths) SetDescription(v string) *UpdateCustomAgentResponseBodyDataProtocolPaths {
	s.Description = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataProtocolPaths) SetName(v string) *UpdateCustomAgentResponseBodyDataProtocolPaths {
	s.Name = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataProtocolPaths) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataRuntime struct {
	// The compute resource configuration of the agent runtime instance.
	//
	// This parameter is required.
	Compute *UpdateCustomAgentResponseBodyDataRuntimeCompute `json:"compute,omitempty" xml:"compute,omitempty" type:"Struct"`
	// The saved elastic policy configuration, which includes the enablement status, the upper and lower limits of the number of instances, the maximum number of concurrent sessions per instance, and the session idle timeout. The upper and lower limits of the number of instances are configuration values. The actual number of instances is subject to the snapshot queried by using sandboxPhaseCounts.
	Hpa *UpdateCustomAgentResponseBodyDataRuntimeHpa `json:"hpa,omitempty" xml:"hpa,omitempty" type:"Struct"`
	// The session policy configuration of the agent.
	//
	// This parameter is required.
	SessionPolicy *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy `json:"sessionPolicy,omitempty" xml:"sessionPolicy,omitempty" type:"Struct"`
}

func (s UpdateCustomAgentResponseBodyDataRuntime) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataRuntime) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataRuntime) GetCompute() *UpdateCustomAgentResponseBodyDataRuntimeCompute {
	return s.Compute
}

func (s *UpdateCustomAgentResponseBodyDataRuntime) GetHpa() *UpdateCustomAgentResponseBodyDataRuntimeHpa {
	return s.Hpa
}

func (s *UpdateCustomAgentResponseBodyDataRuntime) GetSessionPolicy() *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy {
	return s.SessionPolicy
}

func (s *UpdateCustomAgentResponseBodyDataRuntime) SetCompute(v *UpdateCustomAgentResponseBodyDataRuntimeCompute) *UpdateCustomAgentResponseBodyDataRuntime {
	s.Compute = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntime) SetHpa(v *UpdateCustomAgentResponseBodyDataRuntimeHpa) *UpdateCustomAgentResponseBodyDataRuntime {
	s.Hpa = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntime) SetSessionPolicy(v *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) *UpdateCustomAgentResponseBodyDataRuntime {
	s.SessionPolicy = v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntime) Validate() error {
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

type UpdateCustomAgentResponseBodyDataRuntimeCompute struct {
	// The computing specification. Valid values:
	//
	// - INTERACTIVE: 1 vCPU and 2 GiB of memory.
	//
	// - STANDARD: 2 vCPUs and 4 GiB of memory.
	//
	// - HEAVY: 4 vCPUs and 8 GiB of memory.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	ComputeClass *string `json:"computeClass,omitempty" xml:"computeClass,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataRuntimeCompute) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataRuntimeCompute) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeCompute) GetComputeClass() *string {
	return s.ComputeClass
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeCompute) SetComputeClass(v string) *UpdateCustomAgentResponseBodyDataRuntimeCompute {
	s.ComputeClass = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeCompute) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataRuntimeHpa struct {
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
	// The maximum session idle time in the current configuration, in seconds.
	//
	// example:
	//
	// 600
	SessionTtlSeconds *int32 `json:"sessionTtlSeconds,omitempty" xml:"sessionTtlSeconds,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataRuntimeHpa) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataRuntimeHpa) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) GetMaxConcurrentSessionsPerSandbox() *int32 {
	return s.MaxConcurrentSessionsPerSandbox
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) GetSessionTtlSeconds() *int32 {
	return s.SessionTtlSeconds
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) SetEnabled(v bool) *UpdateCustomAgentResponseBodyDataRuntimeHpa {
	s.Enabled = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) SetMaxConcurrentSessionsPerSandbox(v int32) *UpdateCustomAgentResponseBodyDataRuntimeHpa {
	s.MaxConcurrentSessionsPerSandbox = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) SetMaxSandboxCount(v int32) *UpdateCustomAgentResponseBodyDataRuntimeHpa {
	s.MaxSandboxCount = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) SetMinSandboxCount(v int32) *UpdateCustomAgentResponseBodyDataRuntimeHpa {
	s.MinSandboxCount = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) SetSessionTtlSeconds(v int32) *UpdateCustomAgentResponseBodyDataRuntimeHpa {
	s.SessionTtlSeconds = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeHpa) Validate() error {
	return dara.Validate(s)
}

type UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy struct {
	// The name of the HTTP request header used by the session policy. This parameter is applicable to ISOLATED_HEADER_FIELD.
	//
	// example:
	//
	// X-Session-Id
	HeaderName *string `json:"headerName,omitempty" xml:"headerName,omitempty"`
	// The session policy type. Valid values:
	//
	// - AFFINITY: Indicates session affinity.
	//
	// - ISOLATED_HEADER_FIELD: Associates sessions by using the request header specified by headerName.
	//
	// - ISOLATED_COOKIE: This value is not recommended.
	//
	// The compatible value DISABLED in the request is returned as AFFINITY.
	//
	// This parameter is required.
	//
	// example:
	//
	// AFFINITY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) GoString() string {
	return s.String()
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) GetHeaderName() *string {
	return s.HeaderName
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) GetType() *string {
	return s.Type
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) SetHeaderName(v string) *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy {
	s.HeaderName = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) SetType(v string) *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy {
	s.Type = &v
	return s
}

func (s *UpdateCustomAgentResponseBodyDataRuntimeSessionPolicy) Validate() error {
	return dara.Validate(s)
}
