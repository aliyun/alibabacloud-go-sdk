// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAgentShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *UpdateAgentShrinkRequest
	GetAgentId() *string
	SetAppToken(v string) *UpdateAgentShrinkRequest
	GetAppToken() *string
	SetAvatarUrl(v string) *UpdateAgentShrinkRequest
	GetAvatarUrl() *string
	SetBusinessAnalysisShrink(v string) *UpdateAgentShrinkRequest
	GetBusinessAnalysisShrink() *string
	SetBusinessLogicsShrink(v string) *UpdateAgentShrinkRequest
	GetBusinessLogicsShrink() *string
	SetClearDepartment(v bool) *UpdateAgentShrinkRequest
	GetClearDepartment() *bool
	SetConnectionCodesShrink(v string) *UpdateAgentShrinkRequest
	GetConnectionCodesShrink() *string
	SetDepartmentId(v string) *UpdateAgentShrinkRequest
	GetDepartmentId() *string
	SetDescription(v string) *UpdateAgentShrinkRequest
	GetDescription() *string
	SetDisplayName(v string) *UpdateAgentShrinkRequest
	GetDisplayName() *string
	SetGraphName(v string) *UpdateAgentShrinkRequest
	GetGraphName() *string
	SetJobDescription(v string) *UpdateAgentShrinkRequest
	GetJobDescription() *string
	SetLinkedDirectoriesShrink(v string) *UpdateAgentShrinkRequest
	GetLinkedDirectoriesShrink() *string
	SetOpsUserCode(v string) *UpdateAgentShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateAgentShrinkRequest
	GetOpsUserId() *string
	SetPrimaryObjectType(v string) *UpdateAgentShrinkRequest
	GetPrimaryObjectType() *string
	SetRecommendedSkillsShrink(v string) *UpdateAgentShrinkRequest
	GetRecommendedSkillsShrink() *string
	SetRelationObjectTypesShrink(v string) *UpdateAgentShrinkRequest
	GetRelationObjectTypesShrink() *string
	SetSkillsShrink(v string) *UpdateAgentShrinkRequest
	GetSkillsShrink() *string
	SetTenantId(v string) *UpdateAgentShrinkRequest
	GetTenantId() *string
}

type UpdateAgentShrinkRequest struct {
	// The ID of the digital employee. Use a decimal string.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user through opsUserId or opsUserCode based on the application configuration.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The avatar URL of the digital employee. You can pass an empty string to restore the default avatar during editing.
	//
	// example:
	//
	// https://example.com/agent-avatar.png
	AvatarUrl *string `json:"avatarUrl,omitempty" xml:"avatarUrl,omitempty"`
	// The list of business analysis references. When modifying the graph object configuration, this list must be submitted together with the primary object type, related objects, and business logic.
	BusinessAnalysisShrink *string `json:"businessAnalysis,omitempty" xml:"businessAnalysis,omitempty"`
	// The list of business logic references. When modifying the graph object configuration, this list must be submitted together with the primary object type, related objects, and business analysis.
	BusinessLogicsShrink *string `json:"businessLogics,omitempty" xml:"businessLogics,omitempty"`
	// Pass true to remove the department affiliation. You must not pass departmentId at the same time.
	//
	// example:
	//
	// true
	ClearDepartment *bool `json:"clearDepartment,omitempty" xml:"clearDepartment,omitempty"`
	// The list of associated application connection codes. Pass an empty array to clear explicit bindings.
	ConnectionCodesShrink *string `json:"connectionCodes,omitempty" xml:"connectionCodes,omitempty"`
	// The ID of a valid position department in the current tenant. Use a decimal string. This parameter is mutually exclusive with setting clearDepartment to true.
	//
	// example:
	//
	// 101
	DepartmentId *string `json:"departmentId,omitempty" xml:"departmentId,omitempty"`
	// The business description of the digital employee. You can pass an empty string to clear it during editing.
	//
	// example:
	//
	// Compile sales weekly reports
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The unique display name of the digital employee within the tenant. Maximum length: 100 characters.
	//
	// example:
	//
	// Sales Assistant
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name of the published graph. You can establish a binding for an employee who is not yet bound to a graph. If already bound, you can only pass the original technical name of the graph.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The responsibilities or job description of the digital employee. You can pass an empty string to clear it during editing.
	//
	// example:
	//
	// Follow up on sales opportunities
	JobDescription *string `json:"jobDescription,omitempty" xml:"jobDescription,omitempty"`
	// The list of explicitly bound enterprise knowledge base root directory IDs. Pass an empty array to clear the bindings.
	LinkedDirectoriesShrink *string `json:"linkedDirectories,omitempty" xml:"linkedDirectories,omitempty"`
	// The user code of the proxied user within the tenant. This parameter is used only when the proxy identity type of the application is source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo user ID of the proxied user. This parameter is used only when the proxy identity type of the application is winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The technical name of the primary object type in the graph. When modifying the primary object, related objects, business logic, or business analysis, you must provide primaryObjectType, relationObjectTypes, businessLogics, and businessAnalysis simultaneously.
	//
	// example:
	//
	// customer
	PrimaryObjectType *string `json:"primaryObjectType,omitempty" xml:"primaryObjectType,omitempty"`
	// The list of skill codes recommended for display, up to 6 items. The skills must be enabled and should be enterprise-public skills or skills already bound to the employee. You can pass an empty array to clear explicit recommendation configurations.
	RecommendedSkillsShrink *string `json:"recommendedSkills,omitempty" xml:"recommendedSkills,omitempty"`
	// The list of technical names for related object types. When modifying the graph object configuration, this list must be submitted together with the primary object type, business logic, and business analysis. An empty list follows the graph derivation rules.
	RelationObjectTypesShrink *string `json:"relationObjectTypes,omitempty" xml:"relationObjectTypes,omitempty"`
	// The list of associated skill codes. You can pass an empty array to remove explicit skill bindings. When changing associated skills, the system removes invalid recommended skill configurations.
	SkillsShrink *string `json:"skills,omitempty" xml:"skills,omitempty"`
	// The ID of the target tenant. If omitted, the default tenant of the caller is used. The caller must have access permissions for the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateAgentShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAgentShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateAgentShrinkRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *UpdateAgentShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateAgentShrinkRequest) GetAvatarUrl() *string {
	return s.AvatarUrl
}

func (s *UpdateAgentShrinkRequest) GetBusinessAnalysisShrink() *string {
	return s.BusinessAnalysisShrink
}

func (s *UpdateAgentShrinkRequest) GetBusinessLogicsShrink() *string {
	return s.BusinessLogicsShrink
}

func (s *UpdateAgentShrinkRequest) GetClearDepartment() *bool {
	return s.ClearDepartment
}

func (s *UpdateAgentShrinkRequest) GetConnectionCodesShrink() *string {
	return s.ConnectionCodesShrink
}

func (s *UpdateAgentShrinkRequest) GetDepartmentId() *string {
	return s.DepartmentId
}

func (s *UpdateAgentShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateAgentShrinkRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateAgentShrinkRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *UpdateAgentShrinkRequest) GetJobDescription() *string {
	return s.JobDescription
}

func (s *UpdateAgentShrinkRequest) GetLinkedDirectoriesShrink() *string {
	return s.LinkedDirectoriesShrink
}

func (s *UpdateAgentShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateAgentShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateAgentShrinkRequest) GetPrimaryObjectType() *string {
	return s.PrimaryObjectType
}

func (s *UpdateAgentShrinkRequest) GetRecommendedSkillsShrink() *string {
	return s.RecommendedSkillsShrink
}

func (s *UpdateAgentShrinkRequest) GetRelationObjectTypesShrink() *string {
	return s.RelationObjectTypesShrink
}

func (s *UpdateAgentShrinkRequest) GetSkillsShrink() *string {
	return s.SkillsShrink
}

func (s *UpdateAgentShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateAgentShrinkRequest) SetAgentId(v string) *UpdateAgentShrinkRequest {
	s.AgentId = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetAppToken(v string) *UpdateAgentShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetAvatarUrl(v string) *UpdateAgentShrinkRequest {
	s.AvatarUrl = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetBusinessAnalysisShrink(v string) *UpdateAgentShrinkRequest {
	s.BusinessAnalysisShrink = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetBusinessLogicsShrink(v string) *UpdateAgentShrinkRequest {
	s.BusinessLogicsShrink = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetClearDepartment(v bool) *UpdateAgentShrinkRequest {
	s.ClearDepartment = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetConnectionCodesShrink(v string) *UpdateAgentShrinkRequest {
	s.ConnectionCodesShrink = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetDepartmentId(v string) *UpdateAgentShrinkRequest {
	s.DepartmentId = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetDescription(v string) *UpdateAgentShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetDisplayName(v string) *UpdateAgentShrinkRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetGraphName(v string) *UpdateAgentShrinkRequest {
	s.GraphName = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetJobDescription(v string) *UpdateAgentShrinkRequest {
	s.JobDescription = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetLinkedDirectoriesShrink(v string) *UpdateAgentShrinkRequest {
	s.LinkedDirectoriesShrink = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetOpsUserCode(v string) *UpdateAgentShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetOpsUserId(v string) *UpdateAgentShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetPrimaryObjectType(v string) *UpdateAgentShrinkRequest {
	s.PrimaryObjectType = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetRecommendedSkillsShrink(v string) *UpdateAgentShrinkRequest {
	s.RecommendedSkillsShrink = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetRelationObjectTypesShrink(v string) *UpdateAgentShrinkRequest {
	s.RelationObjectTypesShrink = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetSkillsShrink(v string) *UpdateAgentShrinkRequest {
	s.SkillsShrink = &v
	return s
}

func (s *UpdateAgentShrinkRequest) SetTenantId(v string) *UpdateAgentShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateAgentShrinkRequest) Validate() error {
	return dara.Validate(s)
}
