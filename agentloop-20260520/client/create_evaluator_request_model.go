// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEvaluatorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnnotations(v []*string) *CreateEvaluatorRequest
	GetAnnotations() []*string
	SetConfig(v map[string]interface{}) *CreateEvaluatorRequest
	GetConfig() map[string]interface{}
	SetDescription(v string) *CreateEvaluatorRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateEvaluatorRequest
	GetDisplayName() *string
	SetMetricName(v string) *CreateEvaluatorRequest
	GetMetricName() *string
	SetName(v string) *CreateEvaluatorRequest
	GetName() *string
	SetProperties(v map[string]interface{}) *CreateEvaluatorRequest
	GetProperties() map[string]interface{}
	SetSkills(v []*CreateEvaluatorRequestSkills) *CreateEvaluatorRequest
	GetSkills() []*CreateEvaluatorRequestSkills
	SetStatus(v string) *CreateEvaluatorRequest
	GetStatus() *string
	SetType(v string) *CreateEvaluatorRequest
	GetType() *string
	SetVersion(v string) *CreateEvaluatorRequest
	GetVersion() *string
	SetVersionDescription(v string) *CreateEvaluatorRequest
	GetVersionDescription() *string
	SetClientToken(v string) *CreateEvaluatorRequest
	GetClientToken() *string
}

type CreateEvaluatorRequest struct {
	// The list of annotation tags.
	//
	// example:
	//
	// ["__en"]
	Annotations []*string `json:"annotations,omitempty" xml:"annotations,omitempty" type:"Repeated"`
	// The evaluator configuration. For LLM or AGENT evaluators, the configuration typically includes prompt, variables, and outputSchema. For CODE evaluators, it typically includes codeType, faasConfig, variables, and parameters.
	//
	// example:
	//
	// {"prompt":"Please evaluate the task completion","variables":[{"name":"input"}]}
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// The description of the evaluator. The description can be up to 256 characters in length.
	//
	// example:
	//
	// Determines whether the agent completes the user task
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name. The name can be up to 128 characters in length.
	//
	// example:
	//
	// Trace task completion
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The name of the evaluation metric.
	//
	// This parameter is required.
	//
	// example:
	//
	// agent_task_completion
	MetricName *string `json:"metricName,omitempty" xml:"metricName,omitempty"`
	// The name of the evaluator. The name cannot start with a system-reserved prefix and can be up to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// trace_task_completion
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The evaluator properties.
	//
	// example:
	//
	// {"agentEvaluatorMode":"raw_prompt"}
	Properties map[string]interface{} `json:"properties,omitempty" xml:"properties,omitempty"`
	// The list of business skills for the initial version of a standard agent evaluator.
	//
	// example:
	//
	// [{"skillName":"fact-check","files":[{"name":"SKILL.md","content":"---\nname: fact-check\ndescription: Verify the factual basis in the response\n---\nVerify the facts in the response item by item and list the evidence."}]}]
	Skills []*CreateEvaluatorRequestSkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The initial version status. Set this parameter to DRAFT to save the evaluator as a draft. If you omit this parameter, the initial version is directly published.
	//
	// example:
	//
	// DRAFT
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The type of the evaluator. `LLM` indicates an inner join model evaluation tool for large language models, `AGENT` indicates a StarOps digital employee evaluator, and `CODE` indicates a code evaluator.
	//
	// This parameter is required.
	//
	// example:
	//
	// AGENT
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The initial version number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version description.
	//
	// example:
	//
	// Initial version
	VersionDescription *string `json:"versionDescription,omitempty" xml:"versionDescription,omitempty"`
	// The idempotency token. CloudSpec declares this query parameter, but the backend does not currently perform idempotency checks.
	//
	// example:
	//
	// a1b2c3d4-1234-5678-90ab-cdef12345678
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateEvaluatorRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateEvaluatorRequest) GoString() string {
	return s.String()
}

func (s *CreateEvaluatorRequest) GetAnnotations() []*string {
	return s.Annotations
}

func (s *CreateEvaluatorRequest) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *CreateEvaluatorRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateEvaluatorRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateEvaluatorRequest) GetMetricName() *string {
	return s.MetricName
}

func (s *CreateEvaluatorRequest) GetName() *string {
	return s.Name
}

func (s *CreateEvaluatorRequest) GetProperties() map[string]interface{} {
	return s.Properties
}

func (s *CreateEvaluatorRequest) GetSkills() []*CreateEvaluatorRequestSkills {
	return s.Skills
}

func (s *CreateEvaluatorRequest) GetStatus() *string {
	return s.Status
}

func (s *CreateEvaluatorRequest) GetType() *string {
	return s.Type
}

func (s *CreateEvaluatorRequest) GetVersion() *string {
	return s.Version
}

func (s *CreateEvaluatorRequest) GetVersionDescription() *string {
	return s.VersionDescription
}

func (s *CreateEvaluatorRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateEvaluatorRequest) SetAnnotations(v []*string) *CreateEvaluatorRequest {
	s.Annotations = v
	return s
}

func (s *CreateEvaluatorRequest) SetConfig(v map[string]interface{}) *CreateEvaluatorRequest {
	s.Config = v
	return s
}

func (s *CreateEvaluatorRequest) SetDescription(v string) *CreateEvaluatorRequest {
	s.Description = &v
	return s
}

func (s *CreateEvaluatorRequest) SetDisplayName(v string) *CreateEvaluatorRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateEvaluatorRequest) SetMetricName(v string) *CreateEvaluatorRequest {
	s.MetricName = &v
	return s
}

func (s *CreateEvaluatorRequest) SetName(v string) *CreateEvaluatorRequest {
	s.Name = &v
	return s
}

func (s *CreateEvaluatorRequest) SetProperties(v map[string]interface{}) *CreateEvaluatorRequest {
	s.Properties = v
	return s
}

func (s *CreateEvaluatorRequest) SetSkills(v []*CreateEvaluatorRequestSkills) *CreateEvaluatorRequest {
	s.Skills = v
	return s
}

func (s *CreateEvaluatorRequest) SetStatus(v string) *CreateEvaluatorRequest {
	s.Status = &v
	return s
}

func (s *CreateEvaluatorRequest) SetType(v string) *CreateEvaluatorRequest {
	s.Type = &v
	return s
}

func (s *CreateEvaluatorRequest) SetVersion(v string) *CreateEvaluatorRequest {
	s.Version = &v
	return s
}

func (s *CreateEvaluatorRequest) SetVersionDescription(v string) *CreateEvaluatorRequest {
	s.VersionDescription = &v
	return s
}

func (s *CreateEvaluatorRequest) SetClientToken(v string) *CreateEvaluatorRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateEvaluatorRequest) Validate() error {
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

type CreateEvaluatorRequestSkills struct {
	// The description of the skill purpose.
	//
	// example:
	//
	// Verify the factual basis in the response
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the skill.
	//
	// example:
	//
	// Fact check
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether to enable the skill. Default value: true.
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The complete list of files for the skill. The list must include SKILL.md in the root directory.
	//
	// example:
	//
	// [{"name":"SKILL.md","content":"---\nname: fact-check\ndescription: Verify the factual basis in the response\n---\nVerify the facts in the response item by item and list the evidence."}]
	Files []*CreateEvaluatorRequestSkillsFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
	// The name of the skill. The name must be unique in the list of skills submitted in this request.
	//
	// example:
	//
	// fact-check
	SkillName *string `json:"skillName,omitempty" xml:"skillName,omitempty"`
}

func (s CreateEvaluatorRequestSkills) String() string {
	return dara.Prettify(s)
}

func (s CreateEvaluatorRequestSkills) GoString() string {
	return s.String()
}

func (s *CreateEvaluatorRequestSkills) GetDescription() *string {
	return s.Description
}

func (s *CreateEvaluatorRequestSkills) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateEvaluatorRequestSkills) GetEnable() *bool {
	return s.Enable
}

func (s *CreateEvaluatorRequestSkills) GetFiles() []*CreateEvaluatorRequestSkillsFiles {
	return s.Files
}

func (s *CreateEvaluatorRequestSkills) GetSkillName() *string {
	return s.SkillName
}

func (s *CreateEvaluatorRequestSkills) SetDescription(v string) *CreateEvaluatorRequestSkills {
	s.Description = &v
	return s
}

func (s *CreateEvaluatorRequestSkills) SetDisplayName(v string) *CreateEvaluatorRequestSkills {
	s.DisplayName = &v
	return s
}

func (s *CreateEvaluatorRequestSkills) SetEnable(v bool) *CreateEvaluatorRequestSkills {
	s.Enable = &v
	return s
}

func (s *CreateEvaluatorRequestSkills) SetFiles(v []*CreateEvaluatorRequestSkillsFiles) *CreateEvaluatorRequestSkills {
	s.Files = v
	return s
}

func (s *CreateEvaluatorRequestSkills) SetSkillName(v string) *CreateEvaluatorRequestSkills {
	s.SkillName = &v
	return s
}

func (s *CreateEvaluatorRequestSkills) Validate() error {
	if s.Files != nil {
		for _, item := range s.Files {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateEvaluatorRequestSkillsFiles struct {
	// The text content of the file.
	//
	// example:
	//
	// ---
	//
	// name: fact-check
	//
	// description: Verify the factual basis in the response
	//
	// ---
	//
	// Verify the facts in the response item by item and list the evidence
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The path of the file relative to the root directory of the skill.
	//
	// example:
	//
	// SKILL.md
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateEvaluatorRequestSkillsFiles) String() string {
	return dara.Prettify(s)
}

func (s CreateEvaluatorRequestSkillsFiles) GoString() string {
	return s.String()
}

func (s *CreateEvaluatorRequestSkillsFiles) GetContent() *string {
	return s.Content
}

func (s *CreateEvaluatorRequestSkillsFiles) GetName() *string {
	return s.Name
}

func (s *CreateEvaluatorRequestSkillsFiles) SetContent(v string) *CreateEvaluatorRequestSkillsFiles {
	s.Content = &v
	return s
}

func (s *CreateEvaluatorRequestSkillsFiles) SetName(v string) *CreateEvaluatorRequestSkillsFiles {
	s.Name = &v
	return s
}

func (s *CreateEvaluatorRequestSkillsFiles) Validate() error {
	return dara.Validate(s)
}
