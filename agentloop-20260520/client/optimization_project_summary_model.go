// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOptimizationProjectSummary interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpaceName(v string) *OptimizationProjectSummary
	GetAgentSpaceName() *string
	SetCreateTime(v string) *OptimizationProjectSummary
	GetCreateTime() *string
	SetDescription(v string) *OptimizationProjectSummary
	GetDescription() *string
	SetDisplayName(v string) *OptimizationProjectSummary
	GetDisplayName() *string
	SetProjectId(v string) *OptimizationProjectSummary
	GetProjectId() *string
	SetProjectName(v string) *OptimizationProjectSummary
	GetProjectName() *string
	SetRegionId(v string) *OptimizationProjectSummary
	GetRegionId() *string
	SetStatus(v string) *OptimizationProjectSummary
	GetStatus() *string
	SetSummary(v map[string]interface{}) *OptimizationProjectSummary
	GetSummary() map[string]interface{}
	SetUpdateTime(v string) *OptimizationProjectSummary
	GetUpdateTime() *string
}

type OptimizationProjectSummary struct {
	// The name of the associated AgentSpace.
	//
	// example:
	//
	// wx-coding
	AgentSpaceName *string `json:"agentSpaceName,omitempty" xml:"agentSpaceName,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-11-30T07:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the optimization project.
	//
	// example:
	//
	// Improve issue troubleshooting and answer accuracy
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the optimization project.
	//
	// example:
	//
	// DingTalk Q&A optimization
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The ID of the optimization project.
	//
	// example:
	//
	// optproj_8829da60c21d48189a2c058fd61d83db
	ProjectId *string `json:"projectId,omitempty" xml:"projectId,omitempty"`
	// The name of the optimization project.
	//
	// example:
	//
	// dingtalk-qa
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The ID of the region where the project is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The status of the optimization project. Projects that can be queried are in the Active state.
	//
	// example:
	//
	// Active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The runtime mode, filter scope, and automation summary.
	Summary map[string]interface{} `json:"summary,omitempty" xml:"summary,omitempty"`
	// The update time.
	//
	// example:
	//
	// 2026-11-30T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s OptimizationProjectSummary) String() string {
	return dara.Prettify(s)
}

func (s OptimizationProjectSummary) GoString() string {
	return s.String()
}

func (s *OptimizationProjectSummary) GetAgentSpaceName() *string {
	return s.AgentSpaceName
}

func (s *OptimizationProjectSummary) GetCreateTime() *string {
	return s.CreateTime
}

func (s *OptimizationProjectSummary) GetDescription() *string {
	return s.Description
}

func (s *OptimizationProjectSummary) GetDisplayName() *string {
	return s.DisplayName
}

func (s *OptimizationProjectSummary) GetProjectId() *string {
	return s.ProjectId
}

func (s *OptimizationProjectSummary) GetProjectName() *string {
	return s.ProjectName
}

func (s *OptimizationProjectSummary) GetRegionId() *string {
	return s.RegionId
}

func (s *OptimizationProjectSummary) GetStatus() *string {
	return s.Status
}

func (s *OptimizationProjectSummary) GetSummary() map[string]interface{} {
	return s.Summary
}

func (s *OptimizationProjectSummary) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *OptimizationProjectSummary) SetAgentSpaceName(v string) *OptimizationProjectSummary {
	s.AgentSpaceName = &v
	return s
}

func (s *OptimizationProjectSummary) SetCreateTime(v string) *OptimizationProjectSummary {
	s.CreateTime = &v
	return s
}

func (s *OptimizationProjectSummary) SetDescription(v string) *OptimizationProjectSummary {
	s.Description = &v
	return s
}

func (s *OptimizationProjectSummary) SetDisplayName(v string) *OptimizationProjectSummary {
	s.DisplayName = &v
	return s
}

func (s *OptimizationProjectSummary) SetProjectId(v string) *OptimizationProjectSummary {
	s.ProjectId = &v
	return s
}

func (s *OptimizationProjectSummary) SetProjectName(v string) *OptimizationProjectSummary {
	s.ProjectName = &v
	return s
}

func (s *OptimizationProjectSummary) SetRegionId(v string) *OptimizationProjectSummary {
	s.RegionId = &v
	return s
}

func (s *OptimizationProjectSummary) SetStatus(v string) *OptimizationProjectSummary {
	s.Status = &v
	return s
}

func (s *OptimizationProjectSummary) SetSummary(v map[string]interface{}) *OptimizationProjectSummary {
	s.Summary = v
	return s
}

func (s *OptimizationProjectSummary) SetUpdateTime(v string) *OptimizationProjectSummary {
	s.UpdateTime = &v
	return s
}

func (s *OptimizationProjectSummary) Validate() error {
	return dara.Validate(s)
}
