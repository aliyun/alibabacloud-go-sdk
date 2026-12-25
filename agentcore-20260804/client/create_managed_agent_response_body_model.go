// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateManagedAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateManagedAgentResponseBody
	GetCode() *string
	SetData(v *CreateManagedAgentResponseBodyData) *CreateManagedAgentResponseBody
	GetData() *CreateManagedAgentResponseBodyData
	SetHttpStatusCode(v int32) *CreateManagedAgentResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateManagedAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateManagedAgentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateManagedAgentResponseBody
	GetSuccess() *bool
}

type CreateManagedAgentResponseBody struct {
	// The business status code. The value is SUCCESS if the request succeeds.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The managed Harness agent information after creation.
	Data *CreateManagedAgentResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code. The value is 200 if the request succeeds.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The request processing result message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1a2b3c4d-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateManagedAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateManagedAgentResponseBody) GetData() *CreateManagedAgentResponseBodyData {
	return s.Data
}

func (s *CreateManagedAgentResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateManagedAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateManagedAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateManagedAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateManagedAgentResponseBody) SetCode(v string) *CreateManagedAgentResponseBody {
	s.Code = &v
	return s
}

func (s *CreateManagedAgentResponseBody) SetData(v *CreateManagedAgentResponseBodyData) *CreateManagedAgentResponseBody {
	s.Data = v
	return s
}

func (s *CreateManagedAgentResponseBody) SetHttpStatusCode(v int32) *CreateManagedAgentResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateManagedAgentResponseBody) SetMessage(v string) *CreateManagedAgentResponseBody {
	s.Message = &v
	return s
}

func (s *CreateManagedAgentResponseBody) SetRequestId(v string) *CreateManagedAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateManagedAgentResponseBody) SetSuccess(v bool) *CreateManagedAgentResponseBody {
	s.Success = &v
	return s
}

func (s *CreateManagedAgentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyData struct {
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
	// The ID of the managed Harness agent.
	//
	// example:
	//
	// agent-1
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The NAS storage mount configuration. Currently, the AgenticFS type is supported to mount file directories in access points to agent runtime instances. The total number of NAS mounts and ossMounts cannot exceed 10.
	AgenticFsMounts []*CreateManagedAgentResponseBodyDataAgenticFsMounts `json:"agenticFsMounts,omitempty" xml:"agenticFsMounts,omitempty" type:"Repeated"`
	// The explicitly configured skills.
	ConfiguredSkills []*CreateManagedAgentResponseBodyDataConfiguredSkills `json:"configuredSkills,omitempty" xml:"configuredSkills,omitempty" type:"Repeated"`
	// The expected context resource configuration.
	ContextConfiguration *CreateManagedAgentResponseBodyDataContextConfiguration `json:"contextConfiguration,omitempty" xml:"contextConfiguration,omitempty" type:"Struct"`
	// The creation mode.
	//
	// example:
	//
	// Managed
	CreateMode *string `json:"createMode,omitempty" xml:"createMode,omitempty"`
	// The creation time in RFC 3339 format.
	//
	// example:
	//
	// 2026-01-01T00:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The deployment type.
	//
	// example:
	//
	// Managed
	DeployType *string `json:"deployType,omitempty" xml:"deployType,omitempty"`
	// The description of the managed Harness agent.
	//
	// example:
	//
	// Agent for code review
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The effective context resource configuration.
	EffectiveContextConfiguration *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration `json:"effectiveContextConfiguration,omitempty" xml:"effectiveContextConfiguration,omitempty" type:"Struct"`
	// The environment configuration information.
	Environment *CreateManagedAgentResponseBodyDataEnvironment `json:"environment,omitempty" xml:"environment,omitempty" type:"Struct"`
	// The agent runtime framework.
	Harness *CreateManagedAgentResponseBodyDataHarness `json:"harness,omitempty" xml:"harness,omitempty" type:"Struct"`
	// The saved Human-in-the-Loop (HITL) configuration for the managed agent. The askUser.enabled field indicates whether the agent is allowed to ask questions. A missing or null object does not equate to explicit disabling. This field does not indicate that the runtime configuration has taken effect.
	//
	// if can be null:
	// true
	Hitl *CreateManagedAgentResponseBodyDataHitl `json:"hitl,omitempty" xml:"hitl,omitempty" type:"Struct"`
	// The agent instruction, which is used to guide the behavior of the agent.
	//
	// example:
	//
	// You are a code review assistant
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The latest specification version number.
	//
	// example:
	//
	// 1
	LatestSpecVersion *int64 `json:"latestSpecVersion,omitempty" xml:"latestSpecVersion,omitempty"`
	// The latest version status.
	//
	// example:
	//
	// succeeded
	LatestVersionStatus *string `json:"latestVersionStatus,omitempty" xml:"latestVersionStatus,omitempty"`
	// 托管智能体已保存的记忆范围配置（memory.scope），由 CreateManagedAgent、UpdateManagedAgent 和 GetManagedAgent 返回。该字段反映控制面保存的目标配置，不代表运行时已生效。
	//
	// if can be null:
	// true
	Memory *CreateManagedAgentResponseBodyDataMemory `json:"memory,omitempty" xml:"memory,omitempty" type:"Struct"`
	// The model configuration information.
	Model *CreateManagedAgentResponseBodyDataModel `json:"model,omitempty" xml:"model,omitempty" type:"Struct"`
	// The name of the managed Harness agent.
	//
	// example:
	//
	// my-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network configuration information.
	Network *CreateManagedAgentResponseBodyDataNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The list of OSS mounts, with a maximum of 10 items.
	OssMounts []*CreateManagedAgentResponseBodyDataOssMounts `json:"ossMounts,omitempty" xml:"ossMounts,omitempty" type:"Repeated"`
	// The prompt variable declarations.
	PromptVariables []*CreateManagedAgentResponseBodyDataPromptVariables `json:"promptVariables,omitempty" xml:"promptVariables,omitempty" type:"Repeated"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The runtime configuration information.
	Runtime *CreateManagedAgentResponseBodyDataRuntime `json:"runtime,omitempty" xml:"runtime,omitempty" type:"Struct"`
	// The instance counts of managed Harness agents by sandbox phase. Current keys include PENDING (creating or initializing), RUNNING (running), HIBERNATING (hibernating), HIBERNATED (hibernated), RESUMING (resuming), TERMINATING (terminating), and FAILED (runtime failure). Only actual phases are returned, and missing keys are treated as 0. This field is a dynamic mapping and new keys may be added later. The frontend can check if FAILED > 0 to determine whether abnormal instances exist.
	SandboxPhaseCounts map[string]*int64 `json:"sandboxPhaseCounts,omitempty" xml:"sandboxPhaseCounts,omitempty"`
	// The list of skill configurations.
	Skills []*CreateManagedAgentResponseBodyDataSkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The status of the managed Harness agent.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The list of sub-agent configurations.
	SubAgents []*CreateManagedAgentResponseBodyDataSubAgents `json:"subAgents,omitempty" xml:"subAgents,omitempty" type:"Repeated"`
	// The template configuration information.
	Template *CreateManagedAgentResponseBodyDataTemplate `json:"template,omitempty" xml:"template,omitempty" type:"Struct"`
	// The list of tool configurations.
	Tools []*CreateManagedAgentResponseBodyDataTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
	// The update time in RFC 3339 format.
	//
	// example:
	//
	// 2026-01-01T00:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// ws-1
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s CreateManagedAgentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyData) GetAccessMode() *string {
	return s.AccessMode
}

func (s *CreateManagedAgentResponseBodyData) GetAccessScope() *string {
	return s.AccessScope
}

func (s *CreateManagedAgentResponseBodyData) GetAgentId() *string {
	return s.AgentId
}

func (s *CreateManagedAgentResponseBodyData) GetAgenticFsMounts() []*CreateManagedAgentResponseBodyDataAgenticFsMounts {
	return s.AgenticFsMounts
}

func (s *CreateManagedAgentResponseBodyData) GetConfiguredSkills() []*CreateManagedAgentResponseBodyDataConfiguredSkills {
	return s.ConfiguredSkills
}

func (s *CreateManagedAgentResponseBodyData) GetContextConfiguration() *CreateManagedAgentResponseBodyDataContextConfiguration {
	return s.ContextConfiguration
}

func (s *CreateManagedAgentResponseBodyData) GetCreateMode() *string {
	return s.CreateMode
}

func (s *CreateManagedAgentResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CreateManagedAgentResponseBodyData) GetDeployType() *string {
	return s.DeployType
}

func (s *CreateManagedAgentResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *CreateManagedAgentResponseBodyData) GetEffectiveContextConfiguration() *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration {
	return s.EffectiveContextConfiguration
}

func (s *CreateManagedAgentResponseBodyData) GetEnvironment() *CreateManagedAgentResponseBodyDataEnvironment {
	return s.Environment
}

func (s *CreateManagedAgentResponseBodyData) GetHarness() *CreateManagedAgentResponseBodyDataHarness {
	return s.Harness
}

func (s *CreateManagedAgentResponseBodyData) GetHitl() *CreateManagedAgentResponseBodyDataHitl {
	return s.Hitl
}

func (s *CreateManagedAgentResponseBodyData) GetInstruction() *string {
	return s.Instruction
}

func (s *CreateManagedAgentResponseBodyData) GetLatestSpecVersion() *int64 {
	return s.LatestSpecVersion
}

func (s *CreateManagedAgentResponseBodyData) GetLatestVersionStatus() *string {
	return s.LatestVersionStatus
}

func (s *CreateManagedAgentResponseBodyData) GetMemory() *CreateManagedAgentResponseBodyDataMemory {
	return s.Memory
}

func (s *CreateManagedAgentResponseBodyData) GetModel() *CreateManagedAgentResponseBodyDataModel {
	return s.Model
}

func (s *CreateManagedAgentResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyData) GetNetwork() *CreateManagedAgentResponseBodyDataNetwork {
	return s.Network
}

func (s *CreateManagedAgentResponseBodyData) GetOssMounts() []*CreateManagedAgentResponseBodyDataOssMounts {
	return s.OssMounts
}

func (s *CreateManagedAgentResponseBodyData) GetPromptVariables() []*CreateManagedAgentResponseBodyDataPromptVariables {
	return s.PromptVariables
}

func (s *CreateManagedAgentResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateManagedAgentResponseBodyData) GetRuntime() *CreateManagedAgentResponseBodyDataRuntime {
	return s.Runtime
}

func (s *CreateManagedAgentResponseBodyData) GetSandboxPhaseCounts() map[string]*int64 {
	return s.SandboxPhaseCounts
}

func (s *CreateManagedAgentResponseBodyData) GetSkills() []*CreateManagedAgentResponseBodyDataSkills {
	return s.Skills
}

func (s *CreateManagedAgentResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CreateManagedAgentResponseBodyData) GetSubAgents() []*CreateManagedAgentResponseBodyDataSubAgents {
	return s.SubAgents
}

func (s *CreateManagedAgentResponseBodyData) GetTemplate() *CreateManagedAgentResponseBodyDataTemplate {
	return s.Template
}

func (s *CreateManagedAgentResponseBodyData) GetTools() []*CreateManagedAgentResponseBodyDataTools {
	return s.Tools
}

func (s *CreateManagedAgentResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CreateManagedAgentResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateManagedAgentResponseBodyData) SetAccessMode(v string) *CreateManagedAgentResponseBodyData {
	s.AccessMode = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetAccessScope(v string) *CreateManagedAgentResponseBodyData {
	s.AccessScope = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetAgentId(v string) *CreateManagedAgentResponseBodyData {
	s.AgentId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetAgenticFsMounts(v []*CreateManagedAgentResponseBodyDataAgenticFsMounts) *CreateManagedAgentResponseBodyData {
	s.AgenticFsMounts = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetConfiguredSkills(v []*CreateManagedAgentResponseBodyDataConfiguredSkills) *CreateManagedAgentResponseBodyData {
	s.ConfiguredSkills = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetContextConfiguration(v *CreateManagedAgentResponseBodyDataContextConfiguration) *CreateManagedAgentResponseBodyData {
	s.ContextConfiguration = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetCreateMode(v string) *CreateManagedAgentResponseBodyData {
	s.CreateMode = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetCreatedAt(v string) *CreateManagedAgentResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetDeployType(v string) *CreateManagedAgentResponseBodyData {
	s.DeployType = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetDescription(v string) *CreateManagedAgentResponseBodyData {
	s.Description = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetEffectiveContextConfiguration(v *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) *CreateManagedAgentResponseBodyData {
	s.EffectiveContextConfiguration = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetEnvironment(v *CreateManagedAgentResponseBodyDataEnvironment) *CreateManagedAgentResponseBodyData {
	s.Environment = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetHarness(v *CreateManagedAgentResponseBodyDataHarness) *CreateManagedAgentResponseBodyData {
	s.Harness = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetHitl(v *CreateManagedAgentResponseBodyDataHitl) *CreateManagedAgentResponseBodyData {
	s.Hitl = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetInstruction(v string) *CreateManagedAgentResponseBodyData {
	s.Instruction = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetLatestSpecVersion(v int64) *CreateManagedAgentResponseBodyData {
	s.LatestSpecVersion = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetLatestVersionStatus(v string) *CreateManagedAgentResponseBodyData {
	s.LatestVersionStatus = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetMemory(v *CreateManagedAgentResponseBodyDataMemory) *CreateManagedAgentResponseBodyData {
	s.Memory = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetModel(v *CreateManagedAgentResponseBodyDataModel) *CreateManagedAgentResponseBodyData {
	s.Model = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetName(v string) *CreateManagedAgentResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetNetwork(v *CreateManagedAgentResponseBodyDataNetwork) *CreateManagedAgentResponseBodyData {
	s.Network = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetOssMounts(v []*CreateManagedAgentResponseBodyDataOssMounts) *CreateManagedAgentResponseBodyData {
	s.OssMounts = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetPromptVariables(v []*CreateManagedAgentResponseBodyDataPromptVariables) *CreateManagedAgentResponseBodyData {
	s.PromptVariables = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetRegionId(v string) *CreateManagedAgentResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetRuntime(v *CreateManagedAgentResponseBodyDataRuntime) *CreateManagedAgentResponseBodyData {
	s.Runtime = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetSandboxPhaseCounts(v map[string]*int64) *CreateManagedAgentResponseBodyData {
	s.SandboxPhaseCounts = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetSkills(v []*CreateManagedAgentResponseBodyDataSkills) *CreateManagedAgentResponseBodyData {
	s.Skills = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetStatus(v string) *CreateManagedAgentResponseBodyData {
	s.Status = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetSubAgents(v []*CreateManagedAgentResponseBodyDataSubAgents) *CreateManagedAgentResponseBodyData {
	s.SubAgents = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetTemplate(v *CreateManagedAgentResponseBodyDataTemplate) *CreateManagedAgentResponseBodyData {
	s.Template = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetTools(v []*CreateManagedAgentResponseBodyDataTools) *CreateManagedAgentResponseBodyData {
	s.Tools = v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetUpdatedAt(v string) *CreateManagedAgentResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) SetWorkspaceId(v string) *CreateManagedAgentResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyData) Validate() error {
	if s.AgenticFsMounts != nil {
		for _, item := range s.AgenticFsMounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ConfiguredSkills != nil {
		for _, item := range s.ConfiguredSkills {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ContextConfiguration != nil {
		if err := s.ContextConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.EffectiveContextConfiguration != nil {
		if err := s.EffectiveContextConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.Environment != nil {
		if err := s.Environment.Validate(); err != nil {
			return err
		}
	}
	if s.Harness != nil {
		if err := s.Harness.Validate(); err != nil {
			return err
		}
	}
	if s.Hitl != nil {
		if err := s.Hitl.Validate(); err != nil {
			return err
		}
	}
	if s.Memory != nil {
		if err := s.Memory.Validate(); err != nil {
			return err
		}
	}
	if s.Model != nil {
		if err := s.Model.Validate(); err != nil {
			return err
		}
	}
	if s.Network != nil {
		if err := s.Network.Validate(); err != nil {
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
	if s.PromptVariables != nil {
		for _, item := range s.PromptVariables {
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
	if s.Skills != nil {
		for _, item := range s.Skills {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SubAgents != nil {
		for _, item := range s.SubAgents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Template != nil {
		if err := s.Template.Validate(); err != nil {
			return err
		}
	}
	if s.Tools != nil {
		for _, item := range s.Tools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataAgenticFsMounts struct {
	// example:
	//
	// ap-0123456789abcdef0
	AccessPointId *string `json:"accessPointId,omitempty" xml:"accessPointId,omitempty"`
	// example:
	//
	// 0123456789
	FileSystemId *string `json:"fileSystemId,omitempty" xml:"fileSystemId,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or overlap in parent-child relationships, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/agenticfs/data
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The existing non-empty relative directory under the access point. This parameter is required for each mount item and validated by the backend. Root directories, absolute paths, and parent directory segments are not allowed.
	//
	// example:
	//
	// workspace/data
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether the mount is read-only. If omitted, the default value is false. This does not represent a RAM role read-only policy.
	//
	// example:
	//
	// false
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
	// The domain name of the access point. This parameter is required for each mount item and validated by the backend. It must not include the protocol, port, or path. Use the DomainName value from the NAS ListAccessPoints response.
	//
	// example:
	//
	// ap-0123456789abcdef0.0123456789-vlm36.cn-hangzhou.nas.aliyuncs.com
	Server *string `json:"server,omitempty" xml:"server,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataAgenticFsMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataAgenticFsMounts) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) GetPath() *string {
	return s.Path
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) GetServer() *string {
	return s.Server
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) SetAccessPointId(v string) *CreateManagedAgentResponseBodyDataAgenticFsMounts {
	s.AccessPointId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) SetFileSystemId(v string) *CreateManagedAgentResponseBodyDataAgenticFsMounts {
	s.FileSystemId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) SetMountPath(v string) *CreateManagedAgentResponseBodyDataAgenticFsMounts {
	s.MountPath = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) SetPath(v string) *CreateManagedAgentResponseBodyDataAgenticFsMounts {
	s.Path = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) SetReadOnly(v bool) *CreateManagedAgentResponseBodyDataAgenticFsMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) SetServer(v string) *CreateManagedAgentResponseBodyDataAgenticFsMounts {
	s.Server = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataAgenticFsMounts) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataConfiguredSkills struct {
	// The name of the skill in the Workspace AI Registry.
	//
	// This parameter is required.
	//
	// example:
	//
	// web-search
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The source type of the skill. Valid values: REFERENCE (references the AI Registry) and STATIC (statically provided with the package).
	//
	// example:
	//
	// REFERENCE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The legacy compatibility field. For new requests, use sourceType and versionSelector.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version selector for the skill reference. Supports LABEL for tags and VERSION for specific versions. If omitted, LABEL/latest is used. Selectors are not provided for STATIC sources.
	VersionSelector *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector `json:"versionSelector,omitempty" xml:"versionSelector,omitempty" type:"Struct"`
}

func (s CreateManagedAgentResponseBodyDataConfiguredSkills) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataConfiguredSkills) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) GetVersionSelector() *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector {
	return s.VersionSelector
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) SetName(v string) *CreateManagedAgentResponseBodyDataConfiguredSkills {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) SetSourceType(v string) *CreateManagedAgentResponseBodyDataConfiguredSkills {
	s.SourceType = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) SetVersion(v string) *CreateManagedAgentResponseBodyDataConfiguredSkills {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) SetVersionSelector(v *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) *CreateManagedAgentResponseBodyDataConfiguredSkills {
	s.VersionSelector = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkills) Validate() error {
	if s.VersionSelector != nil {
		if err := s.VersionSelector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector struct {
	// The type of the version selector. Valid values: LABEL (select by tag) and VERSION (select by specific version).
	//
	// example:
	//
	// LABEL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The value of the selector. For LABEL, this is the tag name, such as latest. For VERSION, this is the specific version number.
	//
	// example:
	//
	// latest
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) GetValue() *string {
	return s.Value
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) SetType(v string) *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) SetValue(v string) *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector {
	s.Value = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataContextConfiguration struct {
	// The context resource selection.
	Bindings []*CreateManagedAgentResponseBodyDataContextConfigurationBindings `json:"bindings,omitempty" xml:"bindings,omitempty" type:"Repeated"`
	// Specifies whether to enable context resources.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataContextConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataContextConfiguration) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataContextConfiguration) GetBindings() []*CreateManagedAgentResponseBodyDataContextConfigurationBindings {
	return s.Bindings
}

func (s *CreateManagedAgentResponseBodyDataContextConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentResponseBodyDataContextConfiguration) SetBindings(v []*CreateManagedAgentResponseBodyDataContextConfigurationBindings) *CreateManagedAgentResponseBodyDataContextConfiguration {
	s.Bindings = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataContextConfiguration) SetEnabled(v bool) *CreateManagedAgentResponseBodyDataContextConfiguration {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataContextConfiguration) Validate() error {
	if s.Bindings != nil {
		for _, item := range s.Bindings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataContextConfigurationBindings struct {
	// The context resource ID in the current workspace.
	//
	// example:
	//
	// kb-example
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The context resource type.
	//
	// example:
	//
	// KNOWLEDGE_BASE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataContextConfigurationBindings) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataContextConfigurationBindings) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataContextConfigurationBindings) GetResourceId() *string {
	return s.ResourceId
}

func (s *CreateManagedAgentResponseBodyDataContextConfigurationBindings) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentResponseBodyDataContextConfigurationBindings) SetResourceId(v string) *CreateManagedAgentResponseBodyDataContextConfigurationBindings {
	s.ResourceId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataContextConfigurationBindings) SetType(v string) *CreateManagedAgentResponseBodyDataContextConfigurationBindings {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataContextConfigurationBindings) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataEffectiveContextConfiguration struct {
	// The context resource selection.
	Bindings []*CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings `json:"bindings,omitempty" xml:"bindings,omitempty" type:"Repeated"`
	// Specifies whether to enable context resources.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) GetBindings() []*CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings {
	return s.Bindings
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) SetBindings(v []*CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration {
	s.Bindings = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) SetEnabled(v bool) *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfiguration) Validate() error {
	if s.Bindings != nil {
		for _, item := range s.Bindings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings struct {
	// The context resource ID in the current workspace.
	//
	// example:
	//
	// kb-example
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The context resource type.
	//
	// example:
	//
	// KNOWLEDGE_BASE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) GetResourceId() *string {
	return s.ResourceId
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) SetResourceId(v string) *CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings {
	s.ResourceId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) SetType(v string) *CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataEnvironment struct {
	// The list of credential references.
	CredentialReferences []*CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences `json:"credentialReferences,omitempty" xml:"credentialReferences,omitempty" type:"Repeated"`
	// The list of environment variables.
	Variables []*CreateManagedAgentResponseBodyDataEnvironmentVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Repeated"`
}

func (s CreateManagedAgentResponseBodyDataEnvironment) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataEnvironment) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataEnvironment) GetCredentialReferences() []*CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences {
	return s.CredentialReferences
}

func (s *CreateManagedAgentResponseBodyDataEnvironment) GetVariables() []*CreateManagedAgentResponseBodyDataEnvironmentVariables {
	return s.Variables
}

func (s *CreateManagedAgentResponseBodyDataEnvironment) SetCredentialReferences(v []*CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences) *CreateManagedAgentResponseBodyDataEnvironment {
	s.CredentialReferences = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEnvironment) SetVariables(v []*CreateManagedAgentResponseBodyDataEnvironmentVariables) *CreateManagedAgentResponseBodyDataEnvironment {
	s.Variables = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEnvironment) Validate() error {
	if s.CredentialReferences != nil {
		for _, item := range s.CredentialReferences {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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

type CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences struct {
	// The credential ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cred-1
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences) GetCredentialId() *string {
	return s.CredentialId
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences) SetCredentialId(v string) *CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences {
	s.CredentialId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentCredentialReferences) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataEnvironmentVariables struct {
	// The name of the environment variable.
	//
	// This parameter is required.
	//
	// example:
	//
	// API_KEY
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The value of the environment variable.
	//
	// This parameter is required.
	//
	// example:
	//
	// sk-xxxx
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataEnvironmentVariables) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataEnvironmentVariables) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentVariables) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentVariables) GetValue() *string {
	return s.Value
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentVariables) SetName(v string) *CreateManagedAgentResponseBodyDataEnvironmentVariables {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentVariables) SetValue(v string) *CreateManagedAgentResponseBodyDataEnvironmentVariables {
	s.Value = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataEnvironmentVariables) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataHarness struct {
	// The runtime framework configuration.
	Configuration *CreateManagedAgentResponseBodyDataHarnessConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The total number of instances that are not aligned with the pool target image tag.
	//
	// example:
	//
	// 2
	OutdatedInstanceCount *int64 `json:"outdatedInstanceCount,omitempty" xml:"outdatedInstanceCount,omitempty"`
	// The runtime framework type.
	//
	// example:
	//
	// qodercli
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The Harness version corresponding to the pool target image.
	//
	// example:
	//
	// 202611031754
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataHarness) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataHarness) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataHarness) GetConfiguration() *CreateManagedAgentResponseBodyDataHarnessConfiguration {
	return s.Configuration
}

func (s *CreateManagedAgentResponseBodyDataHarness) GetOutdatedInstanceCount() *int64 {
	return s.OutdatedInstanceCount
}

func (s *CreateManagedAgentResponseBodyDataHarness) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentResponseBodyDataHarness) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentResponseBodyDataHarness) SetConfiguration(v *CreateManagedAgentResponseBodyDataHarnessConfiguration) *CreateManagedAgentResponseBodyDataHarness {
	s.Configuration = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHarness) SetOutdatedInstanceCount(v int64) *CreateManagedAgentResponseBodyDataHarness {
	s.OutdatedInstanceCount = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHarness) SetType(v string) *CreateManagedAgentResponseBodyDataHarness {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHarness) SetVersion(v string) *CreateManagedAgentResponseBodyDataHarness {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHarness) Validate() error {
	if s.Configuration != nil {
		if err := s.Configuration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataHarnessConfiguration struct {
	// The ID of the connector account key record bound to qodercli, not the original service account key.
	//
	// example:
	//
	// key-xxxx
	ConnectorServiceAccountKey *string `json:"connectorServiceAccountKey,omitempty" xml:"connectorServiceAccountKey,omitempty"`
	// The name of the connector account bound to qodercli.
	//
	// example:
	//
	// my-connector-key
	ConnectorServiceAccountName *string `json:"connectorServiceAccountName,omitempty" xml:"connectorServiceAccountName,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataHarnessConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataHarnessConfiguration) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataHarnessConfiguration) GetConnectorServiceAccountKey() *string {
	return s.ConnectorServiceAccountKey
}

func (s *CreateManagedAgentResponseBodyDataHarnessConfiguration) GetConnectorServiceAccountName() *string {
	return s.ConnectorServiceAccountName
}

func (s *CreateManagedAgentResponseBodyDataHarnessConfiguration) SetConnectorServiceAccountKey(v string) *CreateManagedAgentResponseBodyDataHarnessConfiguration {
	s.ConnectorServiceAccountKey = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHarnessConfiguration) SetConnectorServiceAccountName(v string) *CreateManagedAgentResponseBodyDataHarnessConfiguration {
	s.ConnectorServiceAccountName = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHarnessConfiguration) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataHitl struct {
	// The saved configuration for agent questions. If the object is missing, empty, or null, the enabled field must not be automatically treated as false.
	//
	// if can be null:
	// true
	AskUser *CreateManagedAgentResponseBodyDataHitlAskUser `json:"askUser,omitempty" xml:"askUser,omitempty" type:"Struct"`
}

func (s CreateManagedAgentResponseBodyDataHitl) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataHitl) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataHitl) GetAskUser() *CreateManagedAgentResponseBodyDataHitlAskUser {
	return s.AskUser
}

func (s *CreateManagedAgentResponseBodyDataHitl) SetAskUser(v *CreateManagedAgentResponseBodyDataHitlAskUser) *CreateManagedAgentResponseBodyDataHitl {
	s.AskUser = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHitl) Validate() error {
	if s.AskUser != nil {
		if err := s.AskUser.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataHitlAskUser struct {
	// Specifies whether to allow the agent to confirm details or collect required information through a form when executing a task. A value of true indicates that the feature is enabled. A value of false indicates that the feature is explicitly disabled. If the field is missing or set to null, it indicates that the feature is not specified, which is not equivalent to false.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataHitlAskUser) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataHitlAskUser) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataHitlAskUser) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentResponseBodyDataHitlAskUser) SetEnabled(v bool) *CreateManagedAgentResponseBodyDataHitlAskUser {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataHitlAskUser) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataMemory struct {
	// 托管智能体的记忆范围配置，投影输出到 agent.yaml 的 spec.memory.scope。
	//
	// if can be null:
	// true
	Scope *CreateManagedAgentResponseBodyDataMemoryScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
}

func (s CreateManagedAgentResponseBodyDataMemory) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataMemory) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataMemory) GetScope() *CreateManagedAgentResponseBodyDataMemoryScope {
	return s.Scope
}

func (s *CreateManagedAgentResponseBodyDataMemory) SetScope(v *CreateManagedAgentResponseBodyDataMemoryScope) *CreateManagedAgentResponseBodyDataMemory {
	s.Scope = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataMemory) Validate() error {
	if s.Scope != nil {
		if err := s.Scope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataMemoryScope struct {
	// 仅在 mode 为 custom_mapping 时有效（其他模式包括 custom 禁止传入）。通过单值 JSONPath 从请求体提取 agentId、userId、teamId（sessionId 为预留字段，当前运行时不消费，由系统自动管理）；省略、传 null 或 {} 时按 none 默认模式处理。
	//
	// if can be null:
	// true
	Mapping *CreateManagedAgentResponseBodyDataMemoryScopeMapping `json:"mapping,omitempty" xml:"mapping,omitempty" type:"Struct"`
	// 记忆范围策略模式，支持 none（默认模式）、agent_identity（用户认证）、appflow（IM 集成）、custom（显式传参）、custom_mapping（参数指定）。
	//
	// example:
	//
	// custom
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataMemoryScope) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataMemoryScope) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataMemoryScope) GetMapping() *CreateManagedAgentResponseBodyDataMemoryScopeMapping {
	return s.Mapping
}

func (s *CreateManagedAgentResponseBodyDataMemoryScope) GetMode() *string {
	return s.Mode
}

func (s *CreateManagedAgentResponseBodyDataMemoryScope) SetMapping(v *CreateManagedAgentResponseBodyDataMemoryScopeMapping) *CreateManagedAgentResponseBodyDataMemoryScope {
	s.Mapping = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataMemoryScope) SetMode(v string) *CreateManagedAgentResponseBodyDataMemoryScope {
	s.Mode = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataMemoryScope) Validate() error {
	if s.Mapping != nil {
		if err := s.Mapping.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataMemoryScopeMapping struct {
	// 可选的单值 JSONPath（以 $ 开头，≤ 256 字节），用于从请求体提取记忆隔离的 agentId；未配置或未命中时省略。
	//
	// example:
	//
	// $.forwardedProps.customer.agentId
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// 预留字段，当前运行时不消费（sessionId 由系统自动管理）。可选的单值 JSONPath（以 $ 开头，≤ 256 字节）；控制面校验格式并保留存储与返回，不投影到运行时配置。
	//
	// example:
	//
	// $.threadId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 可选的单值 JSONPath（以 $ 开头，≤ 256 字节），用于从请求体提取记忆隔离的 teamId；未配置或未命中时省略。
	//
	// example:
	//
	// $.forwardedProps.customer.teamId
	TeamId *string `json:"teamId,omitempty" xml:"teamId,omitempty"`
	// 可选的单值 JSONPath（以 $ 开头，≤ 256 字节），用于从请求体提取记忆隔离的 userId；未配置或未命中时省略。
	//
	// example:
	//
	// $.forwardedProps.customer.uid
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataMemoryScopeMapping) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataMemoryScopeMapping) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) GetAgentId() *string {
	return s.AgentId
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) GetSessionId() *string {
	return s.SessionId
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) GetTeamId() *string {
	return s.TeamId
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) GetUserId() *string {
	return s.UserId
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) SetAgentId(v string) *CreateManagedAgentResponseBodyDataMemoryScopeMapping {
	s.AgentId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) SetSessionId(v string) *CreateManagedAgentResponseBodyDataMemoryScopeMapping {
	s.SessionId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) SetTeamId(v string) *CreateManagedAgentResponseBodyDataMemoryScopeMapping {
	s.TeamId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) SetUserId(v string) *CreateManagedAgentResponseBodyDataMemoryScopeMapping {
	s.UserId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataMemoryScopeMapping) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataModel struct {
	// The model connection ID.
	//
	// example:
	//
	// mc-1
	ModelConnectionId *string `json:"modelConnectionId,omitempty" xml:"modelConnectionId,omitempty"`
	// The upstream model name.
	//
	// example:
	//
	// qwen-max
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The model token quota configuration and usage status for the current period. This field is empty if no quota is configured.
	Quota *CreateManagedAgentResponseBodyDataModelQuota `json:"quota,omitempty" xml:"quota,omitempty" type:"Struct"`
	// The thinking level.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// high
	ThinkingLevel *string `json:"thinkingLevel,omitempty" xml:"thinkingLevel,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataModel) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataModel) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataModel) GetModelConnectionId() *string {
	return s.ModelConnectionId
}

func (s *CreateManagedAgentResponseBodyDataModel) GetModelName() *string {
	return s.ModelName
}

func (s *CreateManagedAgentResponseBodyDataModel) GetQuota() *CreateManagedAgentResponseBodyDataModelQuota {
	return s.Quota
}

func (s *CreateManagedAgentResponseBodyDataModel) GetThinkingLevel() *string {
	return s.ThinkingLevel
}

func (s *CreateManagedAgentResponseBodyDataModel) SetModelConnectionId(v string) *CreateManagedAgentResponseBodyDataModel {
	s.ModelConnectionId = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModel) SetModelName(v string) *CreateManagedAgentResponseBodyDataModel {
	s.ModelName = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModel) SetQuota(v *CreateManagedAgentResponseBodyDataModelQuota) *CreateManagedAgentResponseBodyDataModel {
	s.Quota = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModel) SetThinkingLevel(v string) *CreateManagedAgentResponseBodyDataModel {
	s.ThinkingLevel = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModel) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataModelQuota struct {
	// Specifies whether the quota is enabled. This field is not returned if no quota is configured.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The quota limit type. Currently, only token is supported.
	//
	// example:
	//
	// token
	LimitType *string `json:"limitType,omitempty" xml:"limitType,omitempty"`
	// Specifies whether the quota is exceeded in the current period. This field is read-only and returned by the backend.
	//
	// example:
	//
	// false
	OverLimit *bool `json:"overLimit,omitempty" xml:"overLimit,omitempty"`
	// The quota statistical period. A value of day indicates daily, and a value of month indicates monthly.
	//
	// example:
	//
	// day
	PeriodType *string `json:"periodType,omitempty" xml:"periodType,omitempty"`
	// The gateway quota rule status. This field is read-only and returned by the backend.
	//
	// example:
	//
	// ACTIVE
	RuleStatus *string `json:"ruleStatus,omitempty" xml:"ruleStatus,omitempty"`
	// The maximum number of tokens allowed to be consumed in a single period.
	//
	// example:
	//
	// 1000000
	UsageLimit *int64 `json:"usageLimit,omitempty" xml:"usageLimit,omitempty"`
	// The number of tokens consumed in the current period. This field is read-only and returned by the backend.
	//
	// example:
	//
	// 12345
	UsedAmount *int64 `json:"usedAmount,omitempty" xml:"usedAmount,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataModelQuota) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataModelQuota) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) GetLimitType() *string {
	return s.LimitType
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) GetOverLimit() *bool {
	return s.OverLimit
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) GetPeriodType() *string {
	return s.PeriodType
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) GetRuleStatus() *string {
	return s.RuleStatus
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) GetUsageLimit() *int64 {
	return s.UsageLimit
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) GetUsedAmount() *int64 {
	return s.UsedAmount
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) SetEnabled(v bool) *CreateManagedAgentResponseBodyDataModelQuota {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) SetLimitType(v string) *CreateManagedAgentResponseBodyDataModelQuota {
	s.LimitType = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) SetOverLimit(v bool) *CreateManagedAgentResponseBodyDataModelQuota {
	s.OverLimit = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) SetPeriodType(v string) *CreateManagedAgentResponseBodyDataModelQuota {
	s.PeriodType = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) SetRuleStatus(v string) *CreateManagedAgentResponseBodyDataModelQuota {
	s.RuleStatus = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) SetUsageLimit(v int64) *CreateManagedAgentResponseBodyDataModelQuota {
	s.UsageLimit = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) SetUsedAmount(v int64) *CreateManagedAgentResponseBodyDataModelQuota {
	s.UsedAmount = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataModelQuota) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataNetwork struct {
	// The public network access configuration.
	AccessInternet *CreateManagedAgentResponseBodyDataNetworkAccessInternet `json:"accessInternet,omitempty" xml:"accessInternet,omitempty" type:"Struct"`
	// The VPC access configuration.
	AccessVpc *CreateManagedAgentResponseBodyDataNetworkAccessVpc `json:"accessVpc,omitempty" xml:"accessVpc,omitempty" type:"Struct"`
}

func (s CreateManagedAgentResponseBodyDataNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataNetwork) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataNetwork) GetAccessInternet() *CreateManagedAgentResponseBodyDataNetworkAccessInternet {
	return s.AccessInternet
}

func (s *CreateManagedAgentResponseBodyDataNetwork) GetAccessVpc() *CreateManagedAgentResponseBodyDataNetworkAccessVpc {
	return s.AccessVpc
}

func (s *CreateManagedAgentResponseBodyDataNetwork) SetAccessInternet(v *CreateManagedAgentResponseBodyDataNetworkAccessInternet) *CreateManagedAgentResponseBodyDataNetwork {
	s.AccessInternet = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataNetwork) SetAccessVpc(v *CreateManagedAgentResponseBodyDataNetworkAccessVpc) *CreateManagedAgentResponseBodyDataNetwork {
	s.AccessVpc = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataNetwork) Validate() error {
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

type CreateManagedAgentResponseBodyDataNetworkAccessInternet struct {
	// Specifies whether to allow Internet access.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataNetworkAccessInternet) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataNetworkAccessInternet) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataNetworkAccessInternet) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentResponseBodyDataNetworkAccessInternet) SetEnabled(v bool) *CreateManagedAgentResponseBodyDataNetworkAccessInternet {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataNetworkAccessInternet) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataNetworkAccessVpc struct {
	// Specifies whether to allow VPC access.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataNetworkAccessVpc) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataNetworkAccessVpc) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataNetworkAccessVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentResponseBodyDataNetworkAccessVpc) SetEnabled(v bool) *CreateManagedAgentResponseBodyDataNetworkAccessVpc {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataNetworkAccessVpc) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataOssMounts struct {
	// The name of the OSS bucket. This parameter is required for each mount item and is validated by the backend.
	//
	// example:
	//
	// bucket-001
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or overlap in parent-child relationships, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/oss/datasets
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The non-empty relative directory prefix in the currently configured bucket.
	//
	// example:
	//
	// datasets
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether to mount the directory as read-only. Default value: false.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataOssMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataOssMounts) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) GetBucketName() *string {
	return s.BucketName
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) GetPath() *string {
	return s.Path
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) SetBucketName(v string) *CreateManagedAgentResponseBodyDataOssMounts {
	s.BucketName = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) SetMountPath(v string) *CreateManagedAgentResponseBodyDataOssMounts {
	s.MountPath = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) SetPath(v string) *CreateManagedAgentResponseBodyDataOssMounts {
	s.Path = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) SetReadOnly(v bool) *CreateManagedAgentResponseBodyDataOssMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataOssMounts) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataPromptVariables struct {
	// The default value.
	//
	// example:
	//
	// default
	DefaultValue *string `json:"defaultValue,omitempty" xml:"defaultValue,omitempty"`
	// The description of the variable.
	//
	// example:
	//
	// desc
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the variable.
	//
	// example:
	//
	// brand
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataPromptVariables) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataPromptVariables) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataPromptVariables) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *CreateManagedAgentResponseBodyDataPromptVariables) GetDescription() *string {
	return s.Description
}

func (s *CreateManagedAgentResponseBodyDataPromptVariables) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataPromptVariables) SetDefaultValue(v string) *CreateManagedAgentResponseBodyDataPromptVariables {
	s.DefaultValue = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataPromptVariables) SetDescription(v string) *CreateManagedAgentResponseBodyDataPromptVariables {
	s.Description = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataPromptVariables) SetName(v string) *CreateManagedAgentResponseBodyDataPromptVariables {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataPromptVariables) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataRuntime struct {
	// The compute configuration.
	//
	// This parameter is required.
	Compute *CreateManagedAgentResponseBodyDataRuntimeCompute `json:"compute,omitempty" xml:"compute,omitempty" type:"Struct"`
	// The sandbox auto-scaling and session configuration.
	Hpa *CreateManagedAgentResponseBodyDataRuntimeHpa `json:"hpa,omitempty" xml:"hpa,omitempty" type:"Struct"`
	// The session policy configuration.
	//
	// This parameter is required.
	SessionPolicy *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy `json:"sessionPolicy,omitempty" xml:"sessionPolicy,omitempty" type:"Struct"`
}

func (s CreateManagedAgentResponseBodyDataRuntime) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataRuntime) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataRuntime) GetCompute() *CreateManagedAgentResponseBodyDataRuntimeCompute {
	return s.Compute
}

func (s *CreateManagedAgentResponseBodyDataRuntime) GetHpa() *CreateManagedAgentResponseBodyDataRuntimeHpa {
	return s.Hpa
}

func (s *CreateManagedAgentResponseBodyDataRuntime) GetSessionPolicy() *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy {
	return s.SessionPolicy
}

func (s *CreateManagedAgentResponseBodyDataRuntime) SetCompute(v *CreateManagedAgentResponseBodyDataRuntimeCompute) *CreateManagedAgentResponseBodyDataRuntime {
	s.Compute = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntime) SetHpa(v *CreateManagedAgentResponseBodyDataRuntimeHpa) *CreateManagedAgentResponseBodyDataRuntime {
	s.Hpa = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntime) SetSessionPolicy(v *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) *CreateManagedAgentResponseBodyDataRuntime {
	s.SessionPolicy = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntime) Validate() error {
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

type CreateManagedAgentResponseBodyDataRuntimeCompute struct {
	// The compute specification.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	ComputeClass *string `json:"computeClass,omitempty" xml:"computeClass,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataRuntimeCompute) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataRuntimeCompute) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataRuntimeCompute) GetComputeClass() *string {
	return s.ComputeClass
}

func (s *CreateManagedAgentResponseBodyDataRuntimeCompute) SetComputeClass(v string) *CreateManagedAgentResponseBodyDataRuntimeCompute {
	s.ComputeClass = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeCompute) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataRuntimeHpa struct {
	// Specifies whether elastic auto-scaling is enabled in the current configuration.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The maximum number of concurrent sessions per instance in the current configuration.
	//
	// example:
	//
	// 5
	MaxConcurrentSessionsPerSandbox *int32 `json:"maxConcurrentSessionsPerSandbox,omitempty" xml:"maxConcurrentSessionsPerSandbox,omitempty"`
	// The upper limit of the number of instances in the current configuration.
	//
	// example:
	//
	// 3
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// The lower limit of the number of instances in the current configuration.
	//
	// example:
	//
	// 1
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
	// The maximum idle time for a session in the current configuration, in seconds.
	//
	// example:
	//
	// 3600
	SessionTtlSeconds *int32 `json:"sessionTtlSeconds,omitempty" xml:"sessionTtlSeconds,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataRuntimeHpa) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataRuntimeHpa) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) GetMaxConcurrentSessionsPerSandbox() *int32 {
	return s.MaxConcurrentSessionsPerSandbox
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) GetSessionTtlSeconds() *int32 {
	return s.SessionTtlSeconds
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) SetEnabled(v bool) *CreateManagedAgentResponseBodyDataRuntimeHpa {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) SetMaxConcurrentSessionsPerSandbox(v int32) *CreateManagedAgentResponseBodyDataRuntimeHpa {
	s.MaxConcurrentSessionsPerSandbox = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) SetMaxSandboxCount(v int32) *CreateManagedAgentResponseBodyDataRuntimeHpa {
	s.MaxSandboxCount = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) SetMinSandboxCount(v int32) *CreateManagedAgentResponseBodyDataRuntimeHpa {
	s.MinSandboxCount = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) SetSessionTtlSeconds(v int32) *CreateManagedAgentResponseBodyDataRuntimeHpa {
	s.SessionTtlSeconds = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeHpa) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataRuntimeSessionPolicy struct {
	// The HTTP header name used for session affinity. This field takes effect when sessionPolicy.type is set to ISOLATED_HEADER_FIELD.
	//
	// example:
	//
	// X-Session-Id
	HeaderName *string `json:"headerName,omitempty" xml:"headerName,omitempty"`
	// The session policy type.
	//
	// This parameter is required.
	//
	// example:
	//
	// DISABLED
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) GetHeaderName() *string {
	return s.HeaderName
}

func (s *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) SetHeaderName(v string) *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy {
	s.HeaderName = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) SetType(v string) *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataRuntimeSessionPolicy) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataSkills struct {
	// The effective version at runtime. This field is read-only.
	//
	// example:
	//
	// 1.0.0
	AppliedVersion *string `json:"appliedVersion,omitempty" xml:"appliedVersion,omitempty"`
	// Indicates whether the skill is from a fixed template. This field is read-only, and template items cannot be removed.
	//
	// example:
	//
	// false
	FromTemplate *bool `json:"fromTemplate,omitempty" xml:"fromTemplate,omitempty"`
	// The name of the skill.
	//
	// example:
	//
	// code-analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The current target version. This field is read-only.
	//
	// example:
	//
	// 1.0.0
	ResolvedVersion *string `json:"resolvedVersion,omitempty" xml:"resolvedVersion,omitempty"`
	// The source type of the skill. Valid values: REFERENCE (references the AI Registry) and STATIC (statically provided with the package).
	//
	// example:
	//
	// REFERENCE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The current target version for legacy client compatibility. New clients use resolvedVersion and determine the effective runtime version based on appliedVersion.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version selector for the skill reference. Supports LABEL for tags and VERSION for specific versions. If omitted, LABEL/latest is used. Selectors are not provided for STATIC sources.
	VersionSelector *CreateManagedAgentResponseBodyDataSkillsVersionSelector `json:"versionSelector,omitempty" xml:"versionSelector,omitempty" type:"Struct"`
}

func (s CreateManagedAgentResponseBodyDataSkills) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataSkills) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataSkills) GetAppliedVersion() *string {
	return s.AppliedVersion
}

func (s *CreateManagedAgentResponseBodyDataSkills) GetFromTemplate() *bool {
	return s.FromTemplate
}

func (s *CreateManagedAgentResponseBodyDataSkills) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataSkills) GetResolvedVersion() *string {
	return s.ResolvedVersion
}

func (s *CreateManagedAgentResponseBodyDataSkills) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateManagedAgentResponseBodyDataSkills) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentResponseBodyDataSkills) GetVersionSelector() *CreateManagedAgentResponseBodyDataSkillsVersionSelector {
	return s.VersionSelector
}

func (s *CreateManagedAgentResponseBodyDataSkills) SetAppliedVersion(v string) *CreateManagedAgentResponseBodyDataSkills {
	s.AppliedVersion = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkills) SetFromTemplate(v bool) *CreateManagedAgentResponseBodyDataSkills {
	s.FromTemplate = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkills) SetName(v string) *CreateManagedAgentResponseBodyDataSkills {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkills) SetResolvedVersion(v string) *CreateManagedAgentResponseBodyDataSkills {
	s.ResolvedVersion = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkills) SetSourceType(v string) *CreateManagedAgentResponseBodyDataSkills {
	s.SourceType = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkills) SetVersion(v string) *CreateManagedAgentResponseBodyDataSkills {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkills) SetVersionSelector(v *CreateManagedAgentResponseBodyDataSkillsVersionSelector) *CreateManagedAgentResponseBodyDataSkills {
	s.VersionSelector = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkills) Validate() error {
	if s.VersionSelector != nil {
		if err := s.VersionSelector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataSkillsVersionSelector struct {
	// The type of the version selector. Valid values: LABEL (select by tag) and VERSION (select by specific version).
	//
	// example:
	//
	// LABEL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The value of the selector. For LABEL, this is the tag name, such as latest. For VERSION, this is the specific version number.
	//
	// example:
	//
	// latest
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataSkillsVersionSelector) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataSkillsVersionSelector) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataSkillsVersionSelector) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentResponseBodyDataSkillsVersionSelector) GetValue() *string {
	return s.Value
}

func (s *CreateManagedAgentResponseBodyDataSkillsVersionSelector) SetType(v string) *CreateManagedAgentResponseBodyDataSkillsVersionSelector {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkillsVersionSelector) SetValue(v string) *CreateManagedAgentResponseBodyDataSkillsVersionSelector {
	s.Value = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSkillsVersionSelector) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataSubAgents struct {
	// The instruction for the sub-agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// Review the code
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The name of the sub-agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// reviewer-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The list of skills for the sub-agent.
	Skills []*CreateManagedAgentResponseBodyDataSubAgentsSkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
}

func (s CreateManagedAgentResponseBodyDataSubAgents) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataSubAgents) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataSubAgents) GetInstruction() *string {
	return s.Instruction
}

func (s *CreateManagedAgentResponseBodyDataSubAgents) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataSubAgents) GetSkills() []*CreateManagedAgentResponseBodyDataSubAgentsSkills {
	return s.Skills
}

func (s *CreateManagedAgentResponseBodyDataSubAgents) SetInstruction(v string) *CreateManagedAgentResponseBodyDataSubAgents {
	s.Instruction = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSubAgents) SetName(v string) *CreateManagedAgentResponseBodyDataSubAgents {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSubAgents) SetSkills(v []*CreateManagedAgentResponseBodyDataSubAgentsSkills) *CreateManagedAgentResponseBodyDataSubAgents {
	s.Skills = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSubAgents) Validate() error {
	if s.Skills != nil {
		for _, item := range s.Skills {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataSubAgentsSkills struct {
	// The name of the skill.
	//
	// example:
	//
	// web-search
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The version of the skill.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataSubAgentsSkills) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataSubAgentsSkills) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataSubAgentsSkills) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataSubAgentsSkills) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentResponseBodyDataSubAgentsSkills) SetName(v string) *CreateManagedAgentResponseBodyDataSubAgentsSkills {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSubAgentsSkills) SetVersion(v string) *CreateManagedAgentResponseBodyDataSubAgentsSkills {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataSubAgentsSkills) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataTemplate struct {
	// The AI registry template configuration.
	AiRegistry *CreateManagedAgentResponseBodyDataTemplateAiRegistry `json:"aiRegistry,omitempty" xml:"aiRegistry,omitempty" type:"Struct"`
}

func (s CreateManagedAgentResponseBodyDataTemplate) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataTemplate) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataTemplate) GetAiRegistry() *CreateManagedAgentResponseBodyDataTemplateAiRegistry {
	return s.AiRegistry
}

func (s *CreateManagedAgentResponseBodyDataTemplate) SetAiRegistry(v *CreateManagedAgentResponseBodyDataTemplateAiRegistry) *CreateManagedAgentResponseBodyDataTemplate {
	s.AiRegistry = v
	return s
}

func (s *CreateManagedAgentResponseBodyDataTemplate) Validate() error {
	if s.AiRegistry != nil {
		if err := s.AiRegistry.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentResponseBodyDataTemplateAiRegistry struct {
	// The name of the template in the AI registry.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-review-template
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The version of the template in the AI registry.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataTemplateAiRegistry) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataTemplateAiRegistry) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataTemplateAiRegistry) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataTemplateAiRegistry) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentResponseBodyDataTemplateAiRegistry) SetName(v string) *CreateManagedAgentResponseBodyDataTemplateAiRegistry {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataTemplateAiRegistry) SetVersion(v string) *CreateManagedAgentResponseBodyDataTemplateAiRegistry {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataTemplateAiRegistry) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentResponseBodyDataTools struct {
	// The name of the tool.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-reviewer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the tool.
	//
	// This parameter is required.
	//
	// example:
	//
	// MCP
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateManagedAgentResponseBodyDataTools) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentResponseBodyDataTools) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentResponseBodyDataTools) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentResponseBodyDataTools) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentResponseBodyDataTools) SetName(v string) *CreateManagedAgentResponseBodyDataTools {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataTools) SetType(v string) *CreateManagedAgentResponseBodyDataTools {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentResponseBodyDataTools) Validate() error {
	return dara.Validate(s)
}
