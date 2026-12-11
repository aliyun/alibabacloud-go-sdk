// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *UpdateAgentRequest
	GetAgentId() *string
	SetAppToken(v string) *UpdateAgentRequest
	GetAppToken() *string
	SetAvatarUrl(v string) *UpdateAgentRequest
	GetAvatarUrl() *string
	SetBusinessAnalysis(v []*string) *UpdateAgentRequest
	GetBusinessAnalysis() []*string
	SetBusinessLogics(v []*string) *UpdateAgentRequest
	GetBusinessLogics() []*string
	SetClearDepartment(v bool) *UpdateAgentRequest
	GetClearDepartment() *bool
	SetConnectionCodes(v []*string) *UpdateAgentRequest
	GetConnectionCodes() []*string
	SetDepartmentId(v string) *UpdateAgentRequest
	GetDepartmentId() *string
	SetDescription(v string) *UpdateAgentRequest
	GetDescription() *string
	SetDisplayName(v string) *UpdateAgentRequest
	GetDisplayName() *string
	SetGraphName(v string) *UpdateAgentRequest
	GetGraphName() *string
	SetJobDescription(v string) *UpdateAgentRequest
	GetJobDescription() *string
	SetLinkedDirectories(v []*string) *UpdateAgentRequest
	GetLinkedDirectories() []*string
	SetOpsUserCode(v string) *UpdateAgentRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateAgentRequest
	GetOpsUserId() *string
	SetPrimaryObjectType(v string) *UpdateAgentRequest
	GetPrimaryObjectType() *string
	SetRecommendedSkills(v []*string) *UpdateAgentRequest
	GetRecommendedSkills() []*string
	SetRelationObjectTypes(v []*string) *UpdateAgentRequest
	GetRelationObjectTypes() []*string
	SetSkills(v []*string) *UpdateAgentRequest
	GetSkills() []*string
	SetTenantId(v string) *UpdateAgentRequest
	GetTenantId() *string
}

type UpdateAgentRequest struct {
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
	BusinessAnalysis []*string `json:"businessAnalysis,omitempty" xml:"businessAnalysis,omitempty" type:"Repeated"`
	// The list of business logic references. When modifying the graph object configuration, this list must be submitted together with the primary object type, related objects, and business analysis.
	BusinessLogics []*string `json:"businessLogics,omitempty" xml:"businessLogics,omitempty" type:"Repeated"`
	// Pass true to remove the department affiliation. You must not pass departmentId at the same time.
	//
	// example:
	//
	// true
	ClearDepartment *bool `json:"clearDepartment,omitempty" xml:"clearDepartment,omitempty"`
	// The list of associated application connection codes. Pass an empty array to clear explicit bindings.
	ConnectionCodes []*string `json:"connectionCodes,omitempty" xml:"connectionCodes,omitempty" type:"Repeated"`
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
	LinkedDirectories []*string `json:"linkedDirectories,omitempty" xml:"linkedDirectories,omitempty" type:"Repeated"`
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
	RecommendedSkills []*string `json:"recommendedSkills,omitempty" xml:"recommendedSkills,omitempty" type:"Repeated"`
	// The list of technical names for related object types. When modifying the graph object configuration, this list must be submitted together with the primary object type, business logic, and business analysis. An empty list follows the graph derivation rules.
	RelationObjectTypes []*string `json:"relationObjectTypes,omitempty" xml:"relationObjectTypes,omitempty" type:"Repeated"`
	// The list of associated skill codes. You can pass an empty array to remove explicit skill bindings. When changing associated skills, the system removes invalid recommended skill configurations.
	Skills []*string `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The ID of the target tenant. If omitted, the default tenant of the caller is used. The caller must have access permissions for the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAgentRequest) GoString() string {
	return s.String()
}

func (s *UpdateAgentRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *UpdateAgentRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateAgentRequest) GetAvatarUrl() *string {
	return s.AvatarUrl
}

func (s *UpdateAgentRequest) GetBusinessAnalysis() []*string {
	return s.BusinessAnalysis
}

func (s *UpdateAgentRequest) GetBusinessLogics() []*string {
	return s.BusinessLogics
}

func (s *UpdateAgentRequest) GetClearDepartment() *bool {
	return s.ClearDepartment
}

func (s *UpdateAgentRequest) GetConnectionCodes() []*string {
	return s.ConnectionCodes
}

func (s *UpdateAgentRequest) GetDepartmentId() *string {
	return s.DepartmentId
}

func (s *UpdateAgentRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateAgentRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateAgentRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *UpdateAgentRequest) GetJobDescription() *string {
	return s.JobDescription
}

func (s *UpdateAgentRequest) GetLinkedDirectories() []*string {
	return s.LinkedDirectories
}

func (s *UpdateAgentRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateAgentRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateAgentRequest) GetPrimaryObjectType() *string {
	return s.PrimaryObjectType
}

func (s *UpdateAgentRequest) GetRecommendedSkills() []*string {
	return s.RecommendedSkills
}

func (s *UpdateAgentRequest) GetRelationObjectTypes() []*string {
	return s.RelationObjectTypes
}

func (s *UpdateAgentRequest) GetSkills() []*string {
	return s.Skills
}

func (s *UpdateAgentRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateAgentRequest) SetAgentId(v string) *UpdateAgentRequest {
	s.AgentId = &v
	return s
}

func (s *UpdateAgentRequest) SetAppToken(v string) *UpdateAgentRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateAgentRequest) SetAvatarUrl(v string) *UpdateAgentRequest {
	s.AvatarUrl = &v
	return s
}

func (s *UpdateAgentRequest) SetBusinessAnalysis(v []*string) *UpdateAgentRequest {
	s.BusinessAnalysis = v
	return s
}

func (s *UpdateAgentRequest) SetBusinessLogics(v []*string) *UpdateAgentRequest {
	s.BusinessLogics = v
	return s
}

func (s *UpdateAgentRequest) SetClearDepartment(v bool) *UpdateAgentRequest {
	s.ClearDepartment = &v
	return s
}

func (s *UpdateAgentRequest) SetConnectionCodes(v []*string) *UpdateAgentRequest {
	s.ConnectionCodes = v
	return s
}

func (s *UpdateAgentRequest) SetDepartmentId(v string) *UpdateAgentRequest {
	s.DepartmentId = &v
	return s
}

func (s *UpdateAgentRequest) SetDescription(v string) *UpdateAgentRequest {
	s.Description = &v
	return s
}

func (s *UpdateAgentRequest) SetDisplayName(v string) *UpdateAgentRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateAgentRequest) SetGraphName(v string) *UpdateAgentRequest {
	s.GraphName = &v
	return s
}

func (s *UpdateAgentRequest) SetJobDescription(v string) *UpdateAgentRequest {
	s.JobDescription = &v
	return s
}

func (s *UpdateAgentRequest) SetLinkedDirectories(v []*string) *UpdateAgentRequest {
	s.LinkedDirectories = v
	return s
}

func (s *UpdateAgentRequest) SetOpsUserCode(v string) *UpdateAgentRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateAgentRequest) SetOpsUserId(v string) *UpdateAgentRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateAgentRequest) SetPrimaryObjectType(v string) *UpdateAgentRequest {
	s.PrimaryObjectType = &v
	return s
}

func (s *UpdateAgentRequest) SetRecommendedSkills(v []*string) *UpdateAgentRequest {
	s.RecommendedSkills = v
	return s
}

func (s *UpdateAgentRequest) SetRelationObjectTypes(v []*string) *UpdateAgentRequest {
	s.RelationObjectTypes = v
	return s
}

func (s *UpdateAgentRequest) SetSkills(v []*string) *UpdateAgentRequest {
	s.Skills = v
	return s
}

func (s *UpdateAgentRequest) SetTenantId(v string) *UpdateAgentRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateAgentRequest) Validate() error {
	return dara.Validate(s)
}
