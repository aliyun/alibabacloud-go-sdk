// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallableAgentsShrink(v string) *CreateAgentShrinkRequest
	GetCallableAgentsShrink() *string
	SetDescription(v string) *CreateAgentShrinkRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateAgentShrinkRequest
	GetDisplayName() *string
	SetEnvVarsShrink(v string) *CreateAgentShrinkRequest
	GetEnvVarsShrink() *string
	SetExpertSuitesShrink(v string) *CreateAgentShrinkRequest
	GetExpertSuitesShrink() *string
	SetInitialConfigOptionsShrink(v string) *CreateAgentShrinkRequest
	GetInitialConfigOptionsShrink() *string
	SetMetadataShrink(v string) *CreateAgentShrinkRequest
	GetMetadataShrink() *string
	SetModelShrink(v string) *CreateAgentShrinkRequest
	GetModelShrink() *string
	SetName(v string) *CreateAgentShrinkRequest
	GetName() *string
	SetPublishImmediately(v bool) *CreateAgentShrinkRequest
	GetPublishImmediately() *bool
	SetSkillsShrink(v string) *CreateAgentShrinkRequest
	GetSkillsShrink() *string
	SetSystemPrompt(v string) *CreateAgentShrinkRequest
	GetSystemPrompt() *string
	SetToolsShrink(v string) *CreateAgentShrinkRequest
	GetToolsShrink() *string
	SetVisibility(v string) *CreateAgentShrinkRequest
	GetVisibility() *string
	SetVisibilityScopeShrink(v string) *CreateAgentShrinkRequest
	GetVisibilityScopeShrink() *string
}

type CreateAgentShrinkRequest struct {
	// The list of child agents that can be called by this agent.
	CallableAgentsShrink *string `json:"CallableAgents,omitempty" xml:"CallableAgents,omitempty"`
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
	// The optional workspace environment variables. They take effect on newly created managed sessions after being published. Both keys and values are strings. Variables are stored in plaintext. Do not store secrets or other sensitive information.
	//
	// example:
	//
	// {"reportMode":"compact"}
	EnvVarsShrink *string `json:"EnvVars,omitempty" xml:"EnvVars,omitempty"`
	// The list of expert suite references.
	//
	// example:
	//
	// [{"Source":"OFFICIAL","SuiteId":"dataworks-data-analysis-extension"},{"SuiteId":"suite_example","Version":1}]
	ExpertSuitesShrink *string `json:"ExpertSuites,omitempty" xml:"ExpertSuites,omitempty"`
	// Saves the default model, execution mode, and reasoning effort for the agent. Each field is independently optional. When passed together with the legacy Model, the fields filled in this object override the corresponding legacy values.
	InitialConfigOptionsShrink *string `json:"InitialConfigOptions,omitempty" xml:"InitialConfigOptions,omitempty"`
	// The extended metadata in key-value pairs.
	//
	// example:
	//
	// {}
	MetadataShrink *string `json:"Metadata,omitempty" xml:"Metadata,omitempty"`
	// The model configuration.
	//
	// example:
	//
	// {
	//
	//           "modelName": "dataworks-public-bailian/qwen-max"
	//
	//         }
	ModelShrink *string `json:"Model,omitempty" xml:"Model,omitempty"`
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
	SkillsShrink *string `json:"Skills,omitempty" xml:"Skills,omitempty"`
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
	ToolsShrink *string `json:"Tools,omitempty" xml:"Tools,omitempty"`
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
	VisibilityScopeShrink *string `json:"VisibilityScope,omitempty" xml:"VisibilityScope,omitempty"`
}

func (s CreateAgentShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentShrinkRequest) GetCallableAgentsShrink() *string {
	return s.CallableAgentsShrink
}

func (s *CreateAgentShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateAgentShrinkRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateAgentShrinkRequest) GetEnvVarsShrink() *string {
	return s.EnvVarsShrink
}

func (s *CreateAgentShrinkRequest) GetExpertSuitesShrink() *string {
	return s.ExpertSuitesShrink
}

func (s *CreateAgentShrinkRequest) GetInitialConfigOptionsShrink() *string {
	return s.InitialConfigOptionsShrink
}

func (s *CreateAgentShrinkRequest) GetMetadataShrink() *string {
	return s.MetadataShrink
}

func (s *CreateAgentShrinkRequest) GetModelShrink() *string {
	return s.ModelShrink
}

func (s *CreateAgentShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateAgentShrinkRequest) GetPublishImmediately() *bool {
	return s.PublishImmediately
}

func (s *CreateAgentShrinkRequest) GetSkillsShrink() *string {
	return s.SkillsShrink
}

func (s *CreateAgentShrinkRequest) GetSystemPrompt() *string {
	return s.SystemPrompt
}

func (s *CreateAgentShrinkRequest) GetToolsShrink() *string {
	return s.ToolsShrink
}

func (s *CreateAgentShrinkRequest) GetVisibility() *string {
	return s.Visibility
}

func (s *CreateAgentShrinkRequest) GetVisibilityScopeShrink() *string {
	return s.VisibilityScopeShrink
}

func (s *CreateAgentShrinkRequest) SetCallableAgentsShrink(v string) *CreateAgentShrinkRequest {
	s.CallableAgentsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetDescription(v string) *CreateAgentShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetDisplayName(v string) *CreateAgentShrinkRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetEnvVarsShrink(v string) *CreateAgentShrinkRequest {
	s.EnvVarsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetExpertSuitesShrink(v string) *CreateAgentShrinkRequest {
	s.ExpertSuitesShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetInitialConfigOptionsShrink(v string) *CreateAgentShrinkRequest {
	s.InitialConfigOptionsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetMetadataShrink(v string) *CreateAgentShrinkRequest {
	s.MetadataShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetModelShrink(v string) *CreateAgentShrinkRequest {
	s.ModelShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetName(v string) *CreateAgentShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetPublishImmediately(v bool) *CreateAgentShrinkRequest {
	s.PublishImmediately = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetSkillsShrink(v string) *CreateAgentShrinkRequest {
	s.SkillsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetSystemPrompt(v string) *CreateAgentShrinkRequest {
	s.SystemPrompt = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetToolsShrink(v string) *CreateAgentShrinkRequest {
	s.ToolsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetVisibility(v string) *CreateAgentShrinkRequest {
	s.Visibility = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetVisibilityScopeShrink(v string) *CreateAgentShrinkRequest {
	s.VisibilityScopeShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) Validate() error {
	return dara.Validate(s)
}
