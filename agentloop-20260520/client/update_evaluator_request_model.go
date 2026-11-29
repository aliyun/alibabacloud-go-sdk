// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEvaluatorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnnotations(v []*string) *UpdateEvaluatorRequest
	GetAnnotations() []*string
	SetConfig(v map[string]interface{}) *UpdateEvaluatorRequest
	GetConfig() map[string]interface{}
	SetCreateVersion(v bool) *UpdateEvaluatorRequest
	GetCreateVersion() *bool
	SetDescription(v string) *UpdateEvaluatorRequest
	GetDescription() *string
	SetDisplayName(v string) *UpdateEvaluatorRequest
	GetDisplayName() *string
	SetProperties(v map[string]interface{}) *UpdateEvaluatorRequest
	GetProperties() map[string]interface{}
	SetSkills(v []*UpdateEvaluatorRequestSkills) *UpdateEvaluatorRequest
	GetSkills() []*UpdateEvaluatorRequestSkills
	SetStatus(v string) *UpdateEvaluatorRequest
	GetStatus() *string
	SetVersion(v string) *UpdateEvaluatorRequest
	GetVersion() *string
	SetVersionDescription(v string) *UpdateEvaluatorRequest
	GetVersionDescription() *string
	SetClientToken(v string) *UpdateEvaluatorRequest
	GetClientToken() *string
}

type UpdateEvaluatorRequest struct {
	// The list of annotation tags.
	//
	// example:
	//
	// ["__en"]
	Annotations []*string `json:"annotations,omitempty" xml:"annotations,omitempty" type:"Repeated"`
	// The configuration for the new version. This parameter is typically required when version is specified.
	//
	// example:
	//
	// {"prompt":"Evaluate task completion more strictly"}
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// Specifies whether to create a new draft. Set to true to create a new draft, or false to update a specified existing draft. When this parameter is specified, the version status defaults to DRAFT.
	//
	// example:
	//
	// true
	CreateVersion *bool `json:"createVersion,omitempty" xml:"createVersion,omitempty"`
	// The description of the evaluator.
	//
	// example:
	//
	// Determines whether the agent completes the user task
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name.
	//
	// example:
	//
	// Pipeline task completion
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The evaluator properties.
	//
	// example:
	//
	// {"agentEvaluatorMode":"raw_prompt"}
	Properties map[string]interface{} `json:"properties,omitempty" xml:"properties,omitempty"`
	// The complete list of business skills saved for the standard agent evaluator in this request. Pass an empty array to clear the business skills for this version.
	//
	// example:
	//
	// [{"skillName":"fact-check","files":[{"name":"SKILL.md","content":"---\nname: fact-check\ndescription: Verify factual basis in responses\n---\nVerify the facts in the response item by item and list the basis."}]}]
	Skills []*UpdateEvaluatorRequestSkills `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The status of the evaluator version to be written. Only DRAFT is supported when explicitly specified. To publish a draft, call UpdateEvaluatorVersionStatus.
	//
	// example:
	//
	// DRAFT
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The new version number. A new version is created when this parameter is specified.
	//
	// example:
	//
	// 1.1.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version description.
	//
	// example:
	//
	// Optimized scoring instructions
	VersionDescription *string `json:"versionDescription,omitempty" xml:"versionDescription,omitempty"`
	// The idempotency token. CloudSpec declares this query parameter, but the backend does not currently perform idempotency checks.
	//
	// example:
	//
	// a1b2c3d4-1234-5678-90ab-cdef12345678
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateEvaluatorRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluatorRequest) GoString() string {
	return s.String()
}

func (s *UpdateEvaluatorRequest) GetAnnotations() []*string {
	return s.Annotations
}

func (s *UpdateEvaluatorRequest) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *UpdateEvaluatorRequest) GetCreateVersion() *bool {
	return s.CreateVersion
}

func (s *UpdateEvaluatorRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateEvaluatorRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateEvaluatorRequest) GetProperties() map[string]interface{} {
	return s.Properties
}

func (s *UpdateEvaluatorRequest) GetSkills() []*UpdateEvaluatorRequestSkills {
	return s.Skills
}

func (s *UpdateEvaluatorRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateEvaluatorRequest) GetVersion() *string {
	return s.Version
}

func (s *UpdateEvaluatorRequest) GetVersionDescription() *string {
	return s.VersionDescription
}

func (s *UpdateEvaluatorRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateEvaluatorRequest) SetAnnotations(v []*string) *UpdateEvaluatorRequest {
	s.Annotations = v
	return s
}

func (s *UpdateEvaluatorRequest) SetConfig(v map[string]interface{}) *UpdateEvaluatorRequest {
	s.Config = v
	return s
}

func (s *UpdateEvaluatorRequest) SetCreateVersion(v bool) *UpdateEvaluatorRequest {
	s.CreateVersion = &v
	return s
}

func (s *UpdateEvaluatorRequest) SetDescription(v string) *UpdateEvaluatorRequest {
	s.Description = &v
	return s
}

func (s *UpdateEvaluatorRequest) SetDisplayName(v string) *UpdateEvaluatorRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateEvaluatorRequest) SetProperties(v map[string]interface{}) *UpdateEvaluatorRequest {
	s.Properties = v
	return s
}

func (s *UpdateEvaluatorRequest) SetSkills(v []*UpdateEvaluatorRequestSkills) *UpdateEvaluatorRequest {
	s.Skills = v
	return s
}

func (s *UpdateEvaluatorRequest) SetStatus(v string) *UpdateEvaluatorRequest {
	s.Status = &v
	return s
}

func (s *UpdateEvaluatorRequest) SetVersion(v string) *UpdateEvaluatorRequest {
	s.Version = &v
	return s
}

func (s *UpdateEvaluatorRequest) SetVersionDescription(v string) *UpdateEvaluatorRequest {
	s.VersionDescription = &v
	return s
}

func (s *UpdateEvaluatorRequest) SetClientToken(v string) *UpdateEvaluatorRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateEvaluatorRequest) Validate() error {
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

type UpdateEvaluatorRequestSkills struct {
	// The description of the skill purpose.
	//
	// example:
	//
	// Verify factual basis in responses
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the skill.
	//
	// example:
	//
	// Fact-checking
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether to enable the skill. Default value: true.
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The complete list of files for the skill, which must include SKILL.md in the root directory.
	//
	// example:
	//
	// [{"name":"SKILL.md","content":"---\nname: fact-check\ndescription: Verify factual basis in responses\n---\nVerify the facts in the response item by item and list the basis."}]
	Files []*UpdateEvaluatorRequestSkillsFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
	// The name of the skill, which must be unique in the list of skills submitted in this request.
	//
	// example:
	//
	// fact-check
	SkillName *string `json:"skillName,omitempty" xml:"skillName,omitempty"`
}

func (s UpdateEvaluatorRequestSkills) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluatorRequestSkills) GoString() string {
	return s.String()
}

func (s *UpdateEvaluatorRequestSkills) GetDescription() *string {
	return s.Description
}

func (s *UpdateEvaluatorRequestSkills) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateEvaluatorRequestSkills) GetEnable() *bool {
	return s.Enable
}

func (s *UpdateEvaluatorRequestSkills) GetFiles() []*UpdateEvaluatorRequestSkillsFiles {
	return s.Files
}

func (s *UpdateEvaluatorRequestSkills) GetSkillName() *string {
	return s.SkillName
}

func (s *UpdateEvaluatorRequestSkills) SetDescription(v string) *UpdateEvaluatorRequestSkills {
	s.Description = &v
	return s
}

func (s *UpdateEvaluatorRequestSkills) SetDisplayName(v string) *UpdateEvaluatorRequestSkills {
	s.DisplayName = &v
	return s
}

func (s *UpdateEvaluatorRequestSkills) SetEnable(v bool) *UpdateEvaluatorRequestSkills {
	s.Enable = &v
	return s
}

func (s *UpdateEvaluatorRequestSkills) SetFiles(v []*UpdateEvaluatorRequestSkillsFiles) *UpdateEvaluatorRequestSkills {
	s.Files = v
	return s
}

func (s *UpdateEvaluatorRequestSkills) SetSkillName(v string) *UpdateEvaluatorRequestSkills {
	s.SkillName = &v
	return s
}

func (s *UpdateEvaluatorRequestSkills) Validate() error {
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

type UpdateEvaluatorRequestSkillsFiles struct {
	// The text content of the file.
	//
	// example:
	//
	// ---
	//
	// name: fact-check
	//
	// description: Verify factual basis in responses
	//
	// ---
	//
	// Verify the facts in the response item by item and list the basis
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The path of the file relative to the root directory of the skill.
	//
	// example:
	//
	// SKILL.md
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s UpdateEvaluatorRequestSkillsFiles) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluatorRequestSkillsFiles) GoString() string {
	return s.String()
}

func (s *UpdateEvaluatorRequestSkillsFiles) GetContent() *string {
	return s.Content
}

func (s *UpdateEvaluatorRequestSkillsFiles) GetName() *string {
	return s.Name
}

func (s *UpdateEvaluatorRequestSkillsFiles) SetContent(v string) *UpdateEvaluatorRequestSkillsFiles {
	s.Content = &v
	return s
}

func (s *UpdateEvaluatorRequestSkillsFiles) SetName(v string) *UpdateEvaluatorRequestSkillsFiles {
	s.Name = &v
	return s
}

func (s *UpdateEvaluatorRequestSkillsFiles) Validate() error {
	return dara.Validate(s)
}
