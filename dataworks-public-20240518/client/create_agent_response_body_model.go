// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgent(v *CreateAgentResponseBodyAgent) *CreateAgentResponseBody
	GetAgent() *CreateAgentResponseBodyAgent
	SetRequestId(v string) *CreateAgentResponseBody
	GetRequestId() *string
}

type CreateAgentResponseBody struct {
	// The details of the created agent.
	Agent *CreateAgentResponseBodyAgent `json:"Agent,omitempty" xml:"Agent,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 824F80BA-1778-5D8A-BAFF-668A4D9C4CC7
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAgentResponseBody) GetAgent() *CreateAgentResponseBodyAgent {
	return s.Agent
}

func (s *CreateAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAgentResponseBody) SetAgent(v *CreateAgentResponseBodyAgent) *CreateAgentResponseBody {
	s.Agent = v
	return s
}

func (s *CreateAgentResponseBody) SetRequestId(v string) *CreateAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAgentResponseBody) Validate() error {
	if s.Agent != nil {
		if err := s.Agent.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentResponseBodyAgent struct {
	// The associated expert suites.
	ExpertSuites []*CreateAgentResponseBodyAgentExpertSuites `json:"ExpertSuites,omitempty" xml:"ExpertSuites,omitempty" type:"Repeated"`
	// The time when the agent was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1780555634000
	GmtCreateTime *int64 `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The time when the agent was last modified. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1780555634000
	GmtModifiedTime *int64 `json:"GmtModifiedTime,omitempty" xml:"GmtModifiedTime,omitempty"`
	// The default configurations of the agent after this save operation. Sessions and single-turn prompts can overwrite the settings by field.
	InitialConfigOptions *CreateAgentResponseBodyAgentInitialConfigOptions `json:"InitialConfigOptions,omitempty" xml:"InitialConfigOptions,omitempty" type:"Struct"`
	// The agent name.
	//
	// example:
	//
	// my-agent
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The associated skills.
	Skills []*CreateAgentResponseBodyAgentSkills `json:"Skills,omitempty" xml:"Skills,omitempty" type:"Repeated"`
}

func (s CreateAgentResponseBodyAgent) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentResponseBodyAgent) GoString() string {
	return s.String()
}

func (s *CreateAgentResponseBodyAgent) GetExpertSuites() []*CreateAgentResponseBodyAgentExpertSuites {
	return s.ExpertSuites
}

func (s *CreateAgentResponseBodyAgent) GetGmtCreateTime() *int64 {
	return s.GmtCreateTime
}

func (s *CreateAgentResponseBodyAgent) GetGmtModifiedTime() *int64 {
	return s.GmtModifiedTime
}

func (s *CreateAgentResponseBodyAgent) GetInitialConfigOptions() *CreateAgentResponseBodyAgentInitialConfigOptions {
	return s.InitialConfigOptions
}

func (s *CreateAgentResponseBodyAgent) GetName() *string {
	return s.Name
}

func (s *CreateAgentResponseBodyAgent) GetSkills() []*CreateAgentResponseBodyAgentSkills {
	return s.Skills
}

func (s *CreateAgentResponseBodyAgent) SetExpertSuites(v []*CreateAgentResponseBodyAgentExpertSuites) *CreateAgentResponseBodyAgent {
	s.ExpertSuites = v
	return s
}

func (s *CreateAgentResponseBodyAgent) SetGmtCreateTime(v int64) *CreateAgentResponseBodyAgent {
	s.GmtCreateTime = &v
	return s
}

func (s *CreateAgentResponseBodyAgent) SetGmtModifiedTime(v int64) *CreateAgentResponseBodyAgent {
	s.GmtModifiedTime = &v
	return s
}

func (s *CreateAgentResponseBodyAgent) SetInitialConfigOptions(v *CreateAgentResponseBodyAgentInitialConfigOptions) *CreateAgentResponseBodyAgent {
	s.InitialConfigOptions = v
	return s
}

func (s *CreateAgentResponseBodyAgent) SetName(v string) *CreateAgentResponseBodyAgent {
	s.Name = &v
	return s
}

func (s *CreateAgentResponseBodyAgent) SetSkills(v []*CreateAgentResponseBodyAgentSkills) *CreateAgentResponseBodyAgent {
	s.Skills = v
	return s
}

func (s *CreateAgentResponseBodyAgent) Validate() error {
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
	return nil
}

type CreateAgentResponseBodyAgentExpertSuites struct {
	// The artifact version of the official suite.
	//
	// example:
	//
	// 0.1.0.202610211408
	PackageVersion *string `json:"PackageVersion,omitempty" xml:"PackageVersion,omitempty"`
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
	// The release version number of the custom suite.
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

func (s CreateAgentResponseBodyAgentExpertSuites) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentResponseBodyAgentExpertSuites) GoString() string {
	return s.String()
}

func (s *CreateAgentResponseBodyAgentExpertSuites) GetPackageVersion() *string {
	return s.PackageVersion
}

func (s *CreateAgentResponseBodyAgentExpertSuites) GetSource() *string {
	return s.Source
}

func (s *CreateAgentResponseBodyAgentExpertSuites) GetSuiteId() *string {
	return s.SuiteId
}

func (s *CreateAgentResponseBodyAgentExpertSuites) GetVersion() *int32 {
	return s.Version
}

func (s *CreateAgentResponseBodyAgentExpertSuites) GetVersionSelector() *string {
	return s.VersionSelector
}

func (s *CreateAgentResponseBodyAgentExpertSuites) SetPackageVersion(v string) *CreateAgentResponseBodyAgentExpertSuites {
	s.PackageVersion = &v
	return s
}

func (s *CreateAgentResponseBodyAgentExpertSuites) SetSource(v string) *CreateAgentResponseBodyAgentExpertSuites {
	s.Source = &v
	return s
}

func (s *CreateAgentResponseBodyAgentExpertSuites) SetSuiteId(v string) *CreateAgentResponseBodyAgentExpertSuites {
	s.SuiteId = &v
	return s
}

func (s *CreateAgentResponseBodyAgentExpertSuites) SetVersion(v int32) *CreateAgentResponseBodyAgentExpertSuites {
	s.Version = &v
	return s
}

func (s *CreateAgentResponseBodyAgentExpertSuites) SetVersionSelector(v string) *CreateAgentResponseBodyAgentExpertSuites {
	s.VersionSelector = &v
	return s
}

func (s *CreateAgentResponseBodyAgentExpertSuites) Validate() error {
	return dara.Validate(s)
}

type CreateAgentResponseBodyAgentInitialConfigOptions struct {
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

func (s CreateAgentResponseBodyAgentInitialConfigOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentResponseBodyAgentInitialConfigOptions) GoString() string {
	return s.String()
}

func (s *CreateAgentResponseBodyAgentInitialConfigOptions) GetMode() *string {
	return s.Mode
}

func (s *CreateAgentResponseBodyAgentInitialConfigOptions) GetModel() *string {
	return s.Model
}

func (s *CreateAgentResponseBodyAgentInitialConfigOptions) GetReasoningEffort() *string {
	return s.ReasoningEffort
}

func (s *CreateAgentResponseBodyAgentInitialConfigOptions) SetMode(v string) *CreateAgentResponseBodyAgentInitialConfigOptions {
	s.Mode = &v
	return s
}

func (s *CreateAgentResponseBodyAgentInitialConfigOptions) SetModel(v string) *CreateAgentResponseBodyAgentInitialConfigOptions {
	s.Model = &v
	return s
}

func (s *CreateAgentResponseBodyAgentInitialConfigOptions) SetReasoningEffort(v string) *CreateAgentResponseBodyAgentInitialConfigOptions {
	s.ReasoningEffort = &v
	return s
}

func (s *CreateAgentResponseBodyAgentInitialConfigOptions) Validate() error {
	return dara.Validate(s)
}

type CreateAgentResponseBodyAgentSkills struct {
	// The name of the custom skill.
	//
	// example:
	//
	// my-business-skill
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The artifact version of the official skill.
	//
	// example:
	//
	// 0.6.0.202608201110
	PackageVersion *string `json:"PackageVersion,omitempty" xml:"PackageVersion,omitempty"`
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

func (s CreateAgentResponseBodyAgentSkills) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentResponseBodyAgentSkills) GoString() string {
	return s.String()
}

func (s *CreateAgentResponseBodyAgentSkills) GetName() *string {
	return s.Name
}

func (s *CreateAgentResponseBodyAgentSkills) GetPackageVersion() *string {
	return s.PackageVersion
}

func (s *CreateAgentResponseBodyAgentSkills) GetSkillId() *string {
	return s.SkillId
}

func (s *CreateAgentResponseBodyAgentSkills) GetSource() *string {
	return s.Source
}

func (s *CreateAgentResponseBodyAgentSkills) GetVersion() *int32 {
	return s.Version
}

func (s *CreateAgentResponseBodyAgentSkills) GetVersionSelector() *string {
	return s.VersionSelector
}

func (s *CreateAgentResponseBodyAgentSkills) SetName(v string) *CreateAgentResponseBodyAgentSkills {
	s.Name = &v
	return s
}

func (s *CreateAgentResponseBodyAgentSkills) SetPackageVersion(v string) *CreateAgentResponseBodyAgentSkills {
	s.PackageVersion = &v
	return s
}

func (s *CreateAgentResponseBodyAgentSkills) SetSkillId(v string) *CreateAgentResponseBodyAgentSkills {
	s.SkillId = &v
	return s
}

func (s *CreateAgentResponseBodyAgentSkills) SetSource(v string) *CreateAgentResponseBodyAgentSkills {
	s.Source = &v
	return s
}

func (s *CreateAgentResponseBodyAgentSkills) SetVersion(v int32) *CreateAgentResponseBodyAgentSkills {
	s.Version = &v
	return s
}

func (s *CreateAgentResponseBodyAgentSkills) SetVersionSelector(v string) *CreateAgentResponseBodyAgentSkills {
	s.VersionSelector = &v
	return s
}

func (s *CreateAgentResponseBodyAgentSkills) Validate() error {
	return dara.Validate(s)
}
