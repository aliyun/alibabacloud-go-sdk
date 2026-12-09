// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateExternalAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateExternalAgentRequestBody) *UpdateExternalAgentRequest
	GetBody() *UpdateExternalAgentRequestBody
	SetClientToken(v string) *UpdateExternalAgentRequest
	GetClientToken() *string
}

type UpdateExternalAgentRequest struct {
	// The request body.
	Body *UpdateExternalAgentRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The reserved query parameter. The backend does not currently provide idempotency guarantees for deduplication or restoration of original acceptance results based on this identifier.
	//
	// example:
	//
	// client-token-1
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateExternalAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequest) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequest) GetBody() *UpdateExternalAgentRequestBody {
	return s.Body
}

func (s *UpdateExternalAgentRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateExternalAgentRequest) SetBody(v *UpdateExternalAgentRequestBody) *UpdateExternalAgentRequest {
	s.Body = v
	return s
}

func (s *UpdateExternalAgentRequest) SetClientToken(v string) *UpdateExternalAgentRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateExternalAgentRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateExternalAgentRequestBody struct {
	// The managed runtime. If this parameter is omitted, the saved value is retained. An explicit null or empty string is rejected by business validation. After the saved value and the request are merged, both the operating system and the runtime must be specified.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// codex
	AdoptRuntime *string `json:"adoptRuntime,omitempty" xml:"adoptRuntime,omitempty"`
	// The description of the managed agent.
	//
	// example:
	//
	// A code review agent running in the user environment
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// If this parameter is not passed, the original binding is retained. When an object is passed, you must explicitly provide a non-null credentialReferences list, and the list is replaced in its entirety. An empty list or a null environment clears the binding. Empty objects and objects containing only common environment variables are invalid.
	Environment *UpdateExternalAgentRequestBodyEnvironment `json:"environment,omitempty" xml:"environment,omitempty" type:"Struct"`
	// The agent instruction, which is used to guide the behavior of the agent.
	//
	// example:
	//
	// You are a code review assistant
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The model configuration. This parameter is available only when modelSource is set to PLATFORM.
	Model *UpdateExternalAgentRequestBodyModel `json:"model,omitempty" xml:"model,omitempty" type:"Struct"`
	// The source of the model configuration. PLATFORM indicates that the platform parses and delivers the model configuration. RUNTIME indicates that the external runtime manages the model independently, and the model parameter cannot be passed at the same time. Valid values: PLATFORM (platform model) and RUNTIME (runtime model).
	//
	// example:
	//
	// PLATFORM
	ModelSource *string `json:"modelSource,omitempty" xml:"modelSource,omitempty"`
	// The name of the managed agent.
	//
	// example:
	//
	// my-external-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The managed operating system, which can be updated to linux-macos or windows. If this parameter is omitted, the saved value is retained. An explicit null or empty string is rejected by business validation.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// linux-macos
	OperatingSystem *string `json:"operatingSystem,omitempty" xml:"operatingSystem,omitempty"`
	// The list of skill configurations.
	Skills []*UpdateExternalAgentRequestBodySkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The agent template configuration.
	Template *UpdateExternalAgentRequestBodyTemplate `json:"template,omitempty" xml:"template,omitempty" type:"Struct"`
	// The list of tool configurations.
	Tools []*UpdateExternalAgentRequestBodyTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s UpdateExternalAgentRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBody) GetAdoptRuntime() *string {
	return s.AdoptRuntime
}

func (s *UpdateExternalAgentRequestBody) GetDescription() *string {
	return s.Description
}

func (s *UpdateExternalAgentRequestBody) GetEnvironment() *UpdateExternalAgentRequestBodyEnvironment {
	return s.Environment
}

func (s *UpdateExternalAgentRequestBody) GetInstruction() *string {
	return s.Instruction
}

func (s *UpdateExternalAgentRequestBody) GetModel() *UpdateExternalAgentRequestBodyModel {
	return s.Model
}

func (s *UpdateExternalAgentRequestBody) GetModelSource() *string {
	return s.ModelSource
}

func (s *UpdateExternalAgentRequestBody) GetName() *string {
	return s.Name
}

func (s *UpdateExternalAgentRequestBody) GetOperatingSystem() *string {
	return s.OperatingSystem
}

func (s *UpdateExternalAgentRequestBody) GetSkills() []*UpdateExternalAgentRequestBodySkills {
	return s.Skills
}

func (s *UpdateExternalAgentRequestBody) GetTemplate() *UpdateExternalAgentRequestBodyTemplate {
	return s.Template
}

func (s *UpdateExternalAgentRequestBody) GetTools() []*UpdateExternalAgentRequestBodyTools {
	return s.Tools
}

func (s *UpdateExternalAgentRequestBody) SetAdoptRuntime(v string) *UpdateExternalAgentRequestBody {
	s.AdoptRuntime = &v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetDescription(v string) *UpdateExternalAgentRequestBody {
	s.Description = &v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetEnvironment(v *UpdateExternalAgentRequestBodyEnvironment) *UpdateExternalAgentRequestBody {
	s.Environment = v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetInstruction(v string) *UpdateExternalAgentRequestBody {
	s.Instruction = &v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetModel(v *UpdateExternalAgentRequestBodyModel) *UpdateExternalAgentRequestBody {
	s.Model = v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetModelSource(v string) *UpdateExternalAgentRequestBody {
	s.ModelSource = &v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetName(v string) *UpdateExternalAgentRequestBody {
	s.Name = &v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetOperatingSystem(v string) *UpdateExternalAgentRequestBody {
	s.OperatingSystem = &v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetSkills(v []*UpdateExternalAgentRequestBodySkills) *UpdateExternalAgentRequestBody {
	s.Skills = v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetTemplate(v *UpdateExternalAgentRequestBodyTemplate) *UpdateExternalAgentRequestBody {
	s.Template = v
	return s
}

func (s *UpdateExternalAgentRequestBody) SetTools(v []*UpdateExternalAgentRequestBodyTools) *UpdateExternalAgentRequestBody {
	s.Tools = v
	return s
}

func (s *UpdateExternalAgentRequestBody) Validate() error {
	if s.Environment != nil {
		if err := s.Environment.Validate(); err != nil {
			return err
		}
	}
	if s.Model != nil {
		if err := s.Model.Validate(); err != nil {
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

type UpdateExternalAgentRequestBodyEnvironment struct {
	// When the environment object is passed, you must explicitly provide this list, and it cannot be null. The list is replaced in its entirety. If the environment parameter is not passed during an update, the original binding is retained. If an empty list is passed or the environment parameter is null, the binding is cleared. Pass only the credential ID, not the actual key.
	CredentialReferences []*UpdateExternalAgentRequestBodyEnvironmentCredentialReferences `json:"credentialReferences,omitempty" xml:"credentialReferences,omitempty" type:"Repeated"`
}

func (s UpdateExternalAgentRequestBodyEnvironment) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodyEnvironment) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodyEnvironment) GetCredentialReferences() []*UpdateExternalAgentRequestBodyEnvironmentCredentialReferences {
	return s.CredentialReferences
}

func (s *UpdateExternalAgentRequestBodyEnvironment) SetCredentialReferences(v []*UpdateExternalAgentRequestBodyEnvironmentCredentialReferences) *UpdateExternalAgentRequestBodyEnvironment {
	s.CredentialReferences = v
	return s
}

func (s *UpdateExternalAgentRequestBodyEnvironment) Validate() error {
	if s.CredentialReferences != nil {
		for _, item := range s.CredentialReferences {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateExternalAgentRequestBodyEnvironmentCredentialReferences struct {
	// This parameter is required when a credential reference item is passed and is validated by the backend.
	//
	// example:
	//
	// cred-example
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
}

func (s UpdateExternalAgentRequestBodyEnvironmentCredentialReferences) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodyEnvironmentCredentialReferences) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodyEnvironmentCredentialReferences) GetCredentialId() *string {
	return s.CredentialId
}

func (s *UpdateExternalAgentRequestBodyEnvironmentCredentialReferences) SetCredentialId(v string) *UpdateExternalAgentRequestBodyEnvironmentCredentialReferences {
	s.CredentialId = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyEnvironmentCredentialReferences) Validate() error {
	return dara.Validate(s)
}

type UpdateExternalAgentRequestBodyModel struct {
	// The model connection ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// mc-1
	ModelConnectionId *string `json:"modelConnectionId,omitempty" xml:"modelConnectionId,omitempty"`
	// The upstream model name.
	//
	// This parameter is required.
	//
	// example:
	//
	// qwen-max
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The model token quota configuration. If this parameter is not passed, no quota is configured.
	Quota *UpdateExternalAgentRequestBodyModelQuota `json:"quota,omitempty" xml:"quota,omitempty" type:"Struct"`
}

func (s UpdateExternalAgentRequestBodyModel) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodyModel) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodyModel) GetModelConnectionId() *string {
	return s.ModelConnectionId
}

func (s *UpdateExternalAgentRequestBodyModel) GetModelName() *string {
	return s.ModelName
}

func (s *UpdateExternalAgentRequestBodyModel) GetQuota() *UpdateExternalAgentRequestBodyModelQuota {
	return s.Quota
}

func (s *UpdateExternalAgentRequestBodyModel) SetModelConnectionId(v string) *UpdateExternalAgentRequestBodyModel {
	s.ModelConnectionId = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyModel) SetModelName(v string) *UpdateExternalAgentRequestBodyModel {
	s.ModelName = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyModel) SetQuota(v *UpdateExternalAgentRequestBodyModelQuota) *UpdateExternalAgentRequestBodyModel {
	s.Quota = v
	return s
}

func (s *UpdateExternalAgentRequestBodyModel) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateExternalAgentRequestBodyModelQuota struct {
	// Specifies whether to enable the token quota. Default value: true. If you set this parameter to false, the quota is disabled and existing quota rules are deleted.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The quota limit type. This parameter is required and validated by the backend when the quota is enabled. Fixed value: token.
	//
	// example:
	//
	// token
	LimitType *string `json:"limitType,omitempty" xml:"limitType,omitempty"`
	// The statistical period of the quota. This parameter is required and validated by the backend when the quota is enabled. Valid values: day (daily) and month (monthly).
	//
	// example:
	//
	// day
	PeriodType *string `json:"periodType,omitempty" xml:"periodType,omitempty"`
	// The maximum number of tokens allowed to be consumed in a single period. This parameter is required and validated by the backend when the quota is enabled. The value must be greater than 0.
	//
	// example:
	//
	// 1000000
	UsageLimit *int64 `json:"usageLimit,omitempty" xml:"usageLimit,omitempty"`
}

func (s UpdateExternalAgentRequestBodyModelQuota) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodyModelQuota) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodyModelQuota) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateExternalAgentRequestBodyModelQuota) GetLimitType() *string {
	return s.LimitType
}

func (s *UpdateExternalAgentRequestBodyModelQuota) GetPeriodType() *string {
	return s.PeriodType
}

func (s *UpdateExternalAgentRequestBodyModelQuota) GetUsageLimit() *int64 {
	return s.UsageLimit
}

func (s *UpdateExternalAgentRequestBodyModelQuota) SetEnabled(v bool) *UpdateExternalAgentRequestBodyModelQuota {
	s.Enabled = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyModelQuota) SetLimitType(v string) *UpdateExternalAgentRequestBodyModelQuota {
	s.LimitType = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyModelQuota) SetPeriodType(v string) *UpdateExternalAgentRequestBodyModelQuota {
	s.PeriodType = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyModelQuota) SetUsageLimit(v int64) *UpdateExternalAgentRequestBodyModelQuota {
	s.UsageLimit = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyModelQuota) Validate() error {
	return dara.Validate(s)
}

type UpdateExternalAgentRequestBodySkills struct {
	// The skill name.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The skill source type. Valid values: REFERENCE (references AI Registry) and STATIC (statically provided with the package).
	//
	// example:
	//
	// REFERENCE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The skill version field for compatibility with legacy requests. For new requests, use sourceType and versionSelector. Do not submit this parameter in combination with sourceType.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The skill reference version selector, which supports LABEL tags and specific VERSION numbers. If this parameter is omitted, LABEL/latest is used. Selectors are not provided for STATIC sources.
	VersionSelector *UpdateExternalAgentRequestBodySkillsVersionSelector `json:"versionSelector,omitempty" xml:"versionSelector,omitempty" type:"Struct"`
}

func (s UpdateExternalAgentRequestBodySkills) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodySkills) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodySkills) GetName() *string {
	return s.Name
}

func (s *UpdateExternalAgentRequestBodySkills) GetSourceType() *string {
	return s.SourceType
}

func (s *UpdateExternalAgentRequestBodySkills) GetVersion() *string {
	return s.Version
}

func (s *UpdateExternalAgentRequestBodySkills) GetVersionSelector() *UpdateExternalAgentRequestBodySkillsVersionSelector {
	return s.VersionSelector
}

func (s *UpdateExternalAgentRequestBodySkills) SetName(v string) *UpdateExternalAgentRequestBodySkills {
	s.Name = &v
	return s
}

func (s *UpdateExternalAgentRequestBodySkills) SetSourceType(v string) *UpdateExternalAgentRequestBodySkills {
	s.SourceType = &v
	return s
}

func (s *UpdateExternalAgentRequestBodySkills) SetVersion(v string) *UpdateExternalAgentRequestBodySkills {
	s.Version = &v
	return s
}

func (s *UpdateExternalAgentRequestBodySkills) SetVersionSelector(v *UpdateExternalAgentRequestBodySkillsVersionSelector) *UpdateExternalAgentRequestBodySkills {
	s.VersionSelector = v
	return s
}

func (s *UpdateExternalAgentRequestBodySkills) Validate() error {
	if s.VersionSelector != nil {
		if err := s.VersionSelector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateExternalAgentRequestBodySkillsVersionSelector struct {
	// The version selector type. Valid values: LABEL (by tag) and VERSION (by specific version).
	//
	// example:
	//
	// LABEL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The selector value. When the type is LABEL, the value is the tag name, such as latest. When the type is VERSION, the value is the specific version number.
	//
	// example:
	//
	// latest
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s UpdateExternalAgentRequestBodySkillsVersionSelector) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodySkillsVersionSelector) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodySkillsVersionSelector) GetType() *string {
	return s.Type
}

func (s *UpdateExternalAgentRequestBodySkillsVersionSelector) GetValue() *string {
	return s.Value
}

func (s *UpdateExternalAgentRequestBodySkillsVersionSelector) SetType(v string) *UpdateExternalAgentRequestBodySkillsVersionSelector {
	s.Type = &v
	return s
}

func (s *UpdateExternalAgentRequestBodySkillsVersionSelector) SetValue(v string) *UpdateExternalAgentRequestBodySkillsVersionSelector {
	s.Value = &v
	return s
}

func (s *UpdateExternalAgentRequestBodySkillsVersionSelector) Validate() error {
	return dara.Validate(s)
}

type UpdateExternalAgentRequestBodyTemplate struct {
	// The AI Registry template configuration.
	AiRegistry *UpdateExternalAgentRequestBodyTemplateAiRegistry `json:"aiRegistry,omitempty" xml:"aiRegistry,omitempty" type:"Struct"`
}

func (s UpdateExternalAgentRequestBodyTemplate) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodyTemplate) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodyTemplate) GetAiRegistry() *UpdateExternalAgentRequestBodyTemplateAiRegistry {
	return s.AiRegistry
}

func (s *UpdateExternalAgentRequestBodyTemplate) SetAiRegistry(v *UpdateExternalAgentRequestBodyTemplateAiRegistry) *UpdateExternalAgentRequestBodyTemplate {
	s.AiRegistry = v
	return s
}

func (s *UpdateExternalAgentRequestBodyTemplate) Validate() error {
	if s.AiRegistry != nil {
		if err := s.AiRegistry.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateExternalAgentRequestBodyTemplateAiRegistry struct {
	// The name of the template in AI Registry.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-review-template
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The version of the template in AI Registry.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s UpdateExternalAgentRequestBodyTemplateAiRegistry) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodyTemplateAiRegistry) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodyTemplateAiRegistry) GetName() *string {
	return s.Name
}

func (s *UpdateExternalAgentRequestBodyTemplateAiRegistry) GetVersion() *string {
	return s.Version
}

func (s *UpdateExternalAgentRequestBodyTemplateAiRegistry) SetName(v string) *UpdateExternalAgentRequestBodyTemplateAiRegistry {
	s.Name = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyTemplateAiRegistry) SetVersion(v string) *UpdateExternalAgentRequestBodyTemplateAiRegistry {
	s.Version = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyTemplateAiRegistry) Validate() error {
	return dara.Validate(s)
}

type UpdateExternalAgentRequestBodyTools struct {
	// The tool name.
	//
	// This parameter is required.
	//
	// example:
	//
	// code-reviewer
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The tool type. Valid values: MCP (MCP tool).
	//
	// This parameter is required.
	//
	// example:
	//
	// MCP
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateExternalAgentRequestBodyTools) String() string {
	return dara.Prettify(s)
}

func (s UpdateExternalAgentRequestBodyTools) GoString() string {
	return s.String()
}

func (s *UpdateExternalAgentRequestBodyTools) GetName() *string {
	return s.Name
}

func (s *UpdateExternalAgentRequestBodyTools) GetType() *string {
	return s.Type
}

func (s *UpdateExternalAgentRequestBodyTools) SetName(v string) *UpdateExternalAgentRequestBodyTools {
	s.Name = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyTools) SetType(v string) *UpdateExternalAgentRequestBodyTools {
	s.Type = &v
	return s
}

func (s *UpdateExternalAgentRequestBodyTools) Validate() error {
	return dara.Validate(s)
}
