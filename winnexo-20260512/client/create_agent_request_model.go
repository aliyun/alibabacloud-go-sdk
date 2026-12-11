// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateAgentRequest
	GetAppToken() *string
	SetAvatarUrl(v string) *CreateAgentRequest
	GetAvatarUrl() *string
	SetBusinessAnalysis(v []*string) *CreateAgentRequest
	GetBusinessAnalysis() []*string
	SetBusinessLogics(v []*string) *CreateAgentRequest
	GetBusinessLogics() []*string
	SetConnectionCodes(v []*string) *CreateAgentRequest
	GetConnectionCodes() []*string
	SetDepartmentId(v string) *CreateAgentRequest
	GetDepartmentId() *string
	SetDescription(v string) *CreateAgentRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateAgentRequest
	GetDisplayName() *string
	SetGraphName(v string) *CreateAgentRequest
	GetGraphName() *string
	SetJobDescription(v string) *CreateAgentRequest
	GetJobDescription() *string
	SetLinkedDirectories(v []*string) *CreateAgentRequest
	GetLinkedDirectories() []*string
	SetOperatingObjectName(v string) *CreateAgentRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreateAgentRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateAgentRequest
	GetOpsUserId() *string
	SetPrimaryObjectType(v string) *CreateAgentRequest
	GetPrimaryObjectType() *string
	SetRecommendedSkills(v []*string) *CreateAgentRequest
	GetRecommendedSkills() []*string
	SetRelationObjectTypes(v []*string) *CreateAgentRequest
	GetRelationObjectTypes() []*string
	SetSkills(v []*string) *CreateAgentRequest
	GetSkills() []*string
	SetTenantId(v string) *CreateAgentRequest
	GetTenantId() *string
}

type CreateAgentRequest struct {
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
	BusinessAnalysis []*string `json:"businessAnalysis,omitempty" xml:"businessAnalysis,omitempty" type:"Repeated"`
	// The list of business logic references, such as business.logic.customer_status.
	BusinessLogics []*string `json:"businessLogics,omitempty" xml:"businessLogics,omitempty" type:"Repeated"`
	// The list of application connection codes to be bound. The connections must be within the configurable scope of the current tenant.
	ConnectionCodes []*string `json:"connectionCodes,omitempty" xml:"connectionCodes,omitempty" type:"Repeated"`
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
	LinkedDirectories []*string `json:"linkedDirectories,omitempty" xml:"linkedDirectories,omitempty" type:"Repeated"`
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
	RecommendedSkills []*string `json:"recommendedSkills,omitempty" xml:"recommendedSkills,omitempty" type:"Repeated"`
	// The list of technical names for associated object types. An empty list follows the graph inference rules.
	RelationObjectTypes []*string `json:"relationObjectTypes,omitempty" xml:"relationObjectTypes,omitempty" type:"Repeated"`
	// The list of skill codes to be bound. The skills must be within the configurable scope of the current tenant.
	Skills []*string `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// The ID of the target tenant. If omitted, the default tenant of the caller is used, and the caller must have access permissions for the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateAgentRequest) GetAvatarUrl() *string {
	return s.AvatarUrl
}

func (s *CreateAgentRequest) GetBusinessAnalysis() []*string {
	return s.BusinessAnalysis
}

func (s *CreateAgentRequest) GetBusinessLogics() []*string {
	return s.BusinessLogics
}

func (s *CreateAgentRequest) GetConnectionCodes() []*string {
	return s.ConnectionCodes
}

func (s *CreateAgentRequest) GetDepartmentId() *string {
	return s.DepartmentId
}

func (s *CreateAgentRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateAgentRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateAgentRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *CreateAgentRequest) GetJobDescription() *string {
	return s.JobDescription
}

func (s *CreateAgentRequest) GetLinkedDirectories() []*string {
	return s.LinkedDirectories
}

func (s *CreateAgentRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreateAgentRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateAgentRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateAgentRequest) GetPrimaryObjectType() *string {
	return s.PrimaryObjectType
}

func (s *CreateAgentRequest) GetRecommendedSkills() []*string {
	return s.RecommendedSkills
}

func (s *CreateAgentRequest) GetRelationObjectTypes() []*string {
	return s.RelationObjectTypes
}

func (s *CreateAgentRequest) GetSkills() []*string {
	return s.Skills
}

func (s *CreateAgentRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateAgentRequest) SetAppToken(v string) *CreateAgentRequest {
	s.AppToken = &v
	return s
}

func (s *CreateAgentRequest) SetAvatarUrl(v string) *CreateAgentRequest {
	s.AvatarUrl = &v
	return s
}

func (s *CreateAgentRequest) SetBusinessAnalysis(v []*string) *CreateAgentRequest {
	s.BusinessAnalysis = v
	return s
}

func (s *CreateAgentRequest) SetBusinessLogics(v []*string) *CreateAgentRequest {
	s.BusinessLogics = v
	return s
}

func (s *CreateAgentRequest) SetConnectionCodes(v []*string) *CreateAgentRequest {
	s.ConnectionCodes = v
	return s
}

func (s *CreateAgentRequest) SetDepartmentId(v string) *CreateAgentRequest {
	s.DepartmentId = &v
	return s
}

func (s *CreateAgentRequest) SetDescription(v string) *CreateAgentRequest {
	s.Description = &v
	return s
}

func (s *CreateAgentRequest) SetDisplayName(v string) *CreateAgentRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateAgentRequest) SetGraphName(v string) *CreateAgentRequest {
	s.GraphName = &v
	return s
}

func (s *CreateAgentRequest) SetJobDescription(v string) *CreateAgentRequest {
	s.JobDescription = &v
	return s
}

func (s *CreateAgentRequest) SetLinkedDirectories(v []*string) *CreateAgentRequest {
	s.LinkedDirectories = v
	return s
}

func (s *CreateAgentRequest) SetOperatingObjectName(v string) *CreateAgentRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreateAgentRequest) SetOpsUserCode(v string) *CreateAgentRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateAgentRequest) SetOpsUserId(v string) *CreateAgentRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateAgentRequest) SetPrimaryObjectType(v string) *CreateAgentRequest {
	s.PrimaryObjectType = &v
	return s
}

func (s *CreateAgentRequest) SetRecommendedSkills(v []*string) *CreateAgentRequest {
	s.RecommendedSkills = v
	return s
}

func (s *CreateAgentRequest) SetRelationObjectTypes(v []*string) *CreateAgentRequest {
	s.RelationObjectTypes = v
	return s
}

func (s *CreateAgentRequest) SetSkills(v []*string) *CreateAgentRequest {
	s.Skills = v
	return s
}

func (s *CreateAgentRequest) SetTenantId(v string) *CreateAgentRequest {
	s.TenantId = &v
	return s
}

func (s *CreateAgentRequest) Validate() error {
	return dara.Validate(s)
}
