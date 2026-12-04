// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEvaluatorSkillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpace(v string) *GetEvaluatorSkillRequest
	GetAgentSpace() *string
	SetEvaluatorVersion(v string) *GetEvaluatorSkillRequest
	GetEvaluatorVersion() *string
	SetVersion(v string) *GetEvaluatorSkillRequest
	GetVersion() *string
}

type GetEvaluatorSkillRequest struct {
	// The name of the AgentSpace.
	//
	// This parameter is required.
	//
	// example:
	//
	// prod-agentspace
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The version number of the custom evaluator to which the skill to query belongs. If omitted, the latestVersion of the evaluator is used. The revision number of the skill itself is specified by version.
	//
	// example:
	//
	// v2
	EvaluatorVersion *string `json:"evaluatorVersion,omitempty" xml:"evaluatorVersion,omitempty"`
	// The version of the skill.
	//
	// example:
	//
	// 1782816000000
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetEvaluatorSkillRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEvaluatorSkillRequest) GoString() string {
	return s.String()
}

func (s *GetEvaluatorSkillRequest) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *GetEvaluatorSkillRequest) GetEvaluatorVersion() *string {
	return s.EvaluatorVersion
}

func (s *GetEvaluatorSkillRequest) GetVersion() *string {
	return s.Version
}

func (s *GetEvaluatorSkillRequest) SetAgentSpace(v string) *GetEvaluatorSkillRequest {
	s.AgentSpace = &v
	return s
}

func (s *GetEvaluatorSkillRequest) SetEvaluatorVersion(v string) *GetEvaluatorSkillRequest {
	s.EvaluatorVersion = &v
	return s
}

func (s *GetEvaluatorSkillRequest) SetVersion(v string) *GetEvaluatorSkillRequest {
	s.Version = &v
	return s
}

func (s *GetEvaluatorSkillRequest) Validate() error {
	return dara.Validate(s)
}
