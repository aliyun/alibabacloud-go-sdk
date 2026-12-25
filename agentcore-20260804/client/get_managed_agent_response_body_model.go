// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetManagedAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetManagedAgentResponseBody
	GetCode() *string
	SetData(v *GetManagedAgentResponseBodyData) *GetManagedAgentResponseBody
	GetData() *GetManagedAgentResponseBodyData
	SetHttpStatusCode(v int32) *GetManagedAgentResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetManagedAgentResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetManagedAgentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetManagedAgentResponseBody
	GetSuccess() *bool
}

type GetManagedAgentResponseBody struct {
	// The business status code. The value is SUCCESS if the request is successful.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The details of the managed Harness agent.
	Data *GetManagedAgentResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code. The value is 200 if the request is successful.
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

func (s GetManagedAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBody) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetManagedAgentResponseBody) GetData() *GetManagedAgentResponseBodyData {
	return s.Data
}

func (s *GetManagedAgentResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetManagedAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetManagedAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetManagedAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetManagedAgentResponseBody) SetCode(v string) *GetManagedAgentResponseBody {
	s.Code = &v
	return s
}

func (s *GetManagedAgentResponseBody) SetData(v *GetManagedAgentResponseBodyData) *GetManagedAgentResponseBody {
	s.Data = v
	return s
}

func (s *GetManagedAgentResponseBody) SetHttpStatusCode(v int32) *GetManagedAgentResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetManagedAgentResponseBody) SetMessage(v string) *GetManagedAgentResponseBody {
	s.Message = &v
	return s
}

func (s *GetManagedAgentResponseBody) SetRequestId(v string) *GetManagedAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetManagedAgentResponseBody) SetSuccess(v bool) *GetManagedAgentResponseBody {
	s.Success = &v
	return s
}

func (s *GetManagedAgentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyData struct {
	// The inbound access method.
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
	// The NAS storage mount configuration. Currently, the AgenticFS type is supported, which is used to mount file directories in access points to agent runtime instances. A maximum of 10 NAS mounts are allowed in total with ossMounts.
	AgenticFsMounts []*GetManagedAgentResponseBodyDataAgenticFsMounts `json:"agenticFsMounts,omitempty" xml:"agenticFsMounts,omitempty" type:"Repeated"`
	// The explicitly configured skills.
	ConfiguredSkills []*GetManagedAgentResponseBodyDataConfiguredSkills `json:"configuredSkills,omitempty" xml:"configuredSkills,omitempty" type:"Repeated"`
	// The accepted target configuration of the managed agent, which does not indicate that the runtime configuration has taken effect. The detail responses of CreateManagedAgent, UpdateManagedAgent, and GetManagedAgent use this field. The configuration in a fixed version represents the configuration snapshot saved for that version. A returned object with enabled:false indicates that the configuration is disabled. A missing entire object indicates that the response does not provide the configuration.
	ContextConfiguration *GetManagedAgentResponseBodyDataContextConfiguration `json:"contextConfiguration,omitempty" xml:"contextConfiguration,omitempty" type:"Struct"`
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
	// Read-only. It is provided only by GetManagedAgent when an effective version exists, corresponding to the configuration snapshot of effectiveSpecVersion. When a new version is being prepared or fails to be released, it remains the original effective configuration. It is not returned before the first time it takes effect, or in the configuration of CreateManagedAgent, UpdateManagedAgent, and fixed versions. Omission does not mean it is disabled, and the client cannot automatically supplement it as enabled:false.
	EffectiveContextConfiguration *GetManagedAgentResponseBodyDataEffectiveContextConfiguration `json:"effectiveContextConfiguration,omitempty" xml:"effectiveContextConfiguration,omitempty" type:"Struct"`
	// The environment configuration information.
	Environment *GetManagedAgentResponseBodyDataEnvironment `json:"environment,omitempty" xml:"environment,omitempty" type:"Struct"`
	// The agent runtime framework.
	Harness *GetManagedAgentResponseBodyDataHarness `json:"harness,omitempty" xml:"harness,omitempty" type:"Struct"`
	// The saved human-in-the-loop (HITL) configuration of the managed agent. The CreateManagedAgent, UpdateManagedAgent, and GetManagedAgent operations return askUser.enabled through this field. A missing object or a null value does not mean it is explicitly disabled. This field does not indicate that the runtime configuration has taken effect.
	//
	// if can be null:
	// true
	Hitl *GetManagedAgentResponseBodyDataHitl `json:"hitl,omitempty" xml:"hitl,omitempty" type:"Struct"`
	// The agent instruction used to guide the behavior of the agent.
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
	// The status of the latest version.
	//
	// example:
	//
	// succeeded
	LatestVersionStatus *string `json:"latestVersionStatus,omitempty" xml:"latestVersionStatus,omitempty"`
	// The saved memory scope configuration (memory.scope) of the managed agent, which is returned by the CreateManagedAgent, UpdateManagedAgent, and GetManagedAgent operations. This field reflects the target configuration saved in the control plane and does not indicate that the runtime configuration has taken effect.
	//
	// if can be null:
	// true
	Memory *GetManagedAgentResponseBodyDataMemory `json:"memory,omitempty" xml:"memory,omitempty" type:"Struct"`
	// The model configuration information.
	Model *GetManagedAgentResponseBodyDataModel `json:"model,omitempty" xml:"model,omitempty" type:"Struct"`
	// The name of the managed Harness agent.
	//
	// example:
	//
	// my-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network configuration information.
	Network *GetManagedAgentResponseBodyDataNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The list of OSS mounts, up to 10 items.
	OssMounts []*GetManagedAgentResponseBodyDataOssMounts `json:"ossMounts,omitempty" xml:"ossMounts,omitempty" type:"Repeated"`
	// The prompt variable declarations.
	PromptVariables []*GetManagedAgentResponseBodyDataPromptVariables `json:"promptVariables,omitempty" xml:"promptVariables,omitempty" type:"Repeated"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The runtime configuration information.
	Runtime *GetManagedAgentResponseBodyDataRuntime `json:"runtime,omitempty" xml:"runtime,omitempty" type:"Struct"`
	// The number of managed Harness Agent instances by sandbox phase. Current keys: PENDING (creating or initializing), RUNNING (running), HIBERNATING (hibernating), HIBERNATED (hibernated), RESUMING (resuming), TERMINATING (terminating), and FAILED (failed during runtime). Only phases that actually occur are returned, and missing keys are treated as 0. This field is a dynamic map and new keys may be added in the future. The frontend can use FAILED > 0 to determine whether abnormal instances exist.
	SandboxPhaseCounts map[string]*int64 `json:"sandboxPhaseCounts,omitempty" xml:"sandboxPhaseCounts,omitempty"`
	// The list of skill configurations.
	Skills []*GetManagedAgentResponseBodyDataSkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The status of the managed Harness agent.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The list of sub-agent configurations.
	SubAgents []*GetManagedAgentResponseBodyDataSubAgents `json:"subAgents,omitempty" xml:"subAgents,omitempty" type:"Repeated"`
	// The template configuration information.
	Template *GetManagedAgentResponseBodyDataTemplate `json:"template,omitempty" xml:"template,omitempty" type:"Struct"`
	// The list of tool configurations.
	Tools []*GetManagedAgentResponseBodyDataTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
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

func (s GetManagedAgentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyData) GetAccessMode() *string {
	return s.AccessMode
}

func (s *GetManagedAgentResponseBodyData) GetAccessScope() *string {
	return s.AccessScope
}

func (s *GetManagedAgentResponseBodyData) GetAgentId() *string {
	return s.AgentId
}

func (s *GetManagedAgentResponseBodyData) GetAgenticFsMounts() []*GetManagedAgentResponseBodyDataAgenticFsMounts {
	return s.AgenticFsMounts
}

func (s *GetManagedAgentResponseBodyData) GetConfiguredSkills() []*GetManagedAgentResponseBodyDataConfiguredSkills {
	return s.ConfiguredSkills
}

func (s *GetManagedAgentResponseBodyData) GetContextConfiguration() *GetManagedAgentResponseBodyDataContextConfiguration {
	return s.ContextConfiguration
}

func (s *GetManagedAgentResponseBodyData) GetCreateMode() *string {
	return s.CreateMode
}

func (s *GetManagedAgentResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetManagedAgentResponseBodyData) GetDeployType() *string {
	return s.DeployType
}

func (s *GetManagedAgentResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetManagedAgentResponseBodyData) GetEffectiveContextConfiguration() *GetManagedAgentResponseBodyDataEffectiveContextConfiguration {
	return s.EffectiveContextConfiguration
}

func (s *GetManagedAgentResponseBodyData) GetEnvironment() *GetManagedAgentResponseBodyDataEnvironment {
	return s.Environment
}

func (s *GetManagedAgentResponseBodyData) GetHarness() *GetManagedAgentResponseBodyDataHarness {
	return s.Harness
}

func (s *GetManagedAgentResponseBodyData) GetHitl() *GetManagedAgentResponseBodyDataHitl {
	return s.Hitl
}

func (s *GetManagedAgentResponseBodyData) GetInstruction() *string {
	return s.Instruction
}

func (s *GetManagedAgentResponseBodyData) GetLatestSpecVersion() *int64 {
	return s.LatestSpecVersion
}

func (s *GetManagedAgentResponseBodyData) GetLatestVersionStatus() *string {
	return s.LatestVersionStatus
}

func (s *GetManagedAgentResponseBodyData) GetMemory() *GetManagedAgentResponseBodyDataMemory {
	return s.Memory
}

func (s *GetManagedAgentResponseBodyData) GetModel() *GetManagedAgentResponseBodyDataModel {
	return s.Model
}

func (s *GetManagedAgentResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyData) GetNetwork() *GetManagedAgentResponseBodyDataNetwork {
	return s.Network
}

func (s *GetManagedAgentResponseBodyData) GetOssMounts() []*GetManagedAgentResponseBodyDataOssMounts {
	return s.OssMounts
}

func (s *GetManagedAgentResponseBodyData) GetPromptVariables() []*GetManagedAgentResponseBodyDataPromptVariables {
	return s.PromptVariables
}

func (s *GetManagedAgentResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetManagedAgentResponseBodyData) GetRuntime() *GetManagedAgentResponseBodyDataRuntime {
	return s.Runtime
}

func (s *GetManagedAgentResponseBodyData) GetSandboxPhaseCounts() map[string]*int64 {
	return s.SandboxPhaseCounts
}

func (s *GetManagedAgentResponseBodyData) GetSkills() []*GetManagedAgentResponseBodyDataSkills {
	return s.Skills
}

func (s *GetManagedAgentResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetManagedAgentResponseBodyData) GetSubAgents() []*GetManagedAgentResponseBodyDataSubAgents {
	return s.SubAgents
}

func (s *GetManagedAgentResponseBodyData) GetTemplate() *GetManagedAgentResponseBodyDataTemplate {
	return s.Template
}

func (s *GetManagedAgentResponseBodyData) GetTools() []*GetManagedAgentResponseBodyDataTools {
	return s.Tools
}

func (s *GetManagedAgentResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetManagedAgentResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetManagedAgentResponseBodyData) SetAccessMode(v string) *GetManagedAgentResponseBodyData {
	s.AccessMode = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetAccessScope(v string) *GetManagedAgentResponseBodyData {
	s.AccessScope = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetAgentId(v string) *GetManagedAgentResponseBodyData {
	s.AgentId = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetAgenticFsMounts(v []*GetManagedAgentResponseBodyDataAgenticFsMounts) *GetManagedAgentResponseBodyData {
	s.AgenticFsMounts = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetConfiguredSkills(v []*GetManagedAgentResponseBodyDataConfiguredSkills) *GetManagedAgentResponseBodyData {
	s.ConfiguredSkills = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetContextConfiguration(v *GetManagedAgentResponseBodyDataContextConfiguration) *GetManagedAgentResponseBodyData {
	s.ContextConfiguration = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetCreateMode(v string) *GetManagedAgentResponseBodyData {
	s.CreateMode = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetCreatedAt(v string) *GetManagedAgentResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetDeployType(v string) *GetManagedAgentResponseBodyData {
	s.DeployType = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetDescription(v string) *GetManagedAgentResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetEffectiveContextConfiguration(v *GetManagedAgentResponseBodyDataEffectiveContextConfiguration) *GetManagedAgentResponseBodyData {
	s.EffectiveContextConfiguration = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetEnvironment(v *GetManagedAgentResponseBodyDataEnvironment) *GetManagedAgentResponseBodyData {
	s.Environment = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetHarness(v *GetManagedAgentResponseBodyDataHarness) *GetManagedAgentResponseBodyData {
	s.Harness = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetHitl(v *GetManagedAgentResponseBodyDataHitl) *GetManagedAgentResponseBodyData {
	s.Hitl = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetInstruction(v string) *GetManagedAgentResponseBodyData {
	s.Instruction = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetLatestSpecVersion(v int64) *GetManagedAgentResponseBodyData {
	s.LatestSpecVersion = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetLatestVersionStatus(v string) *GetManagedAgentResponseBodyData {
	s.LatestVersionStatus = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetMemory(v *GetManagedAgentResponseBodyDataMemory) *GetManagedAgentResponseBodyData {
	s.Memory = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetModel(v *GetManagedAgentResponseBodyDataModel) *GetManagedAgentResponseBodyData {
	s.Model = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetName(v string) *GetManagedAgentResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetNetwork(v *GetManagedAgentResponseBodyDataNetwork) *GetManagedAgentResponseBodyData {
	s.Network = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetOssMounts(v []*GetManagedAgentResponseBodyDataOssMounts) *GetManagedAgentResponseBodyData {
	s.OssMounts = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetPromptVariables(v []*GetManagedAgentResponseBodyDataPromptVariables) *GetManagedAgentResponseBodyData {
	s.PromptVariables = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetRegionId(v string) *GetManagedAgentResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetRuntime(v *GetManagedAgentResponseBodyDataRuntime) *GetManagedAgentResponseBodyData {
	s.Runtime = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetSandboxPhaseCounts(v map[string]*int64) *GetManagedAgentResponseBodyData {
	s.SandboxPhaseCounts = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetSkills(v []*GetManagedAgentResponseBodyDataSkills) *GetManagedAgentResponseBodyData {
	s.Skills = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetStatus(v string) *GetManagedAgentResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetSubAgents(v []*GetManagedAgentResponseBodyDataSubAgents) *GetManagedAgentResponseBodyData {
	s.SubAgents = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetTemplate(v *GetManagedAgentResponseBodyDataTemplate) *GetManagedAgentResponseBodyData {
	s.Template = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetTools(v []*GetManagedAgentResponseBodyDataTools) *GetManagedAgentResponseBodyData {
	s.Tools = v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetUpdatedAt(v string) *GetManagedAgentResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) SetWorkspaceId(v string) *GetManagedAgentResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetManagedAgentResponseBodyData) Validate() error {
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

type GetManagedAgentResponseBodyDataAgenticFsMounts struct {
	// The ID of the NAS access point. This parameter is optional and must be provided in pairs with fileSystemId. It must correspond to the server and is used for editing echo and RAM authorization.
	//
	// example:
	//
	// ap-0123456789abcdef0
	AccessPointId *string `json:"accessPointId,omitempty" xml:"accessPointId,omitempty"`
	// The ID of the NAS file system. This parameter is optional and must be provided in pairs with accessPointId. It must correspond to the server and is used for editing echo and RAM authorization.
	//
	// example:
	//
	// 0123456789
	FileSystemId *string `json:"fileSystemId,omitempty" xml:"fileSystemId,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or form parent-child overwrites, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/agenticfs/data
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The existing non-empty relative directory under the access point. This parameter is required and verified by the backend for each mount item. The root directory, absolute paths, or parent directory segments are not allowed.
	//
	// example:
	//
	// workspace/data
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether the mount is read-only. If omitted, the default value is false. This is not the read-only policy of the RAM role.
	//
	// example:
	//
	// false
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
	// The domain name of the access point. This parameter is required and verified by the backend for each mount item. It does not contain the protocol, port, or path, and takes the DomainName from the NAS ListAccessPoints response.
	//
	// example:
	//
	// ap-0123456789abcdef0.0123456789-vlm36.cn-hangzhou.nas.aliyuncs.com
	Server *string `json:"server,omitempty" xml:"server,omitempty"`
}

func (s GetManagedAgentResponseBodyDataAgenticFsMounts) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataAgenticFsMounts) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) GetPath() *string {
	return s.Path
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) GetServer() *string {
	return s.Server
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) SetAccessPointId(v string) *GetManagedAgentResponseBodyDataAgenticFsMounts {
	s.AccessPointId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) SetFileSystemId(v string) *GetManagedAgentResponseBodyDataAgenticFsMounts {
	s.FileSystemId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) SetMountPath(v string) *GetManagedAgentResponseBodyDataAgenticFsMounts {
	s.MountPath = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) SetPath(v string) *GetManagedAgentResponseBodyDataAgenticFsMounts {
	s.Path = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) SetReadOnly(v bool) *GetManagedAgentResponseBodyDataAgenticFsMounts {
	s.ReadOnly = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) SetServer(v string) *GetManagedAgentResponseBodyDataAgenticFsMounts {
	s.Server = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataAgenticFsMounts) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataConfiguredSkills struct {
	// The name of the skill in Workspace AI Registry.
	//
	// This parameter is required.
	//
	// example:
	//
	// web-search
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The source type of the skill. Valid values: REFERENCE (references an AI Registry asset) and STATIC (statically provided with the deployment artifact).
	//
	// example:
	//
	// REFERENCE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The legacy compatibility field. New requests use sourceType and versionSelector.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version selector for the skill reference. Supports LABEL for tags and VERSION for specific versions. If omitted, LABEL/latest is used. Selectors are not provided for STATIC sources.
	VersionSelector *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector `json:"versionSelector,omitempty" xml:"versionSelector,omitempty" type:"Struct"`
}

func (s GetManagedAgentResponseBodyDataConfiguredSkills) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataConfiguredSkills) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) GetSourceType() *string {
	return s.SourceType
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) GetVersion() *string {
	return s.Version
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) GetVersionSelector() *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector {
	return s.VersionSelector
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) SetName(v string) *GetManagedAgentResponseBodyDataConfiguredSkills {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) SetSourceType(v string) *GetManagedAgentResponseBodyDataConfiguredSkills {
	s.SourceType = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) SetVersion(v string) *GetManagedAgentResponseBodyDataConfiguredSkills {
	s.Version = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) SetVersionSelector(v *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) *GetManagedAgentResponseBodyDataConfiguredSkills {
	s.VersionSelector = v
	return s
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkills) Validate() error {
	if s.VersionSelector != nil {
		if err := s.VersionSelector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector struct {
	// The type of the version selector. Valid values: LABEL (selects by tag) and VERSION (selects by specific version).
	//
	// example:
	//
	// LABEL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The value of the selector. For LABEL, it is the tag name (such as latest). For VERSION, it is the specific version number.
	//
	// example:
	//
	// latest
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) GetType() *string {
	return s.Type
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) GetValue() *string {
	return s.Value
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) SetType(v string) *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector {
	s.Type = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) SetValue(v string) *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector {
	s.Value = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataConfiguredSkillsVersionSelector) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataContextConfiguration struct {
	// Read-only resource references. This field may be omitted when no selection is made. A disabled configuration can still retain a non-empty selection. You cannot determine whether it is enabled solely based on whether the array is empty.
	Bindings []*GetManagedAgentResponseBodyDataContextConfigurationBindings `json:"bindings,omitempty" xml:"bindings,omitempty" type:"Repeated"`
	// Read-only. When the configuration object is returned, it indicates the enabling status of the configuration. A value of false indicates that the configuration is disabled. A missing entire configuration object indicates that the response does not provide the configuration and cannot be treated as false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetManagedAgentResponseBodyDataContextConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataContextConfiguration) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataContextConfiguration) GetBindings() []*GetManagedAgentResponseBodyDataContextConfigurationBindings {
	return s.Bindings
}

func (s *GetManagedAgentResponseBodyDataContextConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedAgentResponseBodyDataContextConfiguration) SetBindings(v []*GetManagedAgentResponseBodyDataContextConfigurationBindings) *GetManagedAgentResponseBodyDataContextConfiguration {
	s.Bindings = v
	return s
}

func (s *GetManagedAgentResponseBodyDataContextConfiguration) SetEnabled(v bool) *GetManagedAgentResponseBodyDataContextConfiguration {
	s.Enabled = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataContextConfiguration) Validate() error {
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

type GetManagedAgentResponseBodyDataContextConfigurationBindings struct {
	// The ID of the context resource in the current workspace.
	//
	// example:
	//
	// kb-example
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// Read-only string. The currently known types are KNOWLEDGE_BASE (knowledge base) and DATA_CONNECTOR (data connector). The response may be extended with new types. The client should retain unknown values and should not fail to parse the entire response due to unknown types. New request types are subject to the actual support scope of the server.
	//
	// example:
	//
	// KNOWLEDGE_BASE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetManagedAgentResponseBodyDataContextConfigurationBindings) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataContextConfigurationBindings) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataContextConfigurationBindings) GetResourceId() *string {
	return s.ResourceId
}

func (s *GetManagedAgentResponseBodyDataContextConfigurationBindings) GetType() *string {
	return s.Type
}

func (s *GetManagedAgentResponseBodyDataContextConfigurationBindings) SetResourceId(v string) *GetManagedAgentResponseBodyDataContextConfigurationBindings {
	s.ResourceId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataContextConfigurationBindings) SetType(v string) *GetManagedAgentResponseBodyDataContextConfigurationBindings {
	s.Type = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataContextConfigurationBindings) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataEffectiveContextConfiguration struct {
	// Read-only resource references. This field may be omitted when no selection is made. A disabled configuration can still retain a non-empty selection. You cannot determine whether it is enabled solely based on whether the array is empty.
	Bindings []*GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings `json:"bindings,omitempty" xml:"bindings,omitempty" type:"Repeated"`
	// Read-only. When the configuration object is returned, it indicates the enabling status of the configuration. A value of false indicates that the configuration is disabled. A missing entire configuration object indicates that the response does not provide the configuration and cannot be treated as false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetManagedAgentResponseBodyDataEffectiveContextConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataEffectiveContextConfiguration) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfiguration) GetBindings() []*GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings {
	return s.Bindings
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfiguration) SetBindings(v []*GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) *GetManagedAgentResponseBodyDataEffectiveContextConfiguration {
	s.Bindings = v
	return s
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfiguration) SetEnabled(v bool) *GetManagedAgentResponseBodyDataEffectiveContextConfiguration {
	s.Enabled = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfiguration) Validate() error {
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

type GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings struct {
	// The ID of the context resource in the current workspace.
	//
	// example:
	//
	// kb-example
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// Read-only string. The currently known types are KNOWLEDGE_BASE (knowledge base) and DATA_CONNECTOR (data connector). The response may be extended with new types. The client should retain unknown values and should not fail to parse the entire response due to unknown types. New request types are subject to the actual support scope of the server.
	//
	// example:
	//
	// KNOWLEDGE_BASE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) GetResourceId() *string {
	return s.ResourceId
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) GetType() *string {
	return s.Type
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) SetResourceId(v string) *GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings {
	s.ResourceId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) SetType(v string) *GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings {
	s.Type = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataEffectiveContextConfigurationBindings) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataEnvironment struct {
	// The list of credential references.
	CredentialReferences []*GetManagedAgentResponseBodyDataEnvironmentCredentialReferences `json:"credentialReferences,omitempty" xml:"credentialReferences,omitempty" type:"Repeated"`
	// The list of environment variables.
	Variables []*GetManagedAgentResponseBodyDataEnvironmentVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Repeated"`
}

func (s GetManagedAgentResponseBodyDataEnvironment) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataEnvironment) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataEnvironment) GetCredentialReferences() []*GetManagedAgentResponseBodyDataEnvironmentCredentialReferences {
	return s.CredentialReferences
}

func (s *GetManagedAgentResponseBodyDataEnvironment) GetVariables() []*GetManagedAgentResponseBodyDataEnvironmentVariables {
	return s.Variables
}

func (s *GetManagedAgentResponseBodyDataEnvironment) SetCredentialReferences(v []*GetManagedAgentResponseBodyDataEnvironmentCredentialReferences) *GetManagedAgentResponseBodyDataEnvironment {
	s.CredentialReferences = v
	return s
}

func (s *GetManagedAgentResponseBodyDataEnvironment) SetVariables(v []*GetManagedAgentResponseBodyDataEnvironmentVariables) *GetManagedAgentResponseBodyDataEnvironment {
	s.Variables = v
	return s
}

func (s *GetManagedAgentResponseBodyDataEnvironment) Validate() error {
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

type GetManagedAgentResponseBodyDataEnvironmentCredentialReferences struct {
	// The credential ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cred-1
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
}

func (s GetManagedAgentResponseBodyDataEnvironmentCredentialReferences) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataEnvironmentCredentialReferences) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataEnvironmentCredentialReferences) GetCredentialId() *string {
	return s.CredentialId
}

func (s *GetManagedAgentResponseBodyDataEnvironmentCredentialReferences) SetCredentialId(v string) *GetManagedAgentResponseBodyDataEnvironmentCredentialReferences {
	s.CredentialId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataEnvironmentCredentialReferences) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataEnvironmentVariables struct {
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

func (s GetManagedAgentResponseBodyDataEnvironmentVariables) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataEnvironmentVariables) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataEnvironmentVariables) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataEnvironmentVariables) GetValue() *string {
	return s.Value
}

func (s *GetManagedAgentResponseBodyDataEnvironmentVariables) SetName(v string) *GetManagedAgentResponseBodyDataEnvironmentVariables {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataEnvironmentVariables) SetValue(v string) *GetManagedAgentResponseBodyDataEnvironmentVariables {
	s.Value = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataEnvironmentVariables) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataHarness struct {
	// The runtime framework configuration.
	Configuration *GetManagedAgentResponseBodyDataHarnessConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The total number of instances that are not aligned with the tag of the pool target image.
	//
	// example:
	//
	// 2
	OutdatedInstanceCount *int64 `json:"outdatedInstanceCount,omitempty" xml:"outdatedInstanceCount,omitempty"`
	// The type of the runtime framework.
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

func (s GetManagedAgentResponseBodyDataHarness) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataHarness) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataHarness) GetConfiguration() *GetManagedAgentResponseBodyDataHarnessConfiguration {
	return s.Configuration
}

func (s *GetManagedAgentResponseBodyDataHarness) GetOutdatedInstanceCount() *int64 {
	return s.OutdatedInstanceCount
}

func (s *GetManagedAgentResponseBodyDataHarness) GetType() *string {
	return s.Type
}

func (s *GetManagedAgentResponseBodyDataHarness) GetVersion() *string {
	return s.Version
}

func (s *GetManagedAgentResponseBodyDataHarness) SetConfiguration(v *GetManagedAgentResponseBodyDataHarnessConfiguration) *GetManagedAgentResponseBodyDataHarness {
	s.Configuration = v
	return s
}

func (s *GetManagedAgentResponseBodyDataHarness) SetOutdatedInstanceCount(v int64) *GetManagedAgentResponseBodyDataHarness {
	s.OutdatedInstanceCount = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataHarness) SetType(v string) *GetManagedAgentResponseBodyDataHarness {
	s.Type = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataHarness) SetVersion(v string) *GetManagedAgentResponseBodyDataHarness {
	s.Version = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataHarness) Validate() error {
	if s.Configuration != nil {
		if err := s.Configuration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataHarnessConfiguration struct {
	// The record ID of the connector account key bound to qodercli, not the original service account key.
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

func (s GetManagedAgentResponseBodyDataHarnessConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataHarnessConfiguration) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataHarnessConfiguration) GetConnectorServiceAccountKey() *string {
	return s.ConnectorServiceAccountKey
}

func (s *GetManagedAgentResponseBodyDataHarnessConfiguration) GetConnectorServiceAccountName() *string {
	return s.ConnectorServiceAccountName
}

func (s *GetManagedAgentResponseBodyDataHarnessConfiguration) SetConnectorServiceAccountKey(v string) *GetManagedAgentResponseBodyDataHarnessConfiguration {
	s.ConnectorServiceAccountKey = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataHarnessConfiguration) SetConnectorServiceAccountName(v string) *GetManagedAgentResponseBodyDataHarnessConfiguration {
	s.ConnectorServiceAccountName = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataHarnessConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataHitl struct {
	// The optional Agent questioning configuration. An empty object or null is allowed. The default value of enabled is not automatically populated.
	//
	// if can be null:
	// true
	AskUser *GetManagedAgentResponseBodyDataHitlAskUser `json:"askUser,omitempty" xml:"askUser,omitempty" type:"Struct"`
}

func (s GetManagedAgentResponseBodyDataHitl) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataHitl) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataHitl) GetAskUser() *GetManagedAgentResponseBodyDataHitlAskUser {
	return s.AskUser
}

func (s *GetManagedAgentResponseBodyDataHitl) SetAskUser(v *GetManagedAgentResponseBodyDataHitlAskUser) *GetManagedAgentResponseBodyDataHitl {
	s.AskUser = v
	return s
}

func (s *GetManagedAgentResponseBodyDataHitl) Validate() error {
	if s.AskUser != nil {
		if err := s.AskUser.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataHitlAskUser struct {
	// Specifies whether to allow the agent to confirm details or collect required information through a form when executing a task. A value of true indicates that the feature is enabled. A value of false indicates that the feature is explicitly disabled. If this parameter is omitted or set to null, it means unspecified and cannot be automatically converted to false.
	//
	// if can be null:
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetManagedAgentResponseBodyDataHitlAskUser) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataHitlAskUser) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataHitlAskUser) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedAgentResponseBodyDataHitlAskUser) SetEnabled(v bool) *GetManagedAgentResponseBodyDataHitlAskUser {
	s.Enabled = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataHitlAskUser) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataMemory struct {
	// The memory scope configuration of the managed agent, which is projected to spec.memory.scope in agent.yaml.
	//
	// if can be null:
	// true
	Scope *GetManagedAgentResponseBodyDataMemoryScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
}

func (s GetManagedAgentResponseBodyDataMemory) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataMemory) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataMemory) GetScope() *GetManagedAgentResponseBodyDataMemoryScope {
	return s.Scope
}

func (s *GetManagedAgentResponseBodyDataMemory) SetScope(v *GetManagedAgentResponseBodyDataMemoryScope) *GetManagedAgentResponseBodyDataMemory {
	s.Scope = v
	return s
}

func (s *GetManagedAgentResponseBodyDataMemory) Validate() error {
	if s.Scope != nil {
		if err := s.Scope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataMemoryScope struct {
	// This parameter is valid only when mode is set to custom_mapping. It is prohibited to pass this parameter in other modes, including custom. It extracts agentId, userId, and teamId from the request body by using a single-value JSONPath. sessionId is a reserved field that is not consumed by the current runtime and is automatically managed by the system. If this parameter is omitted, set to null, or set to {}, it is processed according to the none default mode.
	//
	// if can be null:
	// true
	Mapping *GetManagedAgentResponseBodyDataMemoryScopeMapping `json:"mapping,omitempty" xml:"mapping,omitempty" type:"Struct"`
	// The memory scope policy mode. Valid values:
	//
	// - none: the default mode.
	//
	// - agent_identity: user authentication.
	//
	// - appflow: IM integration.
	//
	// - custom: explicit parameter passing.
	//
	// - custom_mapping: parameter specification.
	//
	// example:
	//
	// custom
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s GetManagedAgentResponseBodyDataMemoryScope) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataMemoryScope) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataMemoryScope) GetMapping() *GetManagedAgentResponseBodyDataMemoryScopeMapping {
	return s.Mapping
}

func (s *GetManagedAgentResponseBodyDataMemoryScope) GetMode() *string {
	return s.Mode
}

func (s *GetManagedAgentResponseBodyDataMemoryScope) SetMapping(v *GetManagedAgentResponseBodyDataMemoryScopeMapping) *GetManagedAgentResponseBodyDataMemoryScope {
	s.Mapping = v
	return s
}

func (s *GetManagedAgentResponseBodyDataMemoryScope) SetMode(v string) *GetManagedAgentResponseBodyDataMemoryScope {
	s.Mode = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataMemoryScope) Validate() error {
	if s.Mapping != nil {
		if err := s.Mapping.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataMemoryScopeMapping struct {
	// The optional single-value JSONPath that starts with $ and is up to 256 bytes in length. It is used to extract the memory-isolated agentId from the request body. If it is not configured or not matched, it is omitted.
	//
	// example:
	//
	// $.forwardedProps.customer.agentId
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The reserved field that is not consumed by the current runtime. The sessionId is automatically managed by the system. It is an optional single-value JSONPath that starts with $ and is up to 256 bytes in length. The control plane verifies the format, retains the storage and return, and does not project it to the runtime configuration.
	//
	// example:
	//
	// $.threadId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The optional single-value JSONPath that starts with $ and is up to 256 bytes in length. It is used to extract the memory-isolated teamId from the request body. If it is not configured or not matched, it is omitted.
	//
	// example:
	//
	// $.forwardedProps.customer.teamId
	TeamId *string `json:"teamId,omitempty" xml:"teamId,omitempty"`
	// The optional single-value JSONPath that starts with $ and is up to 256 bytes in length. It is used to extract the memory-isolated userId from the request body. If it is not configured or not matched, it is omitted.
	//
	// example:
	//
	// $.forwardedProps.customer.uid
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetManagedAgentResponseBodyDataMemoryScopeMapping) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataMemoryScopeMapping) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) GetAgentId() *string {
	return s.AgentId
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) GetSessionId() *string {
	return s.SessionId
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) GetTeamId() *string {
	return s.TeamId
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) GetUserId() *string {
	return s.UserId
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) SetAgentId(v string) *GetManagedAgentResponseBodyDataMemoryScopeMapping {
	s.AgentId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) SetSessionId(v string) *GetManagedAgentResponseBodyDataMemoryScopeMapping {
	s.SessionId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) SetTeamId(v string) *GetManagedAgentResponseBodyDataMemoryScopeMapping {
	s.TeamId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) SetUserId(v string) *GetManagedAgentResponseBodyDataMemoryScopeMapping {
	s.UserId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataMemoryScopeMapping) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataModel struct {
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
	// The model token quota configuration and usage status for the current cycle. This field is empty if no quota is configured.
	Quota *GetManagedAgentResponseBodyDataModelQuota `json:"quota,omitempty" xml:"quota,omitempty" type:"Struct"`
	// The thinking level. Valid values: off, low, medium, high, xhigh, and max. If not set, the default thinking level (default) is used. In the response, this field may be missing, null, or an empty string, all of which indicate default. The specific effect depends on the support of the selected Harness and model.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// high
	ThinkingLevel *string `json:"thinkingLevel,omitempty" xml:"thinkingLevel,omitempty"`
}

func (s GetManagedAgentResponseBodyDataModel) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataModel) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataModel) GetModelConnectionId() *string {
	return s.ModelConnectionId
}

func (s *GetManagedAgentResponseBodyDataModel) GetModelName() *string {
	return s.ModelName
}

func (s *GetManagedAgentResponseBodyDataModel) GetQuota() *GetManagedAgentResponseBodyDataModelQuota {
	return s.Quota
}

func (s *GetManagedAgentResponseBodyDataModel) GetThinkingLevel() *string {
	return s.ThinkingLevel
}

func (s *GetManagedAgentResponseBodyDataModel) SetModelConnectionId(v string) *GetManagedAgentResponseBodyDataModel {
	s.ModelConnectionId = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModel) SetModelName(v string) *GetManagedAgentResponseBodyDataModel {
	s.ModelName = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModel) SetQuota(v *GetManagedAgentResponseBodyDataModelQuota) *GetManagedAgentResponseBodyDataModel {
	s.Quota = v
	return s
}

func (s *GetManagedAgentResponseBodyDataModel) SetThinkingLevel(v string) *GetManagedAgentResponseBodyDataModel {
	s.ThinkingLevel = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModel) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataModelQuota struct {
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
	// Specifies whether the quota is exceeded in the current cycle. This field is read-only and returned by the backend.
	//
	// example:
	//
	// false
	OverLimit *bool `json:"overLimit,omitempty" xml:"overLimit,omitempty"`
	// The quota statistical period. A value of day indicates daily, and month indicates monthly.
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
	// The maximum number of tokens allowed to be consumed in a single cycle.
	//
	// example:
	//
	// 1000000
	UsageLimit *int64 `json:"usageLimit,omitempty" xml:"usageLimit,omitempty"`
	// The number of tokens consumed in the current cycle. This field is read-only and returned by the backend.
	//
	// example:
	//
	// 12345
	UsedAmount *int64 `json:"usedAmount,omitempty" xml:"usedAmount,omitempty"`
}

func (s GetManagedAgentResponseBodyDataModelQuota) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataModelQuota) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataModelQuota) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedAgentResponseBodyDataModelQuota) GetLimitType() *string {
	return s.LimitType
}

func (s *GetManagedAgentResponseBodyDataModelQuota) GetOverLimit() *bool {
	return s.OverLimit
}

func (s *GetManagedAgentResponseBodyDataModelQuota) GetPeriodType() *string {
	return s.PeriodType
}

func (s *GetManagedAgentResponseBodyDataModelQuota) GetRuleStatus() *string {
	return s.RuleStatus
}

func (s *GetManagedAgentResponseBodyDataModelQuota) GetUsageLimit() *int64 {
	return s.UsageLimit
}

func (s *GetManagedAgentResponseBodyDataModelQuota) GetUsedAmount() *int64 {
	return s.UsedAmount
}

func (s *GetManagedAgentResponseBodyDataModelQuota) SetEnabled(v bool) *GetManagedAgentResponseBodyDataModelQuota {
	s.Enabled = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModelQuota) SetLimitType(v string) *GetManagedAgentResponseBodyDataModelQuota {
	s.LimitType = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModelQuota) SetOverLimit(v bool) *GetManagedAgentResponseBodyDataModelQuota {
	s.OverLimit = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModelQuota) SetPeriodType(v string) *GetManagedAgentResponseBodyDataModelQuota {
	s.PeriodType = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModelQuota) SetRuleStatus(v string) *GetManagedAgentResponseBodyDataModelQuota {
	s.RuleStatus = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModelQuota) SetUsageLimit(v int64) *GetManagedAgentResponseBodyDataModelQuota {
	s.UsageLimit = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModelQuota) SetUsedAmount(v int64) *GetManagedAgentResponseBodyDataModelQuota {
	s.UsedAmount = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataModelQuota) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataNetwork struct {
	// The public network access configuration.
	AccessInternet *GetManagedAgentResponseBodyDataNetworkAccessInternet `json:"accessInternet,omitempty" xml:"accessInternet,omitempty" type:"Struct"`
	// The VPC access configuration.
	AccessVpc *GetManagedAgentResponseBodyDataNetworkAccessVpc `json:"accessVpc,omitempty" xml:"accessVpc,omitempty" type:"Struct"`
}

func (s GetManagedAgentResponseBodyDataNetwork) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataNetwork) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataNetwork) GetAccessInternet() *GetManagedAgentResponseBodyDataNetworkAccessInternet {
	return s.AccessInternet
}

func (s *GetManagedAgentResponseBodyDataNetwork) GetAccessVpc() *GetManagedAgentResponseBodyDataNetworkAccessVpc {
	return s.AccessVpc
}

func (s *GetManagedAgentResponseBodyDataNetwork) SetAccessInternet(v *GetManagedAgentResponseBodyDataNetworkAccessInternet) *GetManagedAgentResponseBodyDataNetwork {
	s.AccessInternet = v
	return s
}

func (s *GetManagedAgentResponseBodyDataNetwork) SetAccessVpc(v *GetManagedAgentResponseBodyDataNetworkAccessVpc) *GetManagedAgentResponseBodyDataNetwork {
	s.AccessVpc = v
	return s
}

func (s *GetManagedAgentResponseBodyDataNetwork) Validate() error {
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

type GetManagedAgentResponseBodyDataNetworkAccessInternet struct {
	// Specifies whether Internet access is allowed.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetManagedAgentResponseBodyDataNetworkAccessInternet) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataNetworkAccessInternet) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataNetworkAccessInternet) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedAgentResponseBodyDataNetworkAccessInternet) SetEnabled(v bool) *GetManagedAgentResponseBodyDataNetworkAccessInternet {
	s.Enabled = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataNetworkAccessInternet) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataNetworkAccessVpc struct {
	// Specifies whether VPC access is allowed.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetManagedAgentResponseBodyDataNetworkAccessVpc) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataNetworkAccessVpc) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataNetworkAccessVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedAgentResponseBodyDataNetworkAccessVpc) SetEnabled(v bool) *GetManagedAgentResponseBodyDataNetworkAccessVpc {
	s.Enabled = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataNetworkAccessVpc) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataOssMounts struct {
	// The name of the OSS bucket. This is required for each mount item and validated by the backend.
	//
	// example:
	//
	// bucket-001
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or form parent-child overwrites, and must avoid platform-reserved directories.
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
	// Specifies whether the mount is read-only. If not specified, the default value is false.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s GetManagedAgentResponseBodyDataOssMounts) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataOssMounts) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataOssMounts) GetBucketName() *string {
	return s.BucketName
}

func (s *GetManagedAgentResponseBodyDataOssMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *GetManagedAgentResponseBodyDataOssMounts) GetPath() *string {
	return s.Path
}

func (s *GetManagedAgentResponseBodyDataOssMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *GetManagedAgentResponseBodyDataOssMounts) SetBucketName(v string) *GetManagedAgentResponseBodyDataOssMounts {
	s.BucketName = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataOssMounts) SetMountPath(v string) *GetManagedAgentResponseBodyDataOssMounts {
	s.MountPath = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataOssMounts) SetPath(v string) *GetManagedAgentResponseBodyDataOssMounts {
	s.Path = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataOssMounts) SetReadOnly(v bool) *GetManagedAgentResponseBodyDataOssMounts {
	s.ReadOnly = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataOssMounts) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataPromptVariables struct {
	// The default value.
	//
	// example:
	//
	// default
	DefaultValue *string `json:"defaultValue,omitempty" xml:"defaultValue,omitempty"`
	// The variable description.
	//
	// example:
	//
	// desc
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The variable name.
	//
	// example:
	//
	// brand
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetManagedAgentResponseBodyDataPromptVariables) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataPromptVariables) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataPromptVariables) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *GetManagedAgentResponseBodyDataPromptVariables) GetDescription() *string {
	return s.Description
}

func (s *GetManagedAgentResponseBodyDataPromptVariables) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataPromptVariables) SetDefaultValue(v string) *GetManagedAgentResponseBodyDataPromptVariables {
	s.DefaultValue = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataPromptVariables) SetDescription(v string) *GetManagedAgentResponseBodyDataPromptVariables {
	s.Description = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataPromptVariables) SetName(v string) *GetManagedAgentResponseBodyDataPromptVariables {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataPromptVariables) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataRuntime struct {
	// The compute configuration.
	//
	// This parameter is required.
	Compute *GetManagedAgentResponseBodyDataRuntimeCompute `json:"compute,omitempty" xml:"compute,omitempty" type:"Struct"`
	// The sandbox auto-scaling and session configuration.
	Hpa *GetManagedAgentResponseBodyDataRuntimeHpa `json:"hpa,omitempty" xml:"hpa,omitempty" type:"Struct"`
	// The session policy configuration.
	//
	// This parameter is required.
	SessionPolicy *GetManagedAgentResponseBodyDataRuntimeSessionPolicy `json:"sessionPolicy,omitempty" xml:"sessionPolicy,omitempty" type:"Struct"`
}

func (s GetManagedAgentResponseBodyDataRuntime) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataRuntime) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataRuntime) GetCompute() *GetManagedAgentResponseBodyDataRuntimeCompute {
	return s.Compute
}

func (s *GetManagedAgentResponseBodyDataRuntime) GetHpa() *GetManagedAgentResponseBodyDataRuntimeHpa {
	return s.Hpa
}

func (s *GetManagedAgentResponseBodyDataRuntime) GetSessionPolicy() *GetManagedAgentResponseBodyDataRuntimeSessionPolicy {
	return s.SessionPolicy
}

func (s *GetManagedAgentResponseBodyDataRuntime) SetCompute(v *GetManagedAgentResponseBodyDataRuntimeCompute) *GetManagedAgentResponseBodyDataRuntime {
	s.Compute = v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntime) SetHpa(v *GetManagedAgentResponseBodyDataRuntimeHpa) *GetManagedAgentResponseBodyDataRuntime {
	s.Hpa = v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntime) SetSessionPolicy(v *GetManagedAgentResponseBodyDataRuntimeSessionPolicy) *GetManagedAgentResponseBodyDataRuntime {
	s.SessionPolicy = v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntime) Validate() error {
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

type GetManagedAgentResponseBodyDataRuntimeCompute struct {
	// The compute class.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	ComputeClass *string `json:"computeClass,omitempty" xml:"computeClass,omitempty"`
}

func (s GetManagedAgentResponseBodyDataRuntimeCompute) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataRuntimeCompute) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataRuntimeCompute) GetComputeClass() *string {
	return s.ComputeClass
}

func (s *GetManagedAgentResponseBodyDataRuntimeCompute) SetComputeClass(v string) *GetManagedAgentResponseBodyDataRuntimeCompute {
	s.ComputeClass = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeCompute) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataRuntimeHpa struct {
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

func (s GetManagedAgentResponseBodyDataRuntimeHpa) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataRuntimeHpa) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) GetMaxConcurrentSessionsPerSandbox() *int32 {
	return s.MaxConcurrentSessionsPerSandbox
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) GetSessionTtlSeconds() *int32 {
	return s.SessionTtlSeconds
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) SetEnabled(v bool) *GetManagedAgentResponseBodyDataRuntimeHpa {
	s.Enabled = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) SetMaxConcurrentSessionsPerSandbox(v int32) *GetManagedAgentResponseBodyDataRuntimeHpa {
	s.MaxConcurrentSessionsPerSandbox = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) SetMaxSandboxCount(v int32) *GetManagedAgentResponseBodyDataRuntimeHpa {
	s.MaxSandboxCount = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) SetMinSandboxCount(v int32) *GetManagedAgentResponseBodyDataRuntimeHpa {
	s.MinSandboxCount = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) SetSessionTtlSeconds(v int32) *GetManagedAgentResponseBodyDataRuntimeHpa {
	s.SessionTtlSeconds = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeHpa) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataRuntimeSessionPolicy struct {
	// The name of the HTTP header used for session affinity. This takes effect when sessionPolicy.type is set to ISOLATED_HEADER_FIELD.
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

func (s GetManagedAgentResponseBodyDataRuntimeSessionPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataRuntimeSessionPolicy) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataRuntimeSessionPolicy) GetHeaderName() *string {
	return s.HeaderName
}

func (s *GetManagedAgentResponseBodyDataRuntimeSessionPolicy) GetType() *string {
	return s.Type
}

func (s *GetManagedAgentResponseBodyDataRuntimeSessionPolicy) SetHeaderName(v string) *GetManagedAgentResponseBodyDataRuntimeSessionPolicy {
	s.HeaderName = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeSessionPolicy) SetType(v string) *GetManagedAgentResponseBodyDataRuntimeSessionPolicy {
	s.Type = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataRuntimeSessionPolicy) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataSkills struct {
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
	// The source type of the skill. Valid values: REFERENCE (references an AI Registry asset) and STATIC (statically provided with the deployment artifact).
	//
	// example:
	//
	// REFERENCE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The current target version for compatibility with legacy clients. New clients use resolvedVersion and determine the effective runtime version based on appliedVersion.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version selector for the skill reference. Supports LABEL for tags and VERSION for specific versions. If omitted, LABEL/latest is used. Selectors are not provided for STATIC sources.
	VersionSelector *GetManagedAgentResponseBodyDataSkillsVersionSelector `json:"versionSelector,omitempty" xml:"versionSelector,omitempty" type:"Struct"`
}

func (s GetManagedAgentResponseBodyDataSkills) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataSkills) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataSkills) GetAppliedVersion() *string {
	return s.AppliedVersion
}

func (s *GetManagedAgentResponseBodyDataSkills) GetFromTemplate() *bool {
	return s.FromTemplate
}

func (s *GetManagedAgentResponseBodyDataSkills) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataSkills) GetResolvedVersion() *string {
	return s.ResolvedVersion
}

func (s *GetManagedAgentResponseBodyDataSkills) GetSourceType() *string {
	return s.SourceType
}

func (s *GetManagedAgentResponseBodyDataSkills) GetVersion() *string {
	return s.Version
}

func (s *GetManagedAgentResponseBodyDataSkills) GetVersionSelector() *GetManagedAgentResponseBodyDataSkillsVersionSelector {
	return s.VersionSelector
}

func (s *GetManagedAgentResponseBodyDataSkills) SetAppliedVersion(v string) *GetManagedAgentResponseBodyDataSkills {
	s.AppliedVersion = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkills) SetFromTemplate(v bool) *GetManagedAgentResponseBodyDataSkills {
	s.FromTemplate = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkills) SetName(v string) *GetManagedAgentResponseBodyDataSkills {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkills) SetResolvedVersion(v string) *GetManagedAgentResponseBodyDataSkills {
	s.ResolvedVersion = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkills) SetSourceType(v string) *GetManagedAgentResponseBodyDataSkills {
	s.SourceType = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkills) SetVersion(v string) *GetManagedAgentResponseBodyDataSkills {
	s.Version = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkills) SetVersionSelector(v *GetManagedAgentResponseBodyDataSkillsVersionSelector) *GetManagedAgentResponseBodyDataSkills {
	s.VersionSelector = v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkills) Validate() error {
	if s.VersionSelector != nil {
		if err := s.VersionSelector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataSkillsVersionSelector struct {
	// The type of the version selector. Valid values: LABEL (selects by tag) and VERSION (selects by specific version).
	//
	// example:
	//
	// LABEL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The value of the selector. For LABEL, it is the tag name (such as latest). For VERSION, it is the specific version number.
	//
	// example:
	//
	// latest
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetManagedAgentResponseBodyDataSkillsVersionSelector) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataSkillsVersionSelector) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataSkillsVersionSelector) GetType() *string {
	return s.Type
}

func (s *GetManagedAgentResponseBodyDataSkillsVersionSelector) GetValue() *string {
	return s.Value
}

func (s *GetManagedAgentResponseBodyDataSkillsVersionSelector) SetType(v string) *GetManagedAgentResponseBodyDataSkillsVersionSelector {
	s.Type = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkillsVersionSelector) SetValue(v string) *GetManagedAgentResponseBodyDataSkillsVersionSelector {
	s.Value = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSkillsVersionSelector) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataSubAgents struct {
	// The instruction of the sub-agent.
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
	// The list of sub-agent skills.
	Skills []*GetManagedAgentResponseBodyDataSubAgentsSkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
}

func (s GetManagedAgentResponseBodyDataSubAgents) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataSubAgents) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataSubAgents) GetInstruction() *string {
	return s.Instruction
}

func (s *GetManagedAgentResponseBodyDataSubAgents) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataSubAgents) GetSkills() []*GetManagedAgentResponseBodyDataSubAgentsSkills {
	return s.Skills
}

func (s *GetManagedAgentResponseBodyDataSubAgents) SetInstruction(v string) *GetManagedAgentResponseBodyDataSubAgents {
	s.Instruction = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSubAgents) SetName(v string) *GetManagedAgentResponseBodyDataSubAgents {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSubAgents) SetSkills(v []*GetManagedAgentResponseBodyDataSubAgentsSkills) *GetManagedAgentResponseBodyDataSubAgents {
	s.Skills = v
	return s
}

func (s *GetManagedAgentResponseBodyDataSubAgents) Validate() error {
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

type GetManagedAgentResponseBodyDataSubAgentsSkills struct {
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

func (s GetManagedAgentResponseBodyDataSubAgentsSkills) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataSubAgentsSkills) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataSubAgentsSkills) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataSubAgentsSkills) GetVersion() *string {
	return s.Version
}

func (s *GetManagedAgentResponseBodyDataSubAgentsSkills) SetName(v string) *GetManagedAgentResponseBodyDataSubAgentsSkills {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSubAgentsSkills) SetVersion(v string) *GetManagedAgentResponseBodyDataSubAgentsSkills {
	s.Version = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataSubAgentsSkills) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataTemplate struct {
	// The AI registry template configuration.
	AiRegistry *GetManagedAgentResponseBodyDataTemplateAiRegistry `json:"aiRegistry,omitempty" xml:"aiRegistry,omitempty" type:"Struct"`
}

func (s GetManagedAgentResponseBodyDataTemplate) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataTemplate) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataTemplate) GetAiRegistry() *GetManagedAgentResponseBodyDataTemplateAiRegistry {
	return s.AiRegistry
}

func (s *GetManagedAgentResponseBodyDataTemplate) SetAiRegistry(v *GetManagedAgentResponseBodyDataTemplateAiRegistry) *GetManagedAgentResponseBodyDataTemplate {
	s.AiRegistry = v
	return s
}

func (s *GetManagedAgentResponseBodyDataTemplate) Validate() error {
	if s.AiRegistry != nil {
		if err := s.AiRegistry.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedAgentResponseBodyDataTemplateAiRegistry struct {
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

func (s GetManagedAgentResponseBodyDataTemplateAiRegistry) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataTemplateAiRegistry) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataTemplateAiRegistry) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataTemplateAiRegistry) GetVersion() *string {
	return s.Version
}

func (s *GetManagedAgentResponseBodyDataTemplateAiRegistry) SetName(v string) *GetManagedAgentResponseBodyDataTemplateAiRegistry {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataTemplateAiRegistry) SetVersion(v string) *GetManagedAgentResponseBodyDataTemplateAiRegistry {
	s.Version = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataTemplateAiRegistry) Validate() error {
	return dara.Validate(s)
}

type GetManagedAgentResponseBodyDataTools struct {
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

func (s GetManagedAgentResponseBodyDataTools) String() string {
	return dara.Prettify(s)
}

func (s GetManagedAgentResponseBodyDataTools) GoString() string {
	return s.String()
}

func (s *GetManagedAgentResponseBodyDataTools) GetName() *string {
	return s.Name
}

func (s *GetManagedAgentResponseBodyDataTools) GetType() *string {
	return s.Type
}

func (s *GetManagedAgentResponseBodyDataTools) SetName(v string) *GetManagedAgentResponseBodyDataTools {
	s.Name = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataTools) SetType(v string) *GetManagedAgentResponseBodyDataTools {
	s.Type = &v
	return s
}

func (s *GetManagedAgentResponseBodyDataTools) Validate() error {
	return dara.Validate(s)
}
