// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOptimizeTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v map[string]interface{}) *CreateOptimizeTaskRequest
	GetConfig() map[string]interface{}
	SetOptimizeTaskName(v string) *CreateOptimizeTaskRequest
	GetOptimizeTaskName() *string
	SetStatus(v string) *CreateOptimizeTaskRequest
	GetStatus() *string
	SetType(v string) *CreateOptimizeTaskRequest
	GetType() *string
	SetClientToken(v string) *CreateOptimizeTaskRequest
	GetClientToken() *string
}

type CreateOptimizeTaskRequest struct {
	// The type-specific configurations. The example shows a draft configuration for RSIOptimize. Optional prompts for SkillOptimize use inline Markdown. The body is saved to inputs.prompt.content and must be non-empty UTF-8 text with a maximum size of 16 KiB.
	//
	// example:
	//
	// {"ioVersion":2}
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// The name of the optimization task. The name of a new service task is specified by the caller and must be unique within the same AgentSpace.
	//
	// example:
	//
	// efficiency-analysis
	OptimizeTaskName *string `json:"optimizeTaskName,omitempty" xml:"optimizeTaskName,omitempty"`
	// The initial status of the task. Valid values for persistent status are Enabled, Disabled, and Draft. Default value: Enabled. DryRun performs creation validation as Enabled and skips persistence if the validation succeeds.
	//
	// example:
	//
	// Enabled
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The types of tasks that can be created depend on the task capabilities enabled on the server. Valid types include SkillOptimize, EfficiencyAnalysis, SOPGeneration, EvalMining, PolicyMining, AssetMining, ToolReport, EnvironmentReport, PatternReport, RSIOptimize, IssueGeneration, FixIssue, and PackageRolloutScan. Historical ExperienceMining tasks can still be queried. Memory stores are managed through ContextStore.
	//
	// example:
	//
	// EfficiencyAnalysis
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The idempotency token.
	//
	// example:
	//
	// a1b2c3d4-1234-5678-90ab-cdef12345678
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateOptimizeTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOptimizeTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateOptimizeTaskRequest) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *CreateOptimizeTaskRequest) GetOptimizeTaskName() *string {
	return s.OptimizeTaskName
}

func (s *CreateOptimizeTaskRequest) GetStatus() *string {
	return s.Status
}

func (s *CreateOptimizeTaskRequest) GetType() *string {
	return s.Type
}

func (s *CreateOptimizeTaskRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateOptimizeTaskRequest) SetConfig(v map[string]interface{}) *CreateOptimizeTaskRequest {
	s.Config = v
	return s
}

func (s *CreateOptimizeTaskRequest) SetOptimizeTaskName(v string) *CreateOptimizeTaskRequest {
	s.OptimizeTaskName = &v
	return s
}

func (s *CreateOptimizeTaskRequest) SetStatus(v string) *CreateOptimizeTaskRequest {
	s.Status = &v
	return s
}

func (s *CreateOptimizeTaskRequest) SetType(v string) *CreateOptimizeTaskRequest {
	s.Type = &v
	return s
}

func (s *CreateOptimizeTaskRequest) SetClientToken(v string) *CreateOptimizeTaskRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateOptimizeTaskRequest) Validate() error {
	return dara.Validate(s)
}
