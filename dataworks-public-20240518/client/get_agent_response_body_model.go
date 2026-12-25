// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgent(v *GetAgentResponseBodyAgent) *GetAgentResponseBody
	GetAgent() *GetAgentResponseBodyAgent
	SetRequestId(v string) *GetAgentResponseBody
	GetRequestId() *string
}

type GetAgentResponseBody struct {
	// The details of the agent.
	Agent *GetAgentResponseBodyAgent `json:"Agent,omitempty" xml:"Agent,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 824F80BA-1778-5D8A-BAFF-668A4D9C4CC7
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBody) GetAgent() *GetAgentResponseBodyAgent {
	return s.Agent
}

func (s *GetAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentResponseBody) SetAgent(v *GetAgentResponseBodyAgent) *GetAgentResponseBody {
	s.Agent = v
	return s
}

func (s *GetAgentResponseBody) SetRequestId(v string) *GetAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentResponseBody) Validate() error {
	if s.Agent != nil {
		if err := s.Agent.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentResponseBodyAgent struct {
	// The definition version read in this request. When updating the current definition, use this value as the ExpectedVersion parameter of UpdateAgent to prevent overwriting new versions submitted by other callers. The version read from a historical snapshot does not represent the current version.
	//
	// example:
	//
	// 2
	AgentVersion *int32 `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	// The list of callable sub-agents.
	CallableAgents []*GetAgentResponseBodyAgentCallableAgents `json:"CallableAgents,omitempty" xml:"CallableAgents,omitempty" type:"Repeated"`
	// The ID of the creator.
	//
	// example:
	//
	// 123456
	CreatorId *string `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// **The description.**
	//
	// example:
	//
	// Data analytics assistant
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// **The display name.**
	//
	// example:
	//
	// My assistant
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The workspace environment variables configured for this version. This field may not be returned if no variables are configured. Both keys and values are strings. Variables are stored in plaintext. Do not store secrets or other sensitive information.
	//
	// example:
	//
	// {"reportMode":"compact"}
	EnvVars map[string]*string `json:"EnvVars,omitempty" xml:"EnvVars,omitempty"`
	// The expert suites associated with the agent definition, including fixed integer revision numbers or version selection policies. Official resources continue to use PackageVersion to indicate the artifact version.
	ExpertSuites []*GetAgentResponseBodyAgentExpertSuites `json:"ExpertSuites,omitempty" xml:"ExpertSuites,omitempty" type:"Repeated"`
	// The creation time (millisecond timestamp).
	//
	// example:
	//
	// 1780555634000
	GmtCreateTime *int64 `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The last modified time (millisecond timestamp).
	//
	// example:
	//
	// 1780555634000
	GmtModifiedTime *int64 `json:"GmtModifiedTime,omitempty" xml:"GmtModifiedTime,omitempty"`
	// The normalized default values for the agent. Sessions and single-turn prompts can override these values by field.
	InitialConfigOptions *GetAgentResponseBodyAgentInitialConfigOptions `json:"InitialConfigOptions,omitempty" xml:"InitialConfigOptions,omitempty" type:"Struct"`
	// **The extended metadata.**
	//
	// example:
	//
	// {}
	Metadata map[string]interface{} `json:"Metadata,omitempty" xml:"Metadata,omitempty"`
	// **The model configuration.**
	Model *GetAgentResponseBodyAgentModel `json:"Model,omitempty" xml:"Model,omitempty" type:"Struct"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 123456
	ModifierId *string `json:"ModifierId,omitempty" xml:"ModifierId,omitempty"`
	// **The agent name.**
	//
	// example:
	//
	// my-agent
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The environment dependencies required for runtime.
	RequiredRuntime []*string `json:"RequiredRuntime,omitempty" xml:"RequiredRuntime,omitempty" type:"Repeated"`
	// The list of skills.
	Skills []*GetAgentResponseBodyAgentSkills `json:"Skills,omitempty" xml:"Skills,omitempty" type:"Repeated"`
	// **The system prompt.**
	//
	// example:
	//
	// You are a data analytics assistant.
	SystemPrompt *string `json:"SystemPrompt,omitempty" xml:"SystemPrompt,omitempty"`
	// **The list of tools.**
	Tools []*GetAgentResponseBodyAgentTools `json:"Tools,omitempty" xml:"Tools,omitempty" type:"Repeated"`
	// **The visibility level.**
	//
	// example:
	//
	// TENANT
	Visibility *string `json:"Visibility,omitempty" xml:"Visibility,omitempty"`
	// The visibility scope.
	VisibilityScope *GetAgentResponseBodyAgentVisibilityScope `json:"VisibilityScope,omitempty" xml:"VisibilityScope,omitempty" type:"Struct"`
}

func (s GetAgentResponseBodyAgent) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgent) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgent) GetAgentVersion() *int32 {
	return s.AgentVersion
}

func (s *GetAgentResponseBodyAgent) GetCallableAgents() []*GetAgentResponseBodyAgentCallableAgents {
	return s.CallableAgents
}

func (s *GetAgentResponseBodyAgent) GetCreatorId() *string {
	return s.CreatorId
}

func (s *GetAgentResponseBodyAgent) GetDescription() *string {
	return s.Description
}

func (s *GetAgentResponseBodyAgent) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetAgentResponseBodyAgent) GetEnvVars() map[string]*string {
	return s.EnvVars
}

func (s *GetAgentResponseBodyAgent) GetExpertSuites() []*GetAgentResponseBodyAgentExpertSuites {
	return s.ExpertSuites
}

func (s *GetAgentResponseBodyAgent) GetGmtCreateTime() *int64 {
	return s.GmtCreateTime
}

func (s *GetAgentResponseBodyAgent) GetGmtModifiedTime() *int64 {
	return s.GmtModifiedTime
}

func (s *GetAgentResponseBodyAgent) GetInitialConfigOptions() *GetAgentResponseBodyAgentInitialConfigOptions {
	return s.InitialConfigOptions
}

func (s *GetAgentResponseBodyAgent) GetMetadata() map[string]interface{} {
	return s.Metadata
}

func (s *GetAgentResponseBodyAgent) GetModel() *GetAgentResponseBodyAgentModel {
	return s.Model
}

func (s *GetAgentResponseBodyAgent) GetModifierId() *string {
	return s.ModifierId
}

func (s *GetAgentResponseBodyAgent) GetName() *string {
	return s.Name
}

func (s *GetAgentResponseBodyAgent) GetRequiredRuntime() []*string {
	return s.RequiredRuntime
}

func (s *GetAgentResponseBodyAgent) GetSkills() []*GetAgentResponseBodyAgentSkills {
	return s.Skills
}

func (s *GetAgentResponseBodyAgent) GetSystemPrompt() *string {
	return s.SystemPrompt
}

func (s *GetAgentResponseBodyAgent) GetTools() []*GetAgentResponseBodyAgentTools {
	return s.Tools
}

func (s *GetAgentResponseBodyAgent) GetVisibility() *string {
	return s.Visibility
}

func (s *GetAgentResponseBodyAgent) GetVisibilityScope() *GetAgentResponseBodyAgentVisibilityScope {
	return s.VisibilityScope
}

func (s *GetAgentResponseBodyAgent) SetAgentVersion(v int32) *GetAgentResponseBodyAgent {
	s.AgentVersion = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetCallableAgents(v []*GetAgentResponseBodyAgentCallableAgents) *GetAgentResponseBodyAgent {
	s.CallableAgents = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetCreatorId(v string) *GetAgentResponseBodyAgent {
	s.CreatorId = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetDescription(v string) *GetAgentResponseBodyAgent {
	s.Description = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetDisplayName(v string) *GetAgentResponseBodyAgent {
	s.DisplayName = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetEnvVars(v map[string]*string) *GetAgentResponseBodyAgent {
	s.EnvVars = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetExpertSuites(v []*GetAgentResponseBodyAgentExpertSuites) *GetAgentResponseBodyAgent {
	s.ExpertSuites = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetGmtCreateTime(v int64) *GetAgentResponseBodyAgent {
	s.GmtCreateTime = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetGmtModifiedTime(v int64) *GetAgentResponseBodyAgent {
	s.GmtModifiedTime = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetInitialConfigOptions(v *GetAgentResponseBodyAgentInitialConfigOptions) *GetAgentResponseBodyAgent {
	s.InitialConfigOptions = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetMetadata(v map[string]interface{}) *GetAgentResponseBodyAgent {
	s.Metadata = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetModel(v *GetAgentResponseBodyAgentModel) *GetAgentResponseBodyAgent {
	s.Model = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetModifierId(v string) *GetAgentResponseBodyAgent {
	s.ModifierId = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetName(v string) *GetAgentResponseBodyAgent {
	s.Name = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetRequiredRuntime(v []*string) *GetAgentResponseBodyAgent {
	s.RequiredRuntime = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetSkills(v []*GetAgentResponseBodyAgentSkills) *GetAgentResponseBodyAgent {
	s.Skills = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetSystemPrompt(v string) *GetAgentResponseBodyAgent {
	s.SystemPrompt = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetTools(v []*GetAgentResponseBodyAgentTools) *GetAgentResponseBodyAgent {
	s.Tools = v
	return s
}

func (s *GetAgentResponseBodyAgent) SetVisibility(v string) *GetAgentResponseBodyAgent {
	s.Visibility = &v
	return s
}

func (s *GetAgentResponseBodyAgent) SetVisibilityScope(v *GetAgentResponseBodyAgentVisibilityScope) *GetAgentResponseBodyAgent {
	s.VisibilityScope = v
	return s
}

func (s *GetAgentResponseBodyAgent) Validate() error {
	if s.CallableAgents != nil {
		for _, item := range s.CallableAgents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ExpertSuites != nil {
		for _, item := range s.ExpertSuites {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.InitialConfigOptions != nil {
		if err := s.InitialConfigOptions.Validate(); err != nil {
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
	if s.Tools != nil {
		for _, item := range s.Tools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.VisibilityScope != nil {
		if err := s.VisibilityScope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentResponseBodyAgentCallableAgents struct {
	// The sub-agent display name.
	//
	// example:
	//
	// Sub-assistant
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The sub-agent name.
	//
	// example:
	//
	// sub-agent
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The sub-agent source.
	//
	// example:
	//
	// custom
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The sub-agent version number.
	//
	// example:
	//
	// 1
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetAgentResponseBodyAgentCallableAgents) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgentCallableAgents) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgentCallableAgents) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetAgentResponseBodyAgentCallableAgents) GetName() *string {
	return s.Name
}

func (s *GetAgentResponseBodyAgentCallableAgents) GetSource() *string {
	return s.Source
}

func (s *GetAgentResponseBodyAgentCallableAgents) GetVersion() *int32 {
	return s.Version
}

func (s *GetAgentResponseBodyAgentCallableAgents) SetDisplayName(v string) *GetAgentResponseBodyAgentCallableAgents {
	s.DisplayName = &v
	return s
}

func (s *GetAgentResponseBodyAgentCallableAgents) SetName(v string) *GetAgentResponseBodyAgentCallableAgents {
	s.Name = &v
	return s
}

func (s *GetAgentResponseBodyAgentCallableAgents) SetSource(v string) *GetAgentResponseBodyAgentCallableAgents {
	s.Source = &v
	return s
}

func (s *GetAgentResponseBodyAgentCallableAgents) SetVersion(v int32) *GetAgentResponseBodyAgentCallableAgents {
	s.Version = &v
	return s
}

func (s *GetAgentResponseBodyAgentCallableAgents) Validate() error {
	return dara.Validate(s)
}

type GetAgentResponseBodyAgentExpertSuites struct {
	// If the suite is deleted, the published snapshot is missing, or the caller does not have permission to view it, the suite summary is not returned, and only the ID and version number are retained.
	//
	// example:
	//
	// Data analytics expert capability set
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The display name of the bound version.
	//
	// example:
	//
	// Data analytics expert suite
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The suite name of the bound version.
	//
	// example:
	//
	// analysis-suite
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Returns the fixed official artifact version when explicitly querying a published version of the agent. Not returned when querying a draft or a custom suite.
	//
	// example:
	//
	// 0.1.0.202610211408
	PackageVersion *string `json:"PackageVersion,omitempty" xml:"PackageVersion,omitempty"`
	// An optional suite summary field. Not returned by current new DataAgent applications. A missing value does not indicate version 0. This field cannot be used as the Version parameter for UpdateAgent and must be omitted during write-back. For the fixed version of an official artifact, read PackageVersion.
	//
	// example:
	//
	// 1.2.0
	SemanticVersion *string `json:"SemanticVersion,omitempty" xml:"SemanticVersion,omitempty"`
	// OFFICIAL indicates an official catalog resource. Omitted or DB indicates a personal or enterprise resource.
	//
	// example:
	//
	// OFFICIAL
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The expert suite ID.
	//
	// example:
	//
	// suite_example
	SuiteId *string `json:"SuiteId,omitempty" xml:"SuiteId,omitempty"`
	// Returned only for personal or enterprise suites when a fixed integer version is explicitly specified. Not returned for official suites. An unreturned value does not mean 0. If the SDK initializes the default integer to 0, it must be omitted during write-back. For official items, only Source and SuiteId are written back. Do not pass Version, VersionSelector, SemanticVersion, or PackageVersion.
	//
	// example:
	//
	// 3
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
	// Returned only for personal or enterprise resources to indicate the saved version selection policy. This parameter is mutually exclusive with the fixed integer Version and does not represent the specific revision actually loaded in a session. Not returned for official resources.
	//
	// example:
	//
	// ^1.2.3
	VersionSelector *string `json:"VersionSelector,omitempty" xml:"VersionSelector,omitempty"`
}

func (s GetAgentResponseBodyAgentExpertSuites) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgentExpertSuites) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetDescription() *string {
	return s.Description
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetName() *string {
	return s.Name
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetPackageVersion() *string {
	return s.PackageVersion
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetSemanticVersion() *string {
	return s.SemanticVersion
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetSource() *string {
	return s.Source
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetSuiteId() *string {
	return s.SuiteId
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetVersion() *int32 {
	return s.Version
}

func (s *GetAgentResponseBodyAgentExpertSuites) GetVersionSelector() *string {
	return s.VersionSelector
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetDescription(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.Description = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetDisplayName(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.DisplayName = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetName(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.Name = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetPackageVersion(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.PackageVersion = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetSemanticVersion(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.SemanticVersion = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetSource(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.Source = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetSuiteId(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.SuiteId = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetVersion(v int32) *GetAgentResponseBodyAgentExpertSuites {
	s.Version = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) SetVersionSelector(v string) *GetAgentResponseBodyAgentExpertSuites {
	s.VersionSelector = &v
	return s
}

func (s *GetAgentResponseBodyAgentExpertSuites) Validate() error {
	return dara.Validate(s)
}

type GetAgentResponseBodyAgentInitialConfigOptions struct {
	// The default execution mode.
	//
	// example:
	//
	// plan
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The default model identifier.
	//
	// example:
	//
	// qwen4-max
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The default reasoning effort.
	//
	// example:
	//
	// high
	ReasoningEffort *string `json:"ReasoningEffort,omitempty" xml:"ReasoningEffort,omitempty"`
}

func (s GetAgentResponseBodyAgentInitialConfigOptions) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgentInitialConfigOptions) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgentInitialConfigOptions) GetMode() *string {
	return s.Mode
}

func (s *GetAgentResponseBodyAgentInitialConfigOptions) GetModel() *string {
	return s.Model
}

func (s *GetAgentResponseBodyAgentInitialConfigOptions) GetReasoningEffort() *string {
	return s.ReasoningEffort
}

func (s *GetAgentResponseBodyAgentInitialConfigOptions) SetMode(v string) *GetAgentResponseBodyAgentInitialConfigOptions {
	s.Mode = &v
	return s
}

func (s *GetAgentResponseBodyAgentInitialConfigOptions) SetModel(v string) *GetAgentResponseBodyAgentInitialConfigOptions {
	s.Model = &v
	return s
}

func (s *GetAgentResponseBodyAgentInitialConfigOptions) SetReasoningEffort(v string) *GetAgentResponseBodyAgentInitialConfigOptions {
	s.ReasoningEffort = &v
	return s
}

func (s *GetAgentResponseBodyAgentInitialConfigOptions) Validate() error {
	return dara.Validate(s)
}

type GetAgentResponseBodyAgentModel struct {
	// The additional configuration for the model.
	//
	// example:
	//
	// {}
	Config map[string]interface{} `json:"Config,omitempty" xml:"Config,omitempty"`
	// The maximum number of output tokens per request.
	//
	// example:
	//
	// 8192
	MaxTokens *int32 `json:"MaxTokens,omitempty" xml:"MaxTokens,omitempty"`
	// The model name.
	//
	// example:
	//
	// qwen3-max
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// Indicates whether streaming output is enabled.
	//
	// example:
	//
	// true
	Stream *bool `json:"Stream,omitempty" xml:"Stream,omitempty"`
	// The sampling temperature.
	//
	// example:
	//
	// 1
	Temperature *float64 `json:"Temperature,omitempty" xml:"Temperature,omitempty"`
	// The top-P value for nucleus sampling.
	//
	// example:
	//
	// 1
	TopP *float64 `json:"TopP,omitempty" xml:"TopP,omitempty"`
}

func (s GetAgentResponseBodyAgentModel) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgentModel) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgentModel) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *GetAgentResponseBodyAgentModel) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *GetAgentResponseBodyAgentModel) GetModelName() *string {
	return s.ModelName
}

func (s *GetAgentResponseBodyAgentModel) GetStream() *bool {
	return s.Stream
}

func (s *GetAgentResponseBodyAgentModel) GetTemperature() *float64 {
	return s.Temperature
}

func (s *GetAgentResponseBodyAgentModel) GetTopP() *float64 {
	return s.TopP
}

func (s *GetAgentResponseBodyAgentModel) SetConfig(v map[string]interface{}) *GetAgentResponseBodyAgentModel {
	s.Config = v
	return s
}

func (s *GetAgentResponseBodyAgentModel) SetMaxTokens(v int32) *GetAgentResponseBodyAgentModel {
	s.MaxTokens = &v
	return s
}

func (s *GetAgentResponseBodyAgentModel) SetModelName(v string) *GetAgentResponseBodyAgentModel {
	s.ModelName = &v
	return s
}

func (s *GetAgentResponseBodyAgentModel) SetStream(v bool) *GetAgentResponseBodyAgentModel {
	s.Stream = &v
	return s
}

func (s *GetAgentResponseBodyAgentModel) SetTemperature(v float64) *GetAgentResponseBodyAgentModel {
	s.Temperature = &v
	return s
}

func (s *GetAgentResponseBodyAgentModel) SetTopP(v float64) *GetAgentResponseBodyAgentModel {
	s.TopP = &v
	return s
}

func (s *GetAgentResponseBodyAgentModel) Validate() error {
	return dara.Validate(s)
}

type GetAgentResponseBodyAgentSkills struct {
	// The skill name.
	//
	// example:
	//
	// my-skill
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Returns the fixed official artifact version when querying a published snapshot by specifying AgentVersion. Not returned when querying a draft or a custom skill.
	//
	// example:
	//
	// 0.6.0.202608201110
	PackageVersion *string `json:"PackageVersion,omitempty" xml:"PackageVersion,omitempty"`
	// The official skill ID.
	//
	// example:
	//
	// dataworks-semantic
	SkillId *string `json:"SkillId,omitempty" xml:"SkillId,omitempty"`
	// OFFICIAL indicates an official catalog resource. Omitted or DB indicates an existing personal or enterprise resource.
	//
	// example:
	//
	// OFFICIAL
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The skill version number.
	//
	// example:
	//
	// 1
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
	// Returned only for personal or enterprise resources to indicate the saved version selection policy. This parameter is mutually exclusive with the fixed integer Version and does not represent the specific revision actually loaded in a session. Not returned for official resources.
	//
	// example:
	//
	// ^1.2.3
	VersionSelector *string `json:"VersionSelector,omitempty" xml:"VersionSelector,omitempty"`
}

func (s GetAgentResponseBodyAgentSkills) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgentSkills) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgentSkills) GetName() *string {
	return s.Name
}

func (s *GetAgentResponseBodyAgentSkills) GetPackageVersion() *string {
	return s.PackageVersion
}

func (s *GetAgentResponseBodyAgentSkills) GetSkillId() *string {
	return s.SkillId
}

func (s *GetAgentResponseBodyAgentSkills) GetSource() *string {
	return s.Source
}

func (s *GetAgentResponseBodyAgentSkills) GetVersion() *int32 {
	return s.Version
}

func (s *GetAgentResponseBodyAgentSkills) GetVersionSelector() *string {
	return s.VersionSelector
}

func (s *GetAgentResponseBodyAgentSkills) SetName(v string) *GetAgentResponseBodyAgentSkills {
	s.Name = &v
	return s
}

func (s *GetAgentResponseBodyAgentSkills) SetPackageVersion(v string) *GetAgentResponseBodyAgentSkills {
	s.PackageVersion = &v
	return s
}

func (s *GetAgentResponseBodyAgentSkills) SetSkillId(v string) *GetAgentResponseBodyAgentSkills {
	s.SkillId = &v
	return s
}

func (s *GetAgentResponseBodyAgentSkills) SetSource(v string) *GetAgentResponseBodyAgentSkills {
	s.Source = &v
	return s
}

func (s *GetAgentResponseBodyAgentSkills) SetVersion(v int32) *GetAgentResponseBodyAgentSkills {
	s.Version = &v
	return s
}

func (s *GetAgentResponseBodyAgentSkills) SetVersionSelector(v string) *GetAgentResponseBodyAgentSkills {
	s.VersionSelector = &v
	return s
}

func (s *GetAgentResponseBodyAgentSkills) Validate() error {
	return dara.Validate(s)
}

type GetAgentResponseBodyAgentTools struct {
	// **The built-in tool name. Valid only when Kind is `builtin`.**
	//
	// example:
	//
	// builtin_sql
	BuiltinName *string `json:"BuiltinName,omitempty" xml:"BuiltinName,omitempty"`
	// **The tool type.**
	//
	// example:
	//
	// builtin
	Kind *string `json:"Kind,omitempty" xml:"Kind,omitempty"`
	// **The selected MCP tool items. Valid only when Kind is `mcp`.**
	McpItems []*string `json:"McpItems,omitempty" xml:"McpItems,omitempty" type:"Repeated"`
	// **The name of the associated MCP server. Valid only when Kind is `mcp`.**
	//
	// example:
	//
	// server-name
	McpServerName *string `json:"McpServerName,omitempty" xml:"McpServerName,omitempty"`
}

func (s GetAgentResponseBodyAgentTools) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgentTools) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgentTools) GetBuiltinName() *string {
	return s.BuiltinName
}

func (s *GetAgentResponseBodyAgentTools) GetKind() *string {
	return s.Kind
}

func (s *GetAgentResponseBodyAgentTools) GetMcpItems() []*string {
	return s.McpItems
}

func (s *GetAgentResponseBodyAgentTools) GetMcpServerName() *string {
	return s.McpServerName
}

func (s *GetAgentResponseBodyAgentTools) SetBuiltinName(v string) *GetAgentResponseBodyAgentTools {
	s.BuiltinName = &v
	return s
}

func (s *GetAgentResponseBodyAgentTools) SetKind(v string) *GetAgentResponseBodyAgentTools {
	s.Kind = &v
	return s
}

func (s *GetAgentResponseBodyAgentTools) SetMcpItems(v []*string) *GetAgentResponseBodyAgentTools {
	s.McpItems = v
	return s
}

func (s *GetAgentResponseBodyAgentTools) SetMcpServerName(v string) *GetAgentResponseBodyAgentTools {
	s.McpServerName = &v
	return s
}

func (s *GetAgentResponseBodyAgentTools) Validate() error {
	return dara.Validate(s)
}

type GetAgentResponseBodyAgentVisibilityScope struct {
	// The list of IDs of projects to which the agent is visible.
	ProjectIds []*string `json:"ProjectIds,omitempty" xml:"ProjectIds,omitempty" type:"Repeated"`
	// The list of IDs of users to whom the agent is visible.
	UserIds []*string `json:"UserIds,omitempty" xml:"UserIds,omitempty" type:"Repeated"`
}

func (s GetAgentResponseBodyAgentVisibilityScope) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBodyAgentVisibilityScope) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBodyAgentVisibilityScope) GetProjectIds() []*string {
	return s.ProjectIds
}

func (s *GetAgentResponseBodyAgentVisibilityScope) GetUserIds() []*string {
	return s.UserIds
}

func (s *GetAgentResponseBodyAgentVisibilityScope) SetProjectIds(v []*string) *GetAgentResponseBodyAgentVisibilityScope {
	s.ProjectIds = v
	return s
}

func (s *GetAgentResponseBodyAgentVisibilityScope) SetUserIds(v []*string) *GetAgentResponseBodyAgentVisibilityScope {
	s.UserIds = v
	return s
}

func (s *GetAgentResponseBodyAgentVisibilityScope) Validate() error {
	return dara.Validate(s)
}
