// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateManagedAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateManagedAgentRequestBody) *CreateManagedAgentRequest
	GetBody() *CreateManagedAgentRequestBody
	SetClientToken(v string) *CreateManagedAgentRequest
	GetClientToken() *string
}

type CreateManagedAgentRequest struct {
	// The request body.
	Body *CreateManagedAgentRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// A reserved query parameter. The backend currently does not provide idempotency guarantees for deduplication or recovery of original acceptance results based on this identifier.
	//
	// example:
	//
	// client-token-1
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateManagedAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequest) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequest) GetBody() *CreateManagedAgentRequestBody {
	return s.Body
}

func (s *CreateManagedAgentRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateManagedAgentRequest) SetBody(v *CreateManagedAgentRequestBody) *CreateManagedAgentRequest {
	s.Body = v
	return s
}

func (s *CreateManagedAgentRequest) SetClientToken(v string) *CreateManagedAgentRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateManagedAgentRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBody struct {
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
	// The NAS storage mount configuration. Currently, only the AgenticFS type is supported, which is used to mount file directories from access points to agent runtime instances. This is a list of AgenticFS directory mounts. The total number of AgenticFS and OSS mounts cannot exceed 10. If omitted or set to an empty array [] during creation, no mounts are configured. If omitted during an update, the existing mounts are retained. If set to an empty array [] during an update, the mounts are cleared. Null values are not accepted.
	AgenticFsMounts []*CreateManagedAgentRequestBodyAgenticFsMounts `json:"agenticFsMounts,omitempty" xml:"agenticFsMounts,omitempty" type:"Repeated"`
	// The context resource configuration.
	//
	// if can be null:
	// false
	ContextConfiguration *CreateManagedAgentRequestBodyContextConfiguration `json:"contextConfiguration,omitempty" xml:"contextConfiguration,omitempty" type:"Struct"`
	// The initial elastic policy for the default endpoint.
	DefaultEndpointElasticityPolicy *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy `json:"defaultEndpointElasticityPolicy,omitempty" xml:"defaultEndpointElasticityPolicy,omitempty" type:"Struct"`
	// The description of the managed Harness agent.
	//
	// example:
	//
	// Agent for code review
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The environment configuration.
	Environment *CreateManagedAgentRequestBodyEnvironment `json:"environment,omitempty" xml:"environment,omitempty" type:"Struct"`
	// The runtime framework object. If omitted, the default value is qwenpaw. Supported values are qwenpaw and qodercli. The type cannot be changed after creation.
	Harness *CreateManagedAgentRequestBodyHarness `json:"harness,omitempty" xml:"harness,omitempty" type:"Struct"`
	// The optional human-in-the-loop (HITL) configurations. You can set `hitl.askUser.enabled` to specify whether to allow the agent to ask questions. Valid values: true and false. If `hitl` is omitted or set to null during creation, this configuration is not set and no default value is automatically populated.
	//
	// if can be null:
	// true
	Hitl *CreateManagedAgentRequestBodyHitl `json:"hitl,omitempty" xml:"hitl,omitempty" type:"Struct"`
	// The agent instruction, which is used to guide the behavior of the agent.
	//
	// example:
	//
	// You are a code review assistant
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The optional memory scope configurations (`memory.scope`). Supported modes include `none`, `agent_identity`, `appflow`, `custom`, and `custom_mapping`. For `custom_mapping`, JSONPath parameter mapping is supported in the `mapping` field, which consumes `agentId`, `userId`, and `teamId`. `sessionId` is a reserved field and is not consumed by the current runtime. If this parameter is omitted or set to null, the configuration is not set.
	//
	// if can be null:
	// true
	Memory *CreateManagedAgentRequestBodyMemory `json:"memory,omitempty" xml:"memory,omitempty" type:"Struct"`
	// The model configuration.
	//
	// This parameter is required.
	Model *CreateManagedAgentRequestBodyModel `json:"model,omitempty" xml:"model,omitempty" type:"Struct"`
	// The name of the managed Harness agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The runtime network configuration. If provided, you must include both accessInternet.enabled and accessVpc.enabled. Actual access is subject to workspace network restrictions.
	Network *CreateManagedAgentRequestBodyNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The list of OSS directory mounts. The total number of items in this list and agenticFsMounts cannot exceed 10. During an update, this list is replaced entirely. Pass an empty array [] to clear the list.
	OssMounts []*CreateManagedAgentRequestBodyOssMounts `json:"ossMounts,omitempty" xml:"ossMounts,omitempty" type:"Repeated"`
	// The prompt variable declarations.
	PromptVariables []*CreateManagedAgentRequestBodyPromptVariables `json:"promptVariables,omitempty" xml:"promptVariables,omitempty" type:"Repeated"`
	// The runtime configuration. You must provide both compute and sessionPolicy. Omitted fields in hpa use default values.
	//
	// This parameter is required.
	Runtime *CreateManagedAgentRequestBodyRuntime `json:"runtime,omitempty" xml:"runtime,omitempty" type:"Struct"`
	// The list of skill configurations.
	Skills []*CreateManagedAgentRequestBodySkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The list of sub-agent configurations.
	SubAgents []*CreateManagedAgentRequestBodySubAgents `json:"subAgents,omitempty" xml:"subAgents,omitempty" type:"Repeated"`
	// The agent template configuration.
	Template *CreateManagedAgentRequestBodyTemplate `json:"template,omitempty" xml:"template,omitempty" type:"Struct"`
	// The list of tool configurations.
	Tools []*CreateManagedAgentRequestBodyTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s CreateManagedAgentRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBody) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBody) GetAccessMode() *string {
	return s.AccessMode
}

func (s *CreateManagedAgentRequestBody) GetAccessScope() *string {
	return s.AccessScope
}

func (s *CreateManagedAgentRequestBody) GetAgenticFsMounts() []*CreateManagedAgentRequestBodyAgenticFsMounts {
	return s.AgenticFsMounts
}

func (s *CreateManagedAgentRequestBody) GetContextConfiguration() *CreateManagedAgentRequestBodyContextConfiguration {
	return s.ContextConfiguration
}

func (s *CreateManagedAgentRequestBody) GetDefaultEndpointElasticityPolicy() *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy {
	return s.DefaultEndpointElasticityPolicy
}

func (s *CreateManagedAgentRequestBody) GetDescription() *string {
	return s.Description
}

func (s *CreateManagedAgentRequestBody) GetEnvironment() *CreateManagedAgentRequestBodyEnvironment {
	return s.Environment
}

func (s *CreateManagedAgentRequestBody) GetHarness() *CreateManagedAgentRequestBodyHarness {
	return s.Harness
}

func (s *CreateManagedAgentRequestBody) GetHitl() *CreateManagedAgentRequestBodyHitl {
	return s.Hitl
}

func (s *CreateManagedAgentRequestBody) GetInstruction() *string {
	return s.Instruction
}

func (s *CreateManagedAgentRequestBody) GetMemory() *CreateManagedAgentRequestBodyMemory {
	return s.Memory
}

func (s *CreateManagedAgentRequestBody) GetModel() *CreateManagedAgentRequestBodyModel {
	return s.Model
}

func (s *CreateManagedAgentRequestBody) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBody) GetNetwork() *CreateManagedAgentRequestBodyNetwork {
	return s.Network
}

func (s *CreateManagedAgentRequestBody) GetOssMounts() []*CreateManagedAgentRequestBodyOssMounts {
	return s.OssMounts
}

func (s *CreateManagedAgentRequestBody) GetPromptVariables() []*CreateManagedAgentRequestBodyPromptVariables {
	return s.PromptVariables
}

func (s *CreateManagedAgentRequestBody) GetRuntime() *CreateManagedAgentRequestBodyRuntime {
	return s.Runtime
}

func (s *CreateManagedAgentRequestBody) GetSkills() []*CreateManagedAgentRequestBodySkills {
	return s.Skills
}

func (s *CreateManagedAgentRequestBody) GetSubAgents() []*CreateManagedAgentRequestBodySubAgents {
	return s.SubAgents
}

func (s *CreateManagedAgentRequestBody) GetTemplate() *CreateManagedAgentRequestBodyTemplate {
	return s.Template
}

func (s *CreateManagedAgentRequestBody) GetTools() []*CreateManagedAgentRequestBodyTools {
	return s.Tools
}

func (s *CreateManagedAgentRequestBody) SetAccessMode(v string) *CreateManagedAgentRequestBody {
	s.AccessMode = &v
	return s
}

func (s *CreateManagedAgentRequestBody) SetAccessScope(v string) *CreateManagedAgentRequestBody {
	s.AccessScope = &v
	return s
}

func (s *CreateManagedAgentRequestBody) SetAgenticFsMounts(v []*CreateManagedAgentRequestBodyAgenticFsMounts) *CreateManagedAgentRequestBody {
	s.AgenticFsMounts = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetContextConfiguration(v *CreateManagedAgentRequestBodyContextConfiguration) *CreateManagedAgentRequestBody {
	s.ContextConfiguration = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetDefaultEndpointElasticityPolicy(v *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) *CreateManagedAgentRequestBody {
	s.DefaultEndpointElasticityPolicy = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetDescription(v string) *CreateManagedAgentRequestBody {
	s.Description = &v
	return s
}

func (s *CreateManagedAgentRequestBody) SetEnvironment(v *CreateManagedAgentRequestBodyEnvironment) *CreateManagedAgentRequestBody {
	s.Environment = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetHarness(v *CreateManagedAgentRequestBodyHarness) *CreateManagedAgentRequestBody {
	s.Harness = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetHitl(v *CreateManagedAgentRequestBodyHitl) *CreateManagedAgentRequestBody {
	s.Hitl = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetInstruction(v string) *CreateManagedAgentRequestBody {
	s.Instruction = &v
	return s
}

func (s *CreateManagedAgentRequestBody) SetMemory(v *CreateManagedAgentRequestBodyMemory) *CreateManagedAgentRequestBody {
	s.Memory = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetModel(v *CreateManagedAgentRequestBodyModel) *CreateManagedAgentRequestBody {
	s.Model = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetName(v string) *CreateManagedAgentRequestBody {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBody) SetNetwork(v *CreateManagedAgentRequestBodyNetwork) *CreateManagedAgentRequestBody {
	s.Network = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetOssMounts(v []*CreateManagedAgentRequestBodyOssMounts) *CreateManagedAgentRequestBody {
	s.OssMounts = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetPromptVariables(v []*CreateManagedAgentRequestBodyPromptVariables) *CreateManagedAgentRequestBody {
	s.PromptVariables = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetRuntime(v *CreateManagedAgentRequestBodyRuntime) *CreateManagedAgentRequestBody {
	s.Runtime = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetSkills(v []*CreateManagedAgentRequestBodySkills) *CreateManagedAgentRequestBody {
	s.Skills = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetSubAgents(v []*CreateManagedAgentRequestBodySubAgents) *CreateManagedAgentRequestBody {
	s.SubAgents = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetTemplate(v *CreateManagedAgentRequestBodyTemplate) *CreateManagedAgentRequestBody {
	s.Template = v
	return s
}

func (s *CreateManagedAgentRequestBody) SetTools(v []*CreateManagedAgentRequestBodyTools) *CreateManagedAgentRequestBody {
	s.Tools = v
	return s
}

func (s *CreateManagedAgentRequestBody) Validate() error {
	if s.AgenticFsMounts != nil {
		for _, item := range s.AgenticFsMounts {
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
	if s.DefaultEndpointElasticityPolicy != nil {
		if err := s.DefaultEndpointElasticityPolicy.Validate(); err != nil {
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

type CreateManagedAgentRequestBodyAgenticFsMounts struct {
	// The ID of the NAS access point. This field is optional and must be provided in pairs with fileSystemId. It must correspond to the server and is used for display during editing and RAM authorization.
	//
	// example:
	//
	// ap-0123456789abcdef0
	AccessPointId *string `json:"accessPointId,omitempty" xml:"accessPointId,omitempty"`
	// The ID of the NAS file system. This field is optional and must be provided in pairs with accessPointId. It must correspond to the server and is used for display during editing and RAM authorization.
	//
	// example:
	//
	// 0123456789
	FileSystemId *string `json:"fileSystemId,omitempty" xml:"fileSystemId,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or form parent-child overrides, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/agenticfs/data
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The existing non-empty relative directory under the access point. This field is required and validated by the backend for each mount item. Root directories, absolute paths, and parent directory segments are not allowed.
	//
	// example:
	//
	// workspace/data
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether to mount the directory in read-only mode. If omitted, the default value is false. This does not apply a read-only policy to the RAM role.
	//
	// example:
	//
	// false
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
	// The domain name of the access point. This field is required and validated by the backend for each mount item. Do not include the protocol, port, or path. Use the DomainName value from the NAS ListAccessPoints response.
	//
	// example:
	//
	// ap-0123456789abcdef0.0123456789-vlm36.cn-hangzhou.nas.aliyuncs.com
	Server *string `json:"server,omitempty" xml:"server,omitempty"`
}

func (s CreateManagedAgentRequestBodyAgenticFsMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyAgenticFsMounts) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) GetPath() *string {
	return s.Path
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) GetServer() *string {
	return s.Server
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) SetAccessPointId(v string) *CreateManagedAgentRequestBodyAgenticFsMounts {
	s.AccessPointId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) SetFileSystemId(v string) *CreateManagedAgentRequestBodyAgenticFsMounts {
	s.FileSystemId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) SetMountPath(v string) *CreateManagedAgentRequestBodyAgenticFsMounts {
	s.MountPath = &v
	return s
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) SetPath(v string) *CreateManagedAgentRequestBodyAgenticFsMounts {
	s.Path = &v
	return s
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) SetReadOnly(v bool) *CreateManagedAgentRequestBodyAgenticFsMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) SetServer(v string) *CreateManagedAgentRequestBodyAgenticFsMounts {
	s.Server = &v
	return s
}

func (s *CreateManagedAgentRequestBodyAgenticFsMounts) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyContextConfiguration struct {
	// The context resource selection.
	//
	// if can be null:
	// false
	Bindings []*CreateManagedAgentRequestBodyContextConfigurationBindings `json:"bindings,omitempty" xml:"bindings,omitempty" type:"Repeated"`
	// Specifies whether to enable context resources.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentRequestBodyContextConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyContextConfiguration) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyContextConfiguration) GetBindings() []*CreateManagedAgentRequestBodyContextConfigurationBindings {
	return s.Bindings
}

func (s *CreateManagedAgentRequestBodyContextConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyContextConfiguration) SetBindings(v []*CreateManagedAgentRequestBodyContextConfigurationBindings) *CreateManagedAgentRequestBodyContextConfiguration {
	s.Bindings = v
	return s
}

func (s *CreateManagedAgentRequestBodyContextConfiguration) SetEnabled(v bool) *CreateManagedAgentRequestBodyContextConfiguration {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyContextConfiguration) Validate() error {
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

type CreateManagedAgentRequestBodyContextConfigurationBindings struct {
	// The ID of the context resource in the current workspace.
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

func (s CreateManagedAgentRequestBodyContextConfigurationBindings) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyContextConfigurationBindings) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyContextConfigurationBindings) GetResourceId() *string {
	return s.ResourceId
}

func (s *CreateManagedAgentRequestBodyContextConfigurationBindings) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentRequestBodyContextConfigurationBindings) SetResourceId(v string) *CreateManagedAgentRequestBodyContextConfigurationBindings {
	s.ResourceId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyContextConfigurationBindings) SetType(v string) *CreateManagedAgentRequestBodyContextConfigurationBindings {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentRequestBodyContextConfigurationBindings) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy struct {
	// The dynamic policy configurations.
	DynamicPolicy *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy `json:"dynamicPolicy,omitempty" xml:"dynamicPolicy,omitempty" type:"Struct"`
	// Specifies whether to enable the automatic elasticity mode.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The reserved maximum number of base instances.
	//
	// example:
	//
	// 5
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// The minimum number of idle sessions.
	//
	// example:
	//
	// 2
	MinIdleSessions *int32 `json:"minIdleSessions,omitempty" xml:"minIdleSessions,omitempty"`
	// The reserved minimum number of base instances.
	//
	// example:
	//
	// 1
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
	// The endpoint elasticity type.
	//
	// example:
	//
	// SESSION_WATERLINE
	ScalingMode *string `json:"scalingMode,omitempty" xml:"scalingMode,omitempty"`
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) GetDynamicPolicy() *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy {
	return s.DynamicPolicy
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) GetMinIdleSessions() *int32 {
	return s.MinIdleSessions
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) GetScalingMode() *string {
	return s.ScalingMode
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) SetDynamicPolicy(v *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.DynamicPolicy = v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) SetEnabled(v bool) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) SetMaxSandboxCount(v int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.MaxSandboxCount = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) SetMinIdleSessions(v int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.MinIdleSessions = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) SetMinSandboxCount(v int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.MinSandboxCount = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) SetScalingMode(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.ScalingMode = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicy) Validate() error {
	if s.DynamicPolicy != nil {
		if err := s.DynamicPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy struct {
	// Specifies whether to enable the dynamic policy.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The complete list of dynamic policies.
	Policies []*CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies `json:"policies,omitempty" xml:"policies,omitempty" type:"Repeated"`
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) GetPolicies() []*CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	return s.Policies
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) SetEnabled(v bool) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) SetPolicies(v []*CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy {
	s.Policies = v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) Validate() error {
	if s.Policies != nil {
		for _, item := range s.Policies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies struct {
	// The end time of the validity period.
	//
	// example:
	//
	// 2026-12-01T00:00:00
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The policy identifier.
	//
	// example:
	//
	// policy-weekday
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The policy priority.
	//
	// example:
	//
	// 5
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The repeat cycle.
	//
	// example:
	//
	// weekly
	Repeat *string `json:"repeat,omitempty" xml:"repeat,omitempty"`
	// The start time of the validity period.
	//
	// example:
	//
	// 2026-11-01T00:00:00
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The cycle trigger time points.
	TimePoints []*CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints `json:"timePoints,omitempty" xml:"timePoints,omitempty" type:"Repeated"`
	// The policy time zone.
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The policy validity period type.
	//
	// example:
	//
	// range
	Validity *string `json:"validity,omitempty" xml:"validity,omitempty"`
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetId() *string {
	return s.Id
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetPriority() *int32 {
	return s.Priority
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetRepeat() *string {
	return s.Repeat
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetStartTime() *string {
	return s.StartTime
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetTimePoints() []*CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	return s.TimePoints
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetTimeZone() *string {
	return s.TimeZone
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetValidity() *string {
	return s.Validity
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetEndTime(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.EndTime = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetId(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Id = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetPriority(v int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Priority = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetRepeat(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Repeat = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetStartTime(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.StartTime = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetTimePoints(v []*CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.TimePoints = v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetTimeZone(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.TimeZone = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetValidity(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Validity = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) Validate() error {
	if s.TimePoints != nil {
		for _, item := range s.TimePoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints struct {
	// The target maximum number of instances.
	//
	// example:
	//
	// 5
	MaxInstances *int32 `json:"maxInstances,omitempty" xml:"maxInstances,omitempty"`
	// The target minimum number of instances.
	//
	// example:
	//
	// 1
	MinInstances *int32 `json:"minInstances,omitempty" xml:"minInstances,omitempty"`
	// The day of month list.
	MonthDays []*int32 `json:"monthDays,omitempty" xml:"monthDays,omitempty" type:"Repeated"`
	// The trigger time.
	//
	// example:
	//
	// 09:00:00
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
	// The weekday list.
	Weekdays []*int32 `json:"weekdays,omitempty" xml:"weekdays,omitempty" type:"Repeated"`
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMaxInstances() *int32 {
	return s.MaxInstances
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMinInstances() *int32 {
	return s.MinInstances
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMonthDays() []*int32 {
	return s.MonthDays
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetTime() *string {
	return s.Time
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetWeekdays() []*int32 {
	return s.Weekdays
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMaxInstances(v int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MaxInstances = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMinInstances(v int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MinInstances = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMonthDays(v []*int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MonthDays = v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetTime(v string) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.Time = &v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetWeekdays(v []*int32) *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.Weekdays = v
	return s
}

func (s *CreateManagedAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyEnvironment struct {
	// The list of credential references.
	CredentialReferences []*CreateManagedAgentRequestBodyEnvironmentCredentialReferences `json:"credentialReferences,omitempty" xml:"credentialReferences,omitempty" type:"Repeated"`
	// The list of environment variables.
	Variables []*CreateManagedAgentRequestBodyEnvironmentVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Repeated"`
}

func (s CreateManagedAgentRequestBodyEnvironment) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyEnvironment) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyEnvironment) GetCredentialReferences() []*CreateManagedAgentRequestBodyEnvironmentCredentialReferences {
	return s.CredentialReferences
}

func (s *CreateManagedAgentRequestBodyEnvironment) GetVariables() []*CreateManagedAgentRequestBodyEnvironmentVariables {
	return s.Variables
}

func (s *CreateManagedAgentRequestBodyEnvironment) SetCredentialReferences(v []*CreateManagedAgentRequestBodyEnvironmentCredentialReferences) *CreateManagedAgentRequestBodyEnvironment {
	s.CredentialReferences = v
	return s
}

func (s *CreateManagedAgentRequestBodyEnvironment) SetVariables(v []*CreateManagedAgentRequestBodyEnvironmentVariables) *CreateManagedAgentRequestBodyEnvironment {
	s.Variables = v
	return s
}

func (s *CreateManagedAgentRequestBodyEnvironment) Validate() error {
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

type CreateManagedAgentRequestBodyEnvironmentCredentialReferences struct {
	// The ID of the credential.
	//
	// This parameter is required.
	//
	// example:
	//
	// cred-1
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
}

func (s CreateManagedAgentRequestBodyEnvironmentCredentialReferences) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyEnvironmentCredentialReferences) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyEnvironmentCredentialReferences) GetCredentialId() *string {
	return s.CredentialId
}

func (s *CreateManagedAgentRequestBodyEnvironmentCredentialReferences) SetCredentialId(v string) *CreateManagedAgentRequestBodyEnvironmentCredentialReferences {
	s.CredentialId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyEnvironmentCredentialReferences) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyEnvironmentVariables struct {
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

func (s CreateManagedAgentRequestBodyEnvironmentVariables) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyEnvironmentVariables) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyEnvironmentVariables) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBodyEnvironmentVariables) GetValue() *string {
	return s.Value
}

func (s *CreateManagedAgentRequestBodyEnvironmentVariables) SetName(v string) *CreateManagedAgentRequestBodyEnvironmentVariables {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBodyEnvironmentVariables) SetValue(v string) *CreateManagedAgentRequestBodyEnvironmentVariables {
	s.Value = &v
	return s
}

func (s *CreateManagedAgentRequestBodyEnvironmentVariables) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyHarness struct {
	// The runtime framework configuration.
	Configuration *CreateManagedAgentRequestBodyHarnessConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The type of the runtime framework. This field is required when the harness object is provided. Valid values are qwenpaw and qodercli.
	//
	// example:
	//
	// qodercli
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateManagedAgentRequestBodyHarness) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyHarness) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyHarness) GetConfiguration() *CreateManagedAgentRequestBodyHarnessConfiguration {
	return s.Configuration
}

func (s *CreateManagedAgentRequestBodyHarness) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentRequestBodyHarness) SetConfiguration(v *CreateManagedAgentRequestBodyHarnessConfiguration) *CreateManagedAgentRequestBodyHarness {
	s.Configuration = v
	return s
}

func (s *CreateManagedAgentRequestBodyHarness) SetType(v string) *CreateManagedAgentRequestBodyHarness {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentRequestBodyHarness) Validate() error {
	if s.Configuration != nil {
		if err := s.Configuration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyHarnessConfiguration struct {
	// The ID of the account key record in the qodercli connector. You can query this ID by calling the ListConnectors operation. Do not use the original key. This field can be omitted if there is only one record, but must be specified if there are multiple records. Leave this field empty for qwenpaw.
	//
	// example:
	//
	// key-example
	ConnectorServiceAccountKey *string `json:"connectorServiceAccountKey,omitempty" xml:"connectorServiceAccountKey,omitempty"`
	// The name of the connector account bound to qodercli. Leave this field empty for qwenpaw.
	//
	// example:
	//
	// my-connector-key
	ConnectorServiceAccountName *string `json:"connectorServiceAccountName,omitempty" xml:"connectorServiceAccountName,omitempty"`
}

func (s CreateManagedAgentRequestBodyHarnessConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyHarnessConfiguration) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyHarnessConfiguration) GetConnectorServiceAccountKey() *string {
	return s.ConnectorServiceAccountKey
}

func (s *CreateManagedAgentRequestBodyHarnessConfiguration) GetConnectorServiceAccountName() *string {
	return s.ConnectorServiceAccountName
}

func (s *CreateManagedAgentRequestBodyHarnessConfiguration) SetConnectorServiceAccountKey(v string) *CreateManagedAgentRequestBodyHarnessConfiguration {
	s.ConnectorServiceAccountKey = &v
	return s
}

func (s *CreateManagedAgentRequestBodyHarnessConfiguration) SetConnectorServiceAccountName(v string) *CreateManagedAgentRequestBodyHarnessConfiguration {
	s.ConnectorServiceAccountName = &v
	return s
}

func (s *CreateManagedAgentRequestBodyHarnessConfiguration) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyHitl struct {
	// The optional agent question configurations. An empty object or null is allowed. The default value of `enabled` is not automatically populated.
	//
	// if can be null:
	// true
	AskUser *CreateManagedAgentRequestBodyHitlAskUser `json:"askUser,omitempty" xml:"askUser,omitempty" type:"Struct"`
}

func (s CreateManagedAgentRequestBodyHitl) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyHitl) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyHitl) GetAskUser() *CreateManagedAgentRequestBodyHitlAskUser {
	return s.AskUser
}

func (s *CreateManagedAgentRequestBodyHitl) SetAskUser(v *CreateManagedAgentRequestBodyHitlAskUser) *CreateManagedAgentRequestBodyHitl {
	s.AskUser = v
	return s
}

func (s *CreateManagedAgentRequestBodyHitl) Validate() error {
	if s.AskUser != nil {
		if err := s.AskUser.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyHitlAskUser struct {
	// Specifies whether to allow the agent to confirm details or collect required information through a form when executing a task. A value of true indicates that the feature is enabled, and a value of false indicates that the feature is explicitly disabled. If the field is missing or set to null, it indicates that the feature is not specified, which is not equivalent to false.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentRequestBodyHitlAskUser) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyHitlAskUser) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyHitlAskUser) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyHitlAskUser) SetEnabled(v bool) *CreateManagedAgentRequestBodyHitlAskUser {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyHitlAskUser) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyMemory struct {
	// The memory scope configurations for the managed agent, which are projected to `spec.memory.scope` in `agent.yaml`.
	//
	// if can be null:
	// true
	Scope *CreateManagedAgentRequestBodyMemoryScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
}

func (s CreateManagedAgentRequestBodyMemory) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyMemory) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyMemory) GetScope() *CreateManagedAgentRequestBodyMemoryScope {
	return s.Scope
}

func (s *CreateManagedAgentRequestBodyMemory) SetScope(v *CreateManagedAgentRequestBodyMemoryScope) *CreateManagedAgentRequestBodyMemory {
	s.Scope = v
	return s
}

func (s *CreateManagedAgentRequestBodyMemory) Validate() error {
	if s.Scope != nil {
		if err := s.Scope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyMemoryScope struct {
	// This parameter is valid only when `mode` is set to `custom_mapping`. It is prohibited to pass this parameter in other modes, including `custom`. It extracts `agentId`, `userId`, and `teamId` from the request body by using a single-value JSONPath. `sessionId` is a reserved field, is not consumed by the current runtime, and is automatically managed by the system. If this parameter is omitted, set to null, or set to `{}`, the default `none` mode is used.
	//
	// if can be null:
	// true
	Mapping *CreateManagedAgentRequestBodyMemoryScopeMapping `json:"mapping,omitempty" xml:"mapping,omitempty" type:"Struct"`
	// The memory scope policy mode. Valid values: `none` (default mode), `agent_identity` (user authentication), `appflow` (IM integration), `custom` (explicit parameter passing), and `custom_mapping` (parameter specification).
	//
	// example:
	//
	// custom
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s CreateManagedAgentRequestBodyMemoryScope) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyMemoryScope) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyMemoryScope) GetMapping() *CreateManagedAgentRequestBodyMemoryScopeMapping {
	return s.Mapping
}

func (s *CreateManagedAgentRequestBodyMemoryScope) GetMode() *string {
	return s.Mode
}

func (s *CreateManagedAgentRequestBodyMemoryScope) SetMapping(v *CreateManagedAgentRequestBodyMemoryScopeMapping) *CreateManagedAgentRequestBodyMemoryScope {
	s.Mapping = v
	return s
}

func (s *CreateManagedAgentRequestBodyMemoryScope) SetMode(v string) *CreateManagedAgentRequestBodyMemoryScope {
	s.Mode = &v
	return s
}

func (s *CreateManagedAgentRequestBodyMemoryScope) Validate() error {
	if s.Mapping != nil {
		if err := s.Mapping.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyMemoryScopeMapping struct {
	// The optional single-value JSONPath that starts with `$` and is up to 256 bytes in length. It is used to extract the `agentId` for memory isolation from the request body. If it is not configured or does not match, it is omitted.
	//
	// example:
	//
	// $.forwardedProps.customer.agentId
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The reserved field that is not consumed by the current runtime. The `sessionId` is automatically managed by the system. This is an optional single-value JSONPath that starts with `$` and is up to 256 bytes in length. The control plane validates the format, retains the storage and return values, and does not project it to the runtime configurations.
	//
	// example:
	//
	// $.threadId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The optional single-value JSONPath that starts with `$` and is up to 256 bytes in length. It is used to extract the `teamId` for memory isolation from the request body. If it is not configured or does not match, it is omitted.
	//
	// example:
	//
	// $.forwardedProps.customer.teamId
	TeamId *string `json:"teamId,omitempty" xml:"teamId,omitempty"`
	// The optional single-value JSONPath that starts with `$` and is up to 256 bytes in length. It is used to extract the `userId` for memory isolation from the request body. If it is not configured or does not match, it is omitted.
	//
	// example:
	//
	// $.forwardedProps.customer.uid
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateManagedAgentRequestBodyMemoryScopeMapping) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyMemoryScopeMapping) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) GetAgentId() *string {
	return s.AgentId
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) GetSessionId() *string {
	return s.SessionId
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) GetTeamId() *string {
	return s.TeamId
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) GetUserId() *string {
	return s.UserId
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) SetAgentId(v string) *CreateManagedAgentRequestBodyMemoryScopeMapping {
	s.AgentId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) SetSessionId(v string) *CreateManagedAgentRequestBodyMemoryScopeMapping {
	s.SessionId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) SetTeamId(v string) *CreateManagedAgentRequestBodyMemoryScopeMapping {
	s.TeamId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) SetUserId(v string) *CreateManagedAgentRequestBodyMemoryScopeMapping {
	s.UserId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyMemoryScopeMapping) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyModel struct {
	// For qwenpaw, use the workspace model connection ID. For qodercli, use the available model identifier returned by the ListConnectorModels operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// mc-1
	ModelConnectionId *string `json:"modelConnectionId,omitempty" xml:"modelConnectionId,omitempty"`
	// For qwenpaw, use the name of the upstream model created under the model connection. This field is required for qwenpaw and can be omitted for qodercli.
	//
	// example:
	//
	// qwen-max
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The model token quota configuration. If this field is not passed, no quota is configured.
	Quota *CreateManagedAgentRequestBodyModelQuota `json:"quota,omitempty" xml:"quota,omitempty" type:"Struct"`
	// The thinking level.
	//
	// example:
	//
	// high
	ThinkingLevel *string `json:"thinkingLevel,omitempty" xml:"thinkingLevel,omitempty"`
}

func (s CreateManagedAgentRequestBodyModel) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyModel) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyModel) GetModelConnectionId() *string {
	return s.ModelConnectionId
}

func (s *CreateManagedAgentRequestBodyModel) GetModelName() *string {
	return s.ModelName
}

func (s *CreateManagedAgentRequestBodyModel) GetQuota() *CreateManagedAgentRequestBodyModelQuota {
	return s.Quota
}

func (s *CreateManagedAgentRequestBodyModel) GetThinkingLevel() *string {
	return s.ThinkingLevel
}

func (s *CreateManagedAgentRequestBodyModel) SetModelConnectionId(v string) *CreateManagedAgentRequestBodyModel {
	s.ModelConnectionId = &v
	return s
}

func (s *CreateManagedAgentRequestBodyModel) SetModelName(v string) *CreateManagedAgentRequestBodyModel {
	s.ModelName = &v
	return s
}

func (s *CreateManagedAgentRequestBodyModel) SetQuota(v *CreateManagedAgentRequestBodyModelQuota) *CreateManagedAgentRequestBodyModel {
	s.Quota = v
	return s
}

func (s *CreateManagedAgentRequestBodyModel) SetThinkingLevel(v string) *CreateManagedAgentRequestBodyModel {
	s.ThinkingLevel = &v
	return s
}

func (s *CreateManagedAgentRequestBodyModel) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyModelQuota struct {
	// Specifies whether to enable the token quota. If not specified, the default value is true. If set to false, the quota is disabled and existing quota rules are deleted.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The quota limit type. This field is required and validated by the backend when the quota is enabled. Fixed value: token.
	//
	// example:
	//
	// token
	LimitType *string `json:"limitType,omitempty" xml:"limitType,omitempty"`
	// The statistical period for the quota. This field is required and validated by the backend when the quota is enabled. Valid values: day (daily) and month (monthly).
	//
	// example:
	//
	// day
	PeriodType *string `json:"periodType,omitempty" xml:"periodType,omitempty"`
	// The maximum number of tokens allowed to be consumed in a single period. This field is required and validated by the backend when the quota is enabled. The value must be greater than 0.
	//
	// example:
	//
	// 1000000
	UsageLimit *int64 `json:"usageLimit,omitempty" xml:"usageLimit,omitempty"`
}

func (s CreateManagedAgentRequestBodyModelQuota) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyModelQuota) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyModelQuota) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyModelQuota) GetLimitType() *string {
	return s.LimitType
}

func (s *CreateManagedAgentRequestBodyModelQuota) GetPeriodType() *string {
	return s.PeriodType
}

func (s *CreateManagedAgentRequestBodyModelQuota) GetUsageLimit() *int64 {
	return s.UsageLimit
}

func (s *CreateManagedAgentRequestBodyModelQuota) SetEnabled(v bool) *CreateManagedAgentRequestBodyModelQuota {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyModelQuota) SetLimitType(v string) *CreateManagedAgentRequestBodyModelQuota {
	s.LimitType = &v
	return s
}

func (s *CreateManagedAgentRequestBodyModelQuota) SetPeriodType(v string) *CreateManagedAgentRequestBodyModelQuota {
	s.PeriodType = &v
	return s
}

func (s *CreateManagedAgentRequestBodyModelQuota) SetUsageLimit(v int64) *CreateManagedAgentRequestBodyModelQuota {
	s.UsageLimit = &v
	return s
}

func (s *CreateManagedAgentRequestBodyModelQuota) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyNetwork struct {
	// The public network access configuration.
	AccessInternet *CreateManagedAgentRequestBodyNetworkAccessInternet `json:"accessInternet,omitempty" xml:"accessInternet,omitempty" type:"Struct"`
	// The VPC access configuration.
	AccessVpc *CreateManagedAgentRequestBodyNetworkAccessVpc `json:"accessVpc,omitempty" xml:"accessVpc,omitempty" type:"Struct"`
}

func (s CreateManagedAgentRequestBodyNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyNetwork) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyNetwork) GetAccessInternet() *CreateManagedAgentRequestBodyNetworkAccessInternet {
	return s.AccessInternet
}

func (s *CreateManagedAgentRequestBodyNetwork) GetAccessVpc() *CreateManagedAgentRequestBodyNetworkAccessVpc {
	return s.AccessVpc
}

func (s *CreateManagedAgentRequestBodyNetwork) SetAccessInternet(v *CreateManagedAgentRequestBodyNetworkAccessInternet) *CreateManagedAgentRequestBodyNetwork {
	s.AccessInternet = v
	return s
}

func (s *CreateManagedAgentRequestBodyNetwork) SetAccessVpc(v *CreateManagedAgentRequestBodyNetworkAccessVpc) *CreateManagedAgentRequestBodyNetwork {
	s.AccessVpc = v
	return s
}

func (s *CreateManagedAgentRequestBodyNetwork) Validate() error {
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

type CreateManagedAgentRequestBodyNetworkAccessInternet struct {
	// Specifies whether to allow access to the Internet.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentRequestBodyNetworkAccessInternet) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyNetworkAccessInternet) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyNetworkAccessInternet) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyNetworkAccessInternet) SetEnabled(v bool) *CreateManagedAgentRequestBodyNetworkAccessInternet {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyNetworkAccessInternet) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyNetworkAccessVpc struct {
	// Specifies whether to allow access to the VPC.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateManagedAgentRequestBodyNetworkAccessVpc) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyNetworkAccessVpc) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyNetworkAccessVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyNetworkAccessVpc) SetEnabled(v bool) *CreateManagedAgentRequestBodyNetworkAccessVpc {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyNetworkAccessVpc) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyOssMounts struct {
	// The name of the OSS bucket. This parameter is required for each mount item and is validated by the backend.
	//
	// example:
	//
	// bucket-001
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets must not be duplicated or form parent-child overrides, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/oss/datasets
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The non-empty relative object directory prefix in the bucket. This parameter is required for each mount item.
	//
	// example:
	//
	// datasets
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether to mount the directory in read-only mode. Default value: false.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s CreateManagedAgentRequestBodyOssMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyOssMounts) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyOssMounts) GetBucketName() *string {
	return s.BucketName
}

func (s *CreateManagedAgentRequestBodyOssMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateManagedAgentRequestBodyOssMounts) GetPath() *string {
	return s.Path
}

func (s *CreateManagedAgentRequestBodyOssMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateManagedAgentRequestBodyOssMounts) SetBucketName(v string) *CreateManagedAgentRequestBodyOssMounts {
	s.BucketName = &v
	return s
}

func (s *CreateManagedAgentRequestBodyOssMounts) SetMountPath(v string) *CreateManagedAgentRequestBodyOssMounts {
	s.MountPath = &v
	return s
}

func (s *CreateManagedAgentRequestBodyOssMounts) SetPath(v string) *CreateManagedAgentRequestBodyOssMounts {
	s.Path = &v
	return s
}

func (s *CreateManagedAgentRequestBodyOssMounts) SetReadOnly(v bool) *CreateManagedAgentRequestBodyOssMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateManagedAgentRequestBodyOssMounts) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyPromptVariables struct {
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

func (s CreateManagedAgentRequestBodyPromptVariables) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyPromptVariables) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyPromptVariables) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *CreateManagedAgentRequestBodyPromptVariables) GetDescription() *string {
	return s.Description
}

func (s *CreateManagedAgentRequestBodyPromptVariables) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBodyPromptVariables) SetDefaultValue(v string) *CreateManagedAgentRequestBodyPromptVariables {
	s.DefaultValue = &v
	return s
}

func (s *CreateManagedAgentRequestBodyPromptVariables) SetDescription(v string) *CreateManagedAgentRequestBodyPromptVariables {
	s.Description = &v
	return s
}

func (s *CreateManagedAgentRequestBodyPromptVariables) SetName(v string) *CreateManagedAgentRequestBodyPromptVariables {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBodyPromptVariables) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyRuntime struct {
	// The compute configuration.
	//
	// This parameter is required.
	Compute *CreateManagedAgentRequestBodyRuntimeCompute `json:"compute,omitempty" xml:"compute,omitempty" type:"Struct"`
	// The elasticity and session configuration. Omitted fields use default values. To retain the original policy during an update, submit the complete hpa object or omit the entire runtime object.
	Hpa *CreateManagedAgentRequestBodyRuntimeHpa `json:"hpa,omitempty" xml:"hpa,omitempty" type:"Struct"`
	// The session policy configuration.
	//
	// This parameter is required.
	SessionPolicy *CreateManagedAgentRequestBodyRuntimeSessionPolicy `json:"sessionPolicy,omitempty" xml:"sessionPolicy,omitempty" type:"Struct"`
}

func (s CreateManagedAgentRequestBodyRuntime) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyRuntime) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyRuntime) GetCompute() *CreateManagedAgentRequestBodyRuntimeCompute {
	return s.Compute
}

func (s *CreateManagedAgentRequestBodyRuntime) GetHpa() *CreateManagedAgentRequestBodyRuntimeHpa {
	return s.Hpa
}

func (s *CreateManagedAgentRequestBodyRuntime) GetSessionPolicy() *CreateManagedAgentRequestBodyRuntimeSessionPolicy {
	return s.SessionPolicy
}

func (s *CreateManagedAgentRequestBodyRuntime) SetCompute(v *CreateManagedAgentRequestBodyRuntimeCompute) *CreateManagedAgentRequestBodyRuntime {
	s.Compute = v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntime) SetHpa(v *CreateManagedAgentRequestBodyRuntimeHpa) *CreateManagedAgentRequestBodyRuntime {
	s.Hpa = v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntime) SetSessionPolicy(v *CreateManagedAgentRequestBodyRuntimeSessionPolicy) *CreateManagedAgentRequestBodyRuntime {
	s.SessionPolicy = v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntime) Validate() error {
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

type CreateManagedAgentRequestBodyRuntimeCompute struct {
	// The compute specifications.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	ComputeClass *string `json:"computeClass,omitempty" xml:"computeClass,omitempty"`
}

func (s CreateManagedAgentRequestBodyRuntimeCompute) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyRuntimeCompute) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyRuntimeCompute) GetComputeClass() *string {
	return s.ComputeClass
}

func (s *CreateManagedAgentRequestBodyRuntimeCompute) SetComputeClass(v string) *CreateManagedAgentRequestBodyRuntimeCompute {
	s.ComputeClass = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeCompute) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyRuntimeHpa struct {
	// Specifies whether to enable elastic scaling. Default value: false.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The maximum number of concurrent sessions allowed per instance. Valid values: 1 to 20. Default value: 20.
	//
	// example:
	//
	// 20
	MaxConcurrentSessionsPerSandbox *int32 `json:"maxConcurrentSessionsPerSandbox,omitempty" xml:"maxConcurrentSessionsPerSandbox,omitempty"`
	// The maximum number of instances. Valid values: 0 to 100. Default value: 10. The value cannot be less than minSandboxCount.
	//
	// example:
	//
	// 3
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// The minimum number of instances. Valid values: 0 to 100. Default value: 1. The value cannot be greater than maxSandboxCount.
	//
	// example:
	//
	// 1
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
	// The maximum idle time for a session, in seconds. Valid values: 60 to 86400. Default value: 600.
	//
	// example:
	//
	// 3600
	SessionTtlSeconds *int32 `json:"sessionTtlSeconds,omitempty" xml:"sessionTtlSeconds,omitempty"`
}

func (s CreateManagedAgentRequestBodyRuntimeHpa) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyRuntimeHpa) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) GetMaxConcurrentSessionsPerSandbox() *int32 {
	return s.MaxConcurrentSessionsPerSandbox
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) GetSessionTtlSeconds() *int32 {
	return s.SessionTtlSeconds
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) SetEnabled(v bool) *CreateManagedAgentRequestBodyRuntimeHpa {
	s.Enabled = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) SetMaxConcurrentSessionsPerSandbox(v int32) *CreateManagedAgentRequestBodyRuntimeHpa {
	s.MaxConcurrentSessionsPerSandbox = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) SetMaxSandboxCount(v int32) *CreateManagedAgentRequestBodyRuntimeHpa {
	s.MaxSandboxCount = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) SetMinSandboxCount(v int32) *CreateManagedAgentRequestBodyRuntimeHpa {
	s.MinSandboxCount = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) SetSessionTtlSeconds(v int32) *CreateManagedAgentRequestBodyRuntimeHpa {
	s.SessionTtlSeconds = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeHpa) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyRuntimeSessionPolicy struct {
	// The name of the request header for session identification. This parameter is required when type is set to ISOLATED_HEADER_FIELD and must be a valid HTTP request header name. Do not specify this parameter for other policies.
	//
	// example:
	//
	// X-Session-Id
	HeaderName *string `json:"headerName,omitempty" xml:"headerName,omitempty"`
	// The type of the session policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// DISABLED
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateManagedAgentRequestBodyRuntimeSessionPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyRuntimeSessionPolicy) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyRuntimeSessionPolicy) GetHeaderName() *string {
	return s.HeaderName
}

func (s *CreateManagedAgentRequestBodyRuntimeSessionPolicy) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentRequestBodyRuntimeSessionPolicy) SetHeaderName(v string) *CreateManagedAgentRequestBodyRuntimeSessionPolicy {
	s.HeaderName = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeSessionPolicy) SetType(v string) *CreateManagedAgentRequestBodyRuntimeSessionPolicy {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentRequestBodyRuntimeSessionPolicy) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodySkills struct {
	// The name of the skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The source type of the skill. REFERENCE references an AI Registry asset, and STATIC is statically provided with the deployment artifact.
	//
	// example:
	//
	// REFERENCE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The skill version field for backward compatibility with legacy requests. For new requests, use sourceType and versionSelector. Do not submit this field in combination with sourceType.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version selector for the skill reference. Supports LABEL for tags and VERSION for specific versions. If omitted, LABEL/latest is used. Selectors are not provided for STATIC sources.
	VersionSelector *CreateManagedAgentRequestBodySkillsVersionSelector `json:"versionSelector,omitempty" xml:"versionSelector,omitempty" type:"Struct"`
}

func (s CreateManagedAgentRequestBodySkills) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodySkills) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodySkills) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBodySkills) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateManagedAgentRequestBodySkills) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentRequestBodySkills) GetVersionSelector() *CreateManagedAgentRequestBodySkillsVersionSelector {
	return s.VersionSelector
}

func (s *CreateManagedAgentRequestBodySkills) SetName(v string) *CreateManagedAgentRequestBodySkills {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBodySkills) SetSourceType(v string) *CreateManagedAgentRequestBodySkills {
	s.SourceType = &v
	return s
}

func (s *CreateManagedAgentRequestBodySkills) SetVersion(v string) *CreateManagedAgentRequestBodySkills {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentRequestBodySkills) SetVersionSelector(v *CreateManagedAgentRequestBodySkillsVersionSelector) *CreateManagedAgentRequestBodySkills {
	s.VersionSelector = v
	return s
}

func (s *CreateManagedAgentRequestBodySkills) Validate() error {
	if s.VersionSelector != nil {
		if err := s.VersionSelector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodySkillsVersionSelector struct {
	// The type of the version selector. LABEL selects by tag, and VERSION selects by specific version.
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

func (s CreateManagedAgentRequestBodySkillsVersionSelector) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodySkillsVersionSelector) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodySkillsVersionSelector) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentRequestBodySkillsVersionSelector) GetValue() *string {
	return s.Value
}

func (s *CreateManagedAgentRequestBodySkillsVersionSelector) SetType(v string) *CreateManagedAgentRequestBodySkillsVersionSelector {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentRequestBodySkillsVersionSelector) SetValue(v string) *CreateManagedAgentRequestBodySkillsVersionSelector {
	s.Value = &v
	return s
}

func (s *CreateManagedAgentRequestBodySkillsVersionSelector) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodySubAgents struct {
	// The instruction for the sub-agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// Please review the code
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
	Skills []*CreateManagedAgentRequestBodySubAgentsSkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
}

func (s CreateManagedAgentRequestBodySubAgents) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodySubAgents) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodySubAgents) GetInstruction() *string {
	return s.Instruction
}

func (s *CreateManagedAgentRequestBodySubAgents) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBodySubAgents) GetSkills() []*CreateManagedAgentRequestBodySubAgentsSkills {
	return s.Skills
}

func (s *CreateManagedAgentRequestBodySubAgents) SetInstruction(v string) *CreateManagedAgentRequestBodySubAgents {
	s.Instruction = &v
	return s
}

func (s *CreateManagedAgentRequestBodySubAgents) SetName(v string) *CreateManagedAgentRequestBodySubAgents {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBodySubAgents) SetSkills(v []*CreateManagedAgentRequestBodySubAgentsSkills) *CreateManagedAgentRequestBodySubAgents {
	s.Skills = v
	return s
}

func (s *CreateManagedAgentRequestBodySubAgents) Validate() error {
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

type CreateManagedAgentRequestBodySubAgentsSkills struct {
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

func (s CreateManagedAgentRequestBodySubAgentsSkills) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodySubAgentsSkills) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodySubAgentsSkills) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBodySubAgentsSkills) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentRequestBodySubAgentsSkills) SetName(v string) *CreateManagedAgentRequestBodySubAgentsSkills {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBodySubAgentsSkills) SetVersion(v string) *CreateManagedAgentRequestBodySubAgentsSkills {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentRequestBodySubAgentsSkills) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyTemplate struct {
	// The AI Registry template configuration.
	AiRegistry *CreateManagedAgentRequestBodyTemplateAiRegistry `json:"aiRegistry,omitempty" xml:"aiRegistry,omitempty" type:"Struct"`
}

func (s CreateManagedAgentRequestBodyTemplate) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyTemplate) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyTemplate) GetAiRegistry() *CreateManagedAgentRequestBodyTemplateAiRegistry {
	return s.AiRegistry
}

func (s *CreateManagedAgentRequestBodyTemplate) SetAiRegistry(v *CreateManagedAgentRequestBodyTemplateAiRegistry) *CreateManagedAgentRequestBodyTemplate {
	s.AiRegistry = v
	return s
}

func (s *CreateManagedAgentRequestBodyTemplate) Validate() error {
	if s.AiRegistry != nil {
		if err := s.AiRegistry.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedAgentRequestBodyTemplateAiRegistry struct {
	// The name of the template in the AI Registry.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-review-template
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The version of the template in the AI Registry.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s CreateManagedAgentRequestBodyTemplateAiRegistry) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyTemplateAiRegistry) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyTemplateAiRegistry) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBodyTemplateAiRegistry) GetVersion() *string {
	return s.Version
}

func (s *CreateManagedAgentRequestBodyTemplateAiRegistry) SetName(v string) *CreateManagedAgentRequestBodyTemplateAiRegistry {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBodyTemplateAiRegistry) SetVersion(v string) *CreateManagedAgentRequestBodyTemplateAiRegistry {
	s.Version = &v
	return s
}

func (s *CreateManagedAgentRequestBodyTemplateAiRegistry) Validate() error {
	return dara.Validate(s)
}

type CreateManagedAgentRequestBodyTools struct {
	// The tool name.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-reviewer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The tool type.
	//
	// This parameter is required.
	//
	// example:
	//
	// MCP
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateManagedAgentRequestBodyTools) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedAgentRequestBodyTools) GoString() string {
	return s.String()
}

func (s *CreateManagedAgentRequestBodyTools) GetName() *string {
	return s.Name
}

func (s *CreateManagedAgentRequestBodyTools) GetType() *string {
	return s.Type
}

func (s *CreateManagedAgentRequestBodyTools) SetName(v string) *CreateManagedAgentRequestBodyTools {
	s.Name = &v
	return s
}

func (s *CreateManagedAgentRequestBodyTools) SetType(v string) *CreateManagedAgentRequestBodyTools {
	s.Type = &v
	return s
}

func (s *CreateManagedAgentRequestBodyTools) Validate() error {
	return dara.Validate(s)
}
