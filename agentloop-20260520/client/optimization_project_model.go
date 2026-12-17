// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOptimizationProject interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpaceName(v string) *OptimizationProject
	GetAgentSpaceName() *string
	SetConfig(v map[string]interface{}) *OptimizationProject
	GetConfig() map[string]interface{}
	SetCreateTime(v string) *OptimizationProject
	GetCreateTime() *string
	SetDescription(v string) *OptimizationProject
	GetDescription() *string
	SetDisplayName(v string) *OptimizationProject
	GetDisplayName() *string
	SetProjectId(v string) *OptimizationProject
	GetProjectId() *string
	SetProjectName(v string) *OptimizationProject
	GetProjectName() *string
	SetRegionId(v string) *OptimizationProject
	GetRegionId() *string
	SetResources(v []*OptimizationProjectResource) *OptimizationProject
	GetResources() []*OptimizationProjectResource
	SetStatus(v string) *OptimizationProject
	GetStatus() *string
	SetSummary(v map[string]interface{}) *OptimizationProject
	GetSummary() map[string]interface{}
	SetUpdateTime(v string) *OptimizationProject
	GetUpdateTime() *string
}

type OptimizationProject struct {
	// The name of the associated AgentSpace.
	//
	// example:
	//
	// wx-coding
	AgentSpaceName *string `json:"agentSpaceName,omitempty" xml:"agentSpaceName,omitempty"`
	// The project configuration, including the trajectoryFilter object.
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-11-30T07:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The optimization project description.
	//
	// example:
	//
	// Improve issue identification and answer accuracy
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The optimization project display name.
	//
	// example:
	//
	// DingTalk Q&A optimization
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The optimization project ID.
	//
	// example:
	//
	// optproj_8829da60c21d48189a2c058fd61d83db
	ProjectId *string `json:"projectId,omitempty" xml:"projectId,omitempty"`
	// The optimization project name.
	//
	// example:
	//
	// dingtalk-qa
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The region where the project is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The directly associated resources.
	Resources []*OptimizationProjectResource `json:"resources,omitempty" xml:"resources,omitempty" type:"Repeated"`
	// Projects that can be queried are in the Active state.
	//
	// example:
	//
	// Active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The execution mode, filter scope, and automated summary.
	Summary map[string]interface{} `json:"summary,omitempty" xml:"summary,omitempty"`
	// The update time.
	//
	// example:
	//
	// 2026-11-30T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s OptimizationProject) String() string {
	return dara.Prettify(s)
}

func (s OptimizationProject) GoString() string {
	return s.String()
}

func (s *OptimizationProject) GetAgentSpaceName() *string {
	return s.AgentSpaceName
}

func (s *OptimizationProject) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *OptimizationProject) GetCreateTime() *string {
	return s.CreateTime
}

func (s *OptimizationProject) GetDescription() *string {
	return s.Description
}

func (s *OptimizationProject) GetDisplayName() *string {
	return s.DisplayName
}

func (s *OptimizationProject) GetProjectId() *string {
	return s.ProjectId
}

func (s *OptimizationProject) GetProjectName() *string {
	return s.ProjectName
}

func (s *OptimizationProject) GetRegionId() *string {
	return s.RegionId
}

func (s *OptimizationProject) GetResources() []*OptimizationProjectResource {
	return s.Resources
}

func (s *OptimizationProject) GetStatus() *string {
	return s.Status
}

func (s *OptimizationProject) GetSummary() map[string]interface{} {
	return s.Summary
}

func (s *OptimizationProject) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *OptimizationProject) SetAgentSpaceName(v string) *OptimizationProject {
	s.AgentSpaceName = &v
	return s
}

func (s *OptimizationProject) SetConfig(v map[string]interface{}) *OptimizationProject {
	s.Config = v
	return s
}

func (s *OptimizationProject) SetCreateTime(v string) *OptimizationProject {
	s.CreateTime = &v
	return s
}

func (s *OptimizationProject) SetDescription(v string) *OptimizationProject {
	s.Description = &v
	return s
}

func (s *OptimizationProject) SetDisplayName(v string) *OptimizationProject {
	s.DisplayName = &v
	return s
}

func (s *OptimizationProject) SetProjectId(v string) *OptimizationProject {
	s.ProjectId = &v
	return s
}

func (s *OptimizationProject) SetProjectName(v string) *OptimizationProject {
	s.ProjectName = &v
	return s
}

func (s *OptimizationProject) SetRegionId(v string) *OptimizationProject {
	s.RegionId = &v
	return s
}

func (s *OptimizationProject) SetResources(v []*OptimizationProjectResource) *OptimizationProject {
	s.Resources = v
	return s
}

func (s *OptimizationProject) SetStatus(v string) *OptimizationProject {
	s.Status = &v
	return s
}

func (s *OptimizationProject) SetSummary(v map[string]interface{}) *OptimizationProject {
	s.Summary = v
	return s
}

func (s *OptimizationProject) SetUpdateTime(v string) *OptimizationProject {
	s.UpdateTime = &v
	return s
}

func (s *OptimizationProject) Validate() error {
	if s.Resources != nil {
		for _, item := range s.Resources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
