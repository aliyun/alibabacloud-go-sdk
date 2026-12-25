// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallableAgents(v []*CreateAgentRequestCallableAgents) *CreateAgentRequest
	GetCallableAgents() []*CreateAgentRequestCallableAgents
	SetDescription(v string) *CreateAgentRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateAgentRequest
	GetDisplayName() *string
	SetEnvVars(v map[string]*string) *CreateAgentRequest
	GetEnvVars() map[string]*string
	SetExpertSuites(v []*CreateAgentRequestExpertSuites) *CreateAgentRequest
	GetExpertSuites() []*CreateAgentRequestExpertSuites
	SetInitialConfigOptions(v *CreateAgentRequestInitialConfigOptions) *CreateAgentRequest
	GetInitialConfigOptions() *CreateAgentRequestInitialConfigOptions
	SetMetadata(v map[string]interface{}) *CreateAgentRequest
	GetMetadata() map[string]interface{}
	SetModel(v map[string]interface{}) *CreateAgentRequest
	GetModel() map[string]interface{}
	SetName(v string) *CreateAgentRequest
	GetName() *string
	SetPublishImmediately(v bool) *CreateAgentRequest
	GetPublishImmediately() *bool
	SetSkills(v []*CreateAgentRequestSkills) *CreateAgentRequest
	GetSkills() []*CreateAgentRequestSkills
	SetSystemPrompt(v string) *CreateAgentRequest
	GetSystemPrompt() *string
	SetTools(v []*CreateAgentRequestTools) *CreateAgentRequest
	GetTools() []*CreateAgentRequestTools
	SetVisibility(v string) *CreateAgentRequest
	GetVisibility() *string
	SetVisibilityScope(v *CreateAgentRequestVisibilityScope) *CreateAgentRequest
	GetVisibilityScope() *CreateAgentRequestVisibilityScope
}

type CreateAgentRequest struct {
	// The list of child agents that can be called by this agent.
	CallableAgents []*CreateAgentRequestCallableAgents `json:"CallableAgents,omitempty" xml:"CallableAgents,omitempty" type:"Repeated"`
	// The description of the agent.
	//
	// example:
	//
	// Data analytics assistant
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The display name of the agent.
	//
	// example:
	//
	// My Assistant
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The optional workspace environment variables. They take effect for new managed sessions after the agent is published. Both keys and values are strings. Variables are stored in plaintext. Do not store secrets or other sensitive information.
	//
	// example:
	//
	// {"reportMode":"compact"}
	EnvVars map[string]*string `json:"EnvVars,omitempty" xml:"EnvVars,omitempty"`
	// The list of expert suite references.
	//
	// example:
	//
	// [{"Source":"OFFICIAL","SuiteId":"dataworks-data-analysis-extension"},{"SuiteId":"suite_example","Version":1}]
	ExpertSuites []*CreateAgentRequestExpertSuites `json:"ExpertSuites,omitempty" xml:"ExpertSuites,omitempty" type:"Repeated"`
	// Saves the default model, execution mode, and reasoning effort for the agent. Each field is independently optional. When passed together with the legacy Model, the fields filled in this object override the corresponding legacy values.
	InitialConfigOptions *CreateAgentRequestInitialConfigOptions `json:"InitialConfigOptions,omitempty" xml:"InitialConfigOptions,omitempty" type:"Struct"`
	// The extended metadata in key-value pairs.
	//
	// example:
	//
	// {}
	Metadata map[string]interface{} `json:"Metadata,omitempty" xml:"Metadata,omitempty"`
	// The model configuration.
	//
	// example:
	//
	// {
	//
	//           "modelName": "dataworks-public-bailian/qwen-max"
	//
	//         }
	Model map[string]interface{} `json:"Model,omitempty" xml:"Model,omitempty"`
	// The name of the agent. The name must be unique within the current account.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-agent
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether to publish immediately after creation. Valid values:
	//
	// - true: Saves the draft and then requests publication.
	//
	// - false or omitted: Only saves the draft.
	//
	// Saving and publishing are not atomic operations. If publishing fails, the draft may already exist. Call GetAgent to read it back before retrying.
	//
	// example:
	//
	// false
	PublishImmediately *bool `json:"PublishImmediately,omitempty" xml:"PublishImmediately,omitempty"`
	// The list of skill references. Official references only include Source=OFFICIAL and SkillId. Custom references use Name, and can explicitly specify an existing integer Version. Official references do not carry version selection fields.
	//
	// example:
	//
	// [{"Source":"OFFICIAL","SkillId":"dataworks-semantic"}]
	Skills []*CreateAgentRequestSkills `json:"Skills,omitempty" xml:"Skills,omitempty" type:"Repeated"`
	// The system prompt.
	//
	// example:
	//
	// You are a data analytics assistant.
	SystemPrompt *string `json:"SystemPrompt,omitempty" xml:"SystemPrompt,omitempty"`
	// The list of tool references. Uses the same tool type configuration as UpdateAgent. Each item must specify Kind and the corresponding configuration, and cannot only specify Name. The MCP service and tool names in the examples should be replaced with real values available to the current identity.
	//
	// example:
	//
	// [{"Kind":"MCP_TOOLSET","McpServerName":"mcp-a","McpItems":["only-this-tool"]}]
	Tools []*CreateAgentRequestTools `json:"Tools,omitempty" xml:"Tools,omitempty" type:"Repeated"`
	// The visibility level.<br>
	//
	// `TENANT`: Visible within the account.<br>
	//
	// `PROJECT`: Visible to specified projects.<br>
	//
	// `USER`: Visible to specified users.
	//
	// example:
	//
	// TENANT
	Visibility *string `json:"Visibility,omitempty" xml:"Visibility,omitempty"`
	// The visibility scope. The corresponding fields are used based on Visibility.
	VisibilityScope *CreateAgentRequestVisibilityScope `json:"VisibilityScope,omitempty" xml:"VisibilityScope,omitempty" type:"Struct"`
}

func (s CreateAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentRequest) GetCallableAgents() []*CreateAgentRequestCallableAgents {
	return s.CallableAgents
}

func (s *CreateAgentRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateAgentRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateAgentRequest) GetEnvVars() map[string]*string {
	return s.EnvVars
}

func (s *CreateAgentRequest) GetExpertSuites() []*CreateAgentRequestExpertSuites {
	return s.ExpertSuites
}

func (s *CreateAgentRequest) GetInitialConfigOptions() *CreateAgentRequestInitialConfigOptions {
	return s.InitialConfigOptions
}

func (s *CreateAgentRequest) GetMetadata() map[string]interface{} {
	return s.Metadata
}

func (s *CreateAgentRequest) GetModel() map[string]interface{} {
	return s.Model
}

func (s *CreateAgentRequest) GetName() *string {
	return s.Name
}

func (s *CreateAgentRequest) GetPublishImmediately() *bool {
	return s.PublishImmediately
}

func (s *CreateAgentRequest) GetSkills() []*CreateAgentRequestSkills {
	return s.Skills
}

func (s *CreateAgentRequest) GetSystemPrompt() *string {
	return s.SystemPrompt
}

func (s *CreateAgentRequest) GetTools() []*CreateAgentRequestTools {
	return s.Tools
}

func (s *CreateAgentRequest) GetVisibility() *string {
	return s.Visibility
}

func (s *CreateAgentRequest) GetVisibilityScope() *CreateAgentRequestVisibilityScope {
	return s.VisibilityScope
}

func (s *CreateAgentRequest) SetCallableAgents(v []*CreateAgentRequestCallableAgents) *CreateAgentRequest {
	s.CallableAgents = v
	return s
}

func (s *CreateAgentRequest) SetDescription(v string) *CreateAgentRequest {
	s.Description = &v
	return s
}

func (s *CreateAgentRequest) SetDisplayName(v string) *CreateAgentRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateAgentRequest) SetEnvVars(v map[string]*string) *CreateAgentRequest {
	s.EnvVars = v
	return s
}

func (s *CreateAgentRequest) SetExpertSuites(v []*CreateAgentRequestExpertSuites) *CreateAgentRequest {
	s.ExpertSuites = v
	return s
}

func (s *CreateAgentRequest) SetInitialConfigOptions(v *CreateAgentRequestInitialConfigOptions) *CreateAgentRequest {
	s.InitialConfigOptions = v
	return s
}

func (s *CreateAgentRequest) SetMetadata(v map[string]interface{}) *CreateAgentRequest {
	s.Metadata = v
	return s
}

func (s *CreateAgentRequest) SetModel(v map[string]interface{}) *CreateAgentRequest {
	s.Model = v
	return s
}

func (s *CreateAgentRequest) SetName(v string) *CreateAgentRequest {
	s.Name = &v
	return s
}

func (s *CreateAgentRequest) SetPublishImmediately(v bool) *CreateAgentRequest {
	s.PublishImmediately = &v
	return s
}

func (s *CreateAgentRequest) SetSkills(v []*CreateAgentRequestSkills) *CreateAgentRequest {
	s.Skills = v
	return s
}

func (s *CreateAgentRequest) SetSystemPrompt(v string) *CreateAgentRequest {
	s.SystemPrompt = &v
	return s
}

func (s *CreateAgentRequest) SetTools(v []*CreateAgentRequestTools) *CreateAgentRequest {
	s.Tools = v
	return s
}

func (s *CreateAgentRequest) SetVisibility(v string) *CreateAgentRequest {
	s.Visibility = &v
	return s
}

func (s *CreateAgentRequest) SetVisibilityScope(v *CreateAgentRequestVisibilityScope) *CreateAgentRequest {
	s.VisibilityScope = v
	return s
}

func (s *CreateAgentRequest) Validate() error {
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

type CreateAgentRequestCallableAgents struct {
	// The name of the agent.
	//
	// example:
	//
	// agent-1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateAgentRequestCallableAgents) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequestCallableAgents) GoString() string {
	return s.String()
}

func (s *CreateAgentRequestCallableAgents) GetName() *string {
	return s.Name
}

func (s *CreateAgentRequestCallableAgents) SetName(v string) *CreateAgentRequestCallableAgents {
	s.Name = &v
	return s
}

func (s *CreateAgentRequestCallableAgents) Validate() error {
	return dara.Validate(s)
}

type CreateAgentRequestExpertSuites struct {
	// The source of the expert suite.
	//
	// example:
	//
	// OFFICIAL
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The ID of the expert suite.
	//
	// example:
	//
	// dataworks-data-analysis-extension
	SuiteId *string `json:"SuiteId,omitempty" xml:"SuiteId,omitempty"`
	// The published version number of the custom expert suite.
	//
	// example:
	//
	// 1
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
	// The version selection expression.
	//
	// example:
	//
	// ^1.2.3
	VersionSelector *string `json:"VersionSelector,omitempty" xml:"VersionSelector,omitempty"`
}

func (s CreateAgentRequestExpertSuites) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequestExpertSuites) GoString() string {
	return s.String()
}

func (s *CreateAgentRequestExpertSuites) GetSource() *string {
	return s.Source
}

func (s *CreateAgentRequestExpertSuites) GetSuiteId() *string {
	return s.SuiteId
}

func (s *CreateAgentRequestExpertSuites) GetVersion() *int32 {
	return s.Version
}

func (s *CreateAgentRequestExpertSuites) GetVersionSelector() *string {
	return s.VersionSelector
}

func (s *CreateAgentRequestExpertSuites) SetSource(v string) *CreateAgentRequestExpertSuites {
	s.Source = &v
	return s
}

func (s *CreateAgentRequestExpertSuites) SetSuiteId(v string) *CreateAgentRequestExpertSuites {
	s.SuiteId = &v
	return s
}

func (s *CreateAgentRequestExpertSuites) SetVersion(v int32) *CreateAgentRequestExpertSuites {
	s.Version = &v
	return s
}

func (s *CreateAgentRequestExpertSuites) SetVersionSelector(v string) *CreateAgentRequestExpertSuites {
	s.VersionSelector = &v
	return s
}

func (s *CreateAgentRequestExpertSuites) Validate() error {
	return dara.Validate(s)
}

type CreateAgentRequestInitialConfigOptions struct {
	// The default execution mode. Valid values: plan, default, auto-edit, auto, and yolo.
	//
	// example:
	//
	// plan
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The identifier of the model used by default by the agent. The actual model selection is based on the available models in the catalog at execution time.
	//
	// example:
	//
	// qwen4-max
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The default reasoning effort. Valid values: none, default, low, medium, high, xhigh, and max.
	//
	// example:
	//
	// high
	ReasoningEffort *string `json:"ReasoningEffort,omitempty" xml:"ReasoningEffort,omitempty"`
}

func (s CreateAgentRequestInitialConfigOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequestInitialConfigOptions) GoString() string {
	return s.String()
}

func (s *CreateAgentRequestInitialConfigOptions) GetMode() *string {
	return s.Mode
}

func (s *CreateAgentRequestInitialConfigOptions) GetModel() *string {
	return s.Model
}

func (s *CreateAgentRequestInitialConfigOptions) GetReasoningEffort() *string {
	return s.ReasoningEffort
}

func (s *CreateAgentRequestInitialConfigOptions) SetMode(v string) *CreateAgentRequestInitialConfigOptions {
	s.Mode = &v
	return s
}

func (s *CreateAgentRequestInitialConfigOptions) SetModel(v string) *CreateAgentRequestInitialConfigOptions {
	s.Model = &v
	return s
}

func (s *CreateAgentRequestInitialConfigOptions) SetReasoningEffort(v string) *CreateAgentRequestInitialConfigOptions {
	s.ReasoningEffort = &v
	return s
}

func (s *CreateAgentRequestInitialConfigOptions) Validate() error {
	return dara.Validate(s)
}

type CreateAgentRequestSkills struct {
	// The name of the skill.
	//
	// example:
	//
	// skill-1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the official skill.
	//
	// example:
	//
	// dataworks-semantic
	SkillId *string `json:"SkillId,omitempty" xml:"SkillId,omitempty"`
	// The source of the skill.
	//
	// example:
	//
	// OFFICIAL
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The published version number of the custom skill.
	//
	// example:
	//
	// 1
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
	// The version selection expression.
	//
	// example:
	//
	// ^1.2.3
	VersionSelector *string `json:"VersionSelector,omitempty" xml:"VersionSelector,omitempty"`
}

func (s CreateAgentRequestSkills) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequestSkills) GoString() string {
	return s.String()
}

func (s *CreateAgentRequestSkills) GetName() *string {
	return s.Name
}

func (s *CreateAgentRequestSkills) GetSkillId() *string {
	return s.SkillId
}

func (s *CreateAgentRequestSkills) GetSource() *string {
	return s.Source
}

func (s *CreateAgentRequestSkills) GetVersion() *int32 {
	return s.Version
}

func (s *CreateAgentRequestSkills) GetVersionSelector() *string {
	return s.VersionSelector
}

func (s *CreateAgentRequestSkills) SetName(v string) *CreateAgentRequestSkills {
	s.Name = &v
	return s
}

func (s *CreateAgentRequestSkills) SetSkillId(v string) *CreateAgentRequestSkills {
	s.SkillId = &v
	return s
}

func (s *CreateAgentRequestSkills) SetSource(v string) *CreateAgentRequestSkills {
	s.Source = &v
	return s
}

func (s *CreateAgentRequestSkills) SetVersion(v int32) *CreateAgentRequestSkills {
	s.Version = &v
	return s
}

func (s *CreateAgentRequestSkills) SetVersionSelector(v string) *CreateAgentRequestSkills {
	s.VersionSelector = &v
	return s
}

func (s *CreateAgentRequestSkills) Validate() error {
	return dara.Validate(s)
}

type CreateAgentRequestTools struct {
	// The name of the built-in toolset. Required when Kind is BUILTIN_TOOLSET. Use a name supported by the target server. Omit when Kind is MCP_TOOLSET.
	//
	// example:
	//
	// web_search
	BuiltinName *string `json:"BuiltinName,omitempty" xml:"BuiltinName,omitempty"`
	// The tool type. A valid tool reference must specify BUILTIN_TOOLSET or MCP_TOOLSET. For the former, BuiltinName must also be specified. For the latter, McpServerName must also be specified. The target server validates the reference based on the tool type.
	//
	// example:
	//
	// MCP_TOOLSET
	Kind *string `json:"Kind,omitempty" xml:"Kind,omitempty"`
	// The list of selected MCP tool names. If this parameter is omitted or an empty array is passed, no filtering by tool name is performed. Each item must be the name of a tool that actually exists in the target service.
	//
	// example:
	//
	// ["only-this-tool"]
	McpItems []*string `json:"McpItems,omitempty" xml:"McpItems,omitempty" type:"Repeated"`
	// The MCP service name. This parameter is required when Kind is MCP_TOOLSET. The service must be one that the current caller has permission to reference and that has an available published version.
	//
	// example:
	//
	// mcp-a
	McpServerName *string `json:"McpServerName,omitempty" xml:"McpServerName,omitempty"`
	// A reserved field for the legacy model. Specifying Name alone does not constitute a valid tool configuration and cannot replace Kind, BuiltinName, or McpServerName.
	//
	// example:
	//
	// search_tables
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateAgentRequestTools) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequestTools) GoString() string {
	return s.String()
}

func (s *CreateAgentRequestTools) GetBuiltinName() *string {
	return s.BuiltinName
}

func (s *CreateAgentRequestTools) GetKind() *string {
	return s.Kind
}

func (s *CreateAgentRequestTools) GetMcpItems() []*string {
	return s.McpItems
}

func (s *CreateAgentRequestTools) GetMcpServerName() *string {
	return s.McpServerName
}

func (s *CreateAgentRequestTools) GetName() *string {
	return s.Name
}

func (s *CreateAgentRequestTools) SetBuiltinName(v string) *CreateAgentRequestTools {
	s.BuiltinName = &v
	return s
}

func (s *CreateAgentRequestTools) SetKind(v string) *CreateAgentRequestTools {
	s.Kind = &v
	return s
}

func (s *CreateAgentRequestTools) SetMcpItems(v []*string) *CreateAgentRequestTools {
	s.McpItems = v
	return s
}

func (s *CreateAgentRequestTools) SetMcpServerName(v string) *CreateAgentRequestTools {
	s.McpServerName = &v
	return s
}

func (s *CreateAgentRequestTools) SetName(v string) *CreateAgentRequestTools {
	s.Name = &v
	return s
}

func (s *CreateAgentRequestTools) Validate() error {
	return dara.Validate(s)
}

type CreateAgentRequestVisibilityScope struct {
	// The list of IDs of projects to which the agent is visible. This parameter takes effect when Visibility is `PROJECT`.
	ProjectIds []*string `json:"ProjectIds,omitempty" xml:"ProjectIds,omitempty" type:"Repeated"`
	// The list of IDs of users to whom the agent is visible. This parameter takes effect when Visibility is `USER`.
	UserIds []*string `json:"UserIds,omitempty" xml:"UserIds,omitempty" type:"Repeated"`
}

func (s CreateAgentRequestVisibilityScope) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequestVisibilityScope) GoString() string {
	return s.String()
}

func (s *CreateAgentRequestVisibilityScope) GetProjectIds() []*string {
	return s.ProjectIds
}

func (s *CreateAgentRequestVisibilityScope) GetUserIds() []*string {
	return s.UserIds
}

func (s *CreateAgentRequestVisibilityScope) SetProjectIds(v []*string) *CreateAgentRequestVisibilityScope {
	s.ProjectIds = v
	return s
}

func (s *CreateAgentRequestVisibilityScope) SetUserIds(v []*string) *CreateAgentRequestVisibilityScope {
	s.UserIds = v
	return s
}

func (s *CreateAgentRequestVisibilityScope) Validate() error {
	return dara.Validate(s)
}
