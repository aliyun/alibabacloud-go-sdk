// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEvaluatorSkillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpace(v string) *CreateEvaluatorSkillRequest
	GetAgentSpace() *string
	SetDescription(v string) *CreateEvaluatorSkillRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateEvaluatorSkillRequest
	GetDisplayName() *string
	SetEnable(v bool) *CreateEvaluatorSkillRequest
	GetEnable() *bool
	SetEvaluatorVersion(v string) *CreateEvaluatorSkillRequest
	GetEvaluatorVersion() *string
	SetFiles(v []*CreateEvaluatorSkillRequestFiles) *CreateEvaluatorSkillRequest
	GetFiles() []*CreateEvaluatorSkillRequestFiles
	SetSkillName(v string) *CreateEvaluatorSkillRequest
	GetSkillName() *string
	SetClientToken(v string) *CreateEvaluatorSkillRequest
	GetClientToken() *string
}

type CreateEvaluatorSkillRequest struct {
	// The name of the AgentSpace.
	//
	// This parameter is required.
	//
	// example:
	//
	// prod-agentspace
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The description of the skill.
	//
	// example:
	//
	// Read trace context to assist evaluation
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the skill.
	//
	// example:
	//
	// Read Trace Context
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether to enable the skill.
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The target evaluator version number for creating the skill. If omitted, the latestVersion of the evaluator is used.
	//
	// example:
	//
	// v2
	EvaluatorVersion *string `json:"evaluatorVersion,omitempty" xml:"evaluatorVersion,omitempty"`
	// The list of skill files.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"name":"SKILL.md","content":"# Trace Context Loader","remark":"Main skill description"}]
	Files []*CreateEvaluatorSkillRequestFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
	// The name of the skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// trace_context_loader
	SkillName *string `json:"skillName,omitempty" xml:"skillName,omitempty"`
	// The idempotency token. CloudSpec declares this query parameter, but the backend does not currently perform idempotency checks.
	//
	// example:
	//
	// a1b2c3d4-1234-5678-90ab-cdef12345678
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateEvaluatorSkillRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateEvaluatorSkillRequest) GoString() string {
	return s.String()
}

func (s *CreateEvaluatorSkillRequest) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *CreateEvaluatorSkillRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateEvaluatorSkillRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateEvaluatorSkillRequest) GetEnable() *bool {
	return s.Enable
}

func (s *CreateEvaluatorSkillRequest) GetEvaluatorVersion() *string {
	return s.EvaluatorVersion
}

func (s *CreateEvaluatorSkillRequest) GetFiles() []*CreateEvaluatorSkillRequestFiles {
	return s.Files
}

func (s *CreateEvaluatorSkillRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *CreateEvaluatorSkillRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateEvaluatorSkillRequest) SetAgentSpace(v string) *CreateEvaluatorSkillRequest {
	s.AgentSpace = &v
	return s
}

func (s *CreateEvaluatorSkillRequest) SetDescription(v string) *CreateEvaluatorSkillRequest {
	s.Description = &v
	return s
}

func (s *CreateEvaluatorSkillRequest) SetDisplayName(v string) *CreateEvaluatorSkillRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateEvaluatorSkillRequest) SetEnable(v bool) *CreateEvaluatorSkillRequest {
	s.Enable = &v
	return s
}

func (s *CreateEvaluatorSkillRequest) SetEvaluatorVersion(v string) *CreateEvaluatorSkillRequest {
	s.EvaluatorVersion = &v
	return s
}

func (s *CreateEvaluatorSkillRequest) SetFiles(v []*CreateEvaluatorSkillRequestFiles) *CreateEvaluatorSkillRequest {
	s.Files = v
	return s
}

func (s *CreateEvaluatorSkillRequest) SetSkillName(v string) *CreateEvaluatorSkillRequest {
	s.SkillName = &v
	return s
}

func (s *CreateEvaluatorSkillRequest) SetClientToken(v string) *CreateEvaluatorSkillRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateEvaluatorSkillRequest) Validate() error {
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

type CreateEvaluatorSkillRequestFiles struct {
	// The content of the skill file.
	//
	// This parameter is required.
	//
	// example:
	//
	// # Trace Context Loader
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The name of the skill file.
	//
	// This parameter is required.
	//
	// example:
	//
	// SKILL.md
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The remark of the file.
	//
	// example:
	//
	// Main skill description
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
}

func (s CreateEvaluatorSkillRequestFiles) String() string {
	return dara.Prettify(s)
}

func (s CreateEvaluatorSkillRequestFiles) GoString() string {
	return s.String()
}

func (s *CreateEvaluatorSkillRequestFiles) GetContent() *string {
	return s.Content
}

func (s *CreateEvaluatorSkillRequestFiles) GetName() *string {
	return s.Name
}

func (s *CreateEvaluatorSkillRequestFiles) GetRemark() *string {
	return s.Remark
}

func (s *CreateEvaluatorSkillRequestFiles) SetContent(v string) *CreateEvaluatorSkillRequestFiles {
	s.Content = &v
	return s
}

func (s *CreateEvaluatorSkillRequestFiles) SetName(v string) *CreateEvaluatorSkillRequestFiles {
	s.Name = &v
	return s
}

func (s *CreateEvaluatorSkillRequestFiles) SetRemark(v string) *CreateEvaluatorSkillRequestFiles {
	s.Remark = &v
	return s
}

func (s *CreateEvaluatorSkillRequestFiles) Validate() error {
	return dara.Validate(s)
}
