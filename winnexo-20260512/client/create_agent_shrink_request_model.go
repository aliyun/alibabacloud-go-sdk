// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateAgentShrinkRequest
	GetAppToken() *string
	SetAvatarUrl(v string) *CreateAgentShrinkRequest
	GetAvatarUrl() *string
	SetBusinessAnalysisShrink(v string) *CreateAgentShrinkRequest
	GetBusinessAnalysisShrink() *string
	SetBusinessLogicsShrink(v string) *CreateAgentShrinkRequest
	GetBusinessLogicsShrink() *string
	SetConnectionCodesShrink(v string) *CreateAgentShrinkRequest
	GetConnectionCodesShrink() *string
	SetDepartmentId(v string) *CreateAgentShrinkRequest
	GetDepartmentId() *string
	SetDescription(v string) *CreateAgentShrinkRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateAgentShrinkRequest
	GetDisplayName() *string
	SetGraphName(v string) *CreateAgentShrinkRequest
	GetGraphName() *string
	SetJobDescription(v string) *CreateAgentShrinkRequest
	GetJobDescription() *string
	SetLinkedDirectoriesShrink(v string) *CreateAgentShrinkRequest
	GetLinkedDirectoriesShrink() *string
	SetOperatingObjectName(v string) *CreateAgentShrinkRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreateAgentShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateAgentShrinkRequest
	GetOpsUserId() *string
	SetPrimaryObjectType(v string) *CreateAgentShrinkRequest
	GetPrimaryObjectType() *string
	SetRecommendedSkillsShrink(v string) *CreateAgentShrinkRequest
	GetRecommendedSkillsShrink() *string
	SetRelationObjectTypesShrink(v string) *CreateAgentShrinkRequest
	GetRelationObjectTypesShrink() *string
	SetSkillsShrink(v string) *CreateAgentShrinkRequest
	GetSkillsShrink() *string
	SetTenantId(v string) *CreateAgentShrinkRequest
	GetTenantId() *string
}

type CreateAgentShrinkRequest struct {
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user through opsUserId or opsUserCode based on the application configuration.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The custom avatar URL of the digital employee. If omitted, the default avatar is used.
	//
	// example:
	//
	// https://example.com/agent-avatar.png
	AvatarUrl *string `json:"avatarUrl,omitempty" xml:"avatarUrl,omitempty"`
	// The list of business analysis references, such as business.analysis.customer_sales.
	BusinessAnalysisShrink *string `json:"businessAnalysis,omitempty" xml:"businessAnalysis,omitempty"`
	// The list of business logic references, such as business.logic.customer_status.
	BusinessLogicsShrink *string `json:"businessLogics,omitempty" xml:"businessLogics,omitempty"`
	// The list of application connection codes to be bound. The connections must be within the configurable scope of the current tenant.
	ConnectionCodesShrink *string `json:"connectionCodes,omitempty" xml:"connectionCodes,omitempty"`
	// The ID of a valid department in the current tenant, represented as a decimal string.
	//
	// example:
	//
	// 101
	DepartmentId *string `json:"departmentId,omitempty" xml:"departmentId,omitempty"`
	// The business description of the digital employee.
	//
	// example:
	//
	// Compile weekly sales reports
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The unique display name of the digital employee in the tenant, with a maximum of 100 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Sales Assistant
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name of the published graph. It can be omitted if no graph is bound, but must be provided when primaryObjectType is specified.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The responsibilities or job description of the digital employee.
	//
	// example:
	//
	// Follow up on sales opportunities
	JobDescription *string `json:"jobDescription,omitempty" xml:"jobDescription,omitempty"`
	// The list of root directory IDs of the enterprise knowledge base to be bound. The directories must be within the configurable scope of the current tenant.
	LinkedDirectoriesShrink *string `json:"linkedDirectories,omitempty" xml:"linkedDirectories,omitempty"`
	// The unique technical name of the digital employee in the tenant. It must start with a lowercase letter and can be followed by lowercase letters, digits, underscores, or hyphens, with a maximum of 100 characters. graph_schema_ is a reserved prefix for graphs.
	//
	// This parameter is required.
	//
	// example:
	//
	// sales_assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The user code of the proxied user in the tenant. Used only when the proxy identity type of the application is source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo user ID of the proxied user. Used only when the proxy identity type of the application is winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The technical name of the primary object type in the graph. It must be provided when associated object types, business logics, or business analyses are specified.
	//
	// example:
	//
	// customer
	PrimaryObjectType *string `json:"primaryObjectType,omitempty" xml:"primaryObjectType,omitempty"`
	// The list of skill codes recommended for display, with a maximum of 6 items. The skills must be enabled and should be enterprise-public skills or skills already bound to the employee.
	RecommendedSkillsShrink *string `json:"recommendedSkills,omitempty" xml:"recommendedSkills,omitempty"`
	// The list of technical names for associated object types. An empty list follows the graph inference rules.
	RelationObjectTypesShrink *string `json:"relationObjectTypes,omitempty" xml:"relationObjectTypes,omitempty"`
	// The list of skill codes to be bound. The skills must be within the configurable scope of the current tenant.
	SkillsShrink *string `json:"skills,omitempty" xml:"skills,omitempty"`
	// The ID of the target tenant. If omitted, the default tenant of the caller is used, and the caller must have access permissions for the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateAgentShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateAgentShrinkRequest) GetAvatarUrl() *string {
	return s.AvatarUrl
}

func (s *CreateAgentShrinkRequest) GetBusinessAnalysisShrink() *string {
	return s.BusinessAnalysisShrink
}

func (s *CreateAgentShrinkRequest) GetBusinessLogicsShrink() *string {
	return s.BusinessLogicsShrink
}

func (s *CreateAgentShrinkRequest) GetConnectionCodesShrink() *string {
	return s.ConnectionCodesShrink
}

func (s *CreateAgentShrinkRequest) GetDepartmentId() *string {
	return s.DepartmentId
}

func (s *CreateAgentShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateAgentShrinkRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateAgentShrinkRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *CreateAgentShrinkRequest) GetJobDescription() *string {
	return s.JobDescription
}

func (s *CreateAgentShrinkRequest) GetLinkedDirectoriesShrink() *string {
	return s.LinkedDirectoriesShrink
}

func (s *CreateAgentShrinkRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreateAgentShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateAgentShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateAgentShrinkRequest) GetPrimaryObjectType() *string {
	return s.PrimaryObjectType
}

func (s *CreateAgentShrinkRequest) GetRecommendedSkillsShrink() *string {
	return s.RecommendedSkillsShrink
}

func (s *CreateAgentShrinkRequest) GetRelationObjectTypesShrink() *string {
	return s.RelationObjectTypesShrink
}

func (s *CreateAgentShrinkRequest) GetSkillsShrink() *string {
	return s.SkillsShrink
}

func (s *CreateAgentShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateAgentShrinkRequest) SetAppToken(v string) *CreateAgentShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetAvatarUrl(v string) *CreateAgentShrinkRequest {
	s.AvatarUrl = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetBusinessAnalysisShrink(v string) *CreateAgentShrinkRequest {
	s.BusinessAnalysisShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetBusinessLogicsShrink(v string) *CreateAgentShrinkRequest {
	s.BusinessLogicsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetConnectionCodesShrink(v string) *CreateAgentShrinkRequest {
	s.ConnectionCodesShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetDepartmentId(v string) *CreateAgentShrinkRequest {
	s.DepartmentId = &v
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

func (s *CreateAgentShrinkRequest) SetGraphName(v string) *CreateAgentShrinkRequest {
	s.GraphName = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetJobDescription(v string) *CreateAgentShrinkRequest {
	s.JobDescription = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetLinkedDirectoriesShrink(v string) *CreateAgentShrinkRequest {
	s.LinkedDirectoriesShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetOperatingObjectName(v string) *CreateAgentShrinkRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetOpsUserCode(v string) *CreateAgentShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetOpsUserId(v string) *CreateAgentShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetPrimaryObjectType(v string) *CreateAgentShrinkRequest {
	s.PrimaryObjectType = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetRecommendedSkillsShrink(v string) *CreateAgentShrinkRequest {
	s.RecommendedSkillsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetRelationObjectTypesShrink(v string) *CreateAgentShrinkRequest {
	s.RelationObjectTypesShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetSkillsShrink(v string) *CreateAgentShrinkRequest {
	s.SkillsShrink = &v
	return s
}

func (s *CreateAgentShrinkRequest) SetTenantId(v string) *CreateAgentShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateAgentShrinkRequest) Validate() error {
	return dara.Validate(s)
}
