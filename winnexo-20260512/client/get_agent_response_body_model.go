// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *GetAgentResponseBody
	GetAgentId() *string
	SetAuthMode(v string) *GetAgentResponseBody
	GetAuthMode() *string
	SetAvatarUrl(v string) *GetAgentResponseBody
	GetAvatarUrl() *string
	SetBusinessAnalysis(v []*string) *GetAgentResponseBody
	GetBusinessAnalysis() []*string
	SetBusinessLogics(v []*string) *GetAgentResponseBody
	GetBusinessLogics() []*string
	SetCode(v string) *GetAgentResponseBody
	GetCode() *string
	SetConnectionCodes(v []*string) *GetAgentResponseBody
	GetConnectionCodes() []*string
	SetDepartmentId(v string) *GetAgentResponseBody
	GetDepartmentId() *string
	SetDescription(v string) *GetAgentResponseBody
	GetDescription() *string
	SetDisplayName(v string) *GetAgentResponseBody
	GetDisplayName() *string
	SetGmtCreate(v string) *GetAgentResponseBody
	GetGmtCreate() *string
	SetGmtModified(v string) *GetAgentResponseBody
	GetGmtModified() *string
	SetGraphName(v string) *GetAgentResponseBody
	GetGraphName() *string
	SetIsActive(v bool) *GetAgentResponseBody
	GetIsActive() *bool
	SetJobDescription(v string) *GetAgentResponseBody
	GetJobDescription() *string
	SetLinkedDirectories(v []*string) *GetAgentResponseBody
	GetLinkedDirectories() []*string
	SetMessage(v string) *GetAgentResponseBody
	GetMessage() *string
	SetOperatingObjectName(v string) *GetAgentResponseBody
	GetOperatingObjectName() *string
	SetPrimaryObjectType(v string) *GetAgentResponseBody
	GetPrimaryObjectType() *string
	SetRecommendedSkills(v []*string) *GetAgentResponseBody
	GetRecommendedSkills() []*string
	SetRelationObjectTypes(v []*string) *GetAgentResponseBody
	GetRelationObjectTypes() []*string
	SetRequestId(v string) *GetAgentResponseBody
	GetRequestId() *string
	SetSkills(v []*string) *GetAgentResponseBody
	GetSkills() []*string
}

type GetAgentResponseBody struct {
	// The ID of the digital worker, represented as a decimal string.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The authorization mode for using the worker. SPECIFIED_USERS indicates specified users, and ALL_USERS indicates all users.
	//
	// example:
	//
	// SPECIFIED_USERS
	AuthMode *string `json:"authMode,omitempty" xml:"authMode,omitempty"`
	// The avatar URL of the digital worker. This field is an empty string if no custom avatar is set.
	//
	// example:
	//
	// https://example.com/agent-avatar.png
	AvatarUrl *string `json:"avatarUrl,omitempty" xml:"avatarUrl,omitempty"`
	// The list of configured business analysis references.
	BusinessAnalysis []*string `json:"businessAnalysis,omitempty" xml:"businessAnalysis,omitempty" type:"Repeated"`
	// The list of configured business logic references.
	BusinessLogics []*string `json:"businessLogics,omitempty" xml:"businessLogics,omitempty" type:"Repeated"`
	// The business execution status code. The value is 200 if the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The list of codes of associated application connections. If the name bindings of historical workers with the same name cannot be distinguished, this list does not return valid binding values.
	ConnectionCodes []*string `json:"connectionCodes,omitempty" xml:"connectionCodes,omitempty" type:"Repeated"`
	// The ID of the valid position department to which the worker belongs, represented as a decimal string. This field is empty if the worker does not belong to a valid department.
	//
	// example:
	//
	// 101
	DepartmentId *string `json:"departmentId,omitempty" xml:"departmentId,omitempty"`
	// The business description of the digital worker.
	//
	// example:
	//
	// Compile weekly sales reports
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the digital worker.
	//
	// example:
	//
	// Sales Assistant
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The creation time of the digital worker, in RFC 3339 format in the UTC time zone, ending with Z.
	//
	// example:
	//
	// 2026-11-24T04:30:00Z
	GmtCreate *string `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// The time when the digital worker was last modified, in RFC 3339 format in the UTC time zone, ending with Z.
	//
	// example:
	//
	// 2026-11-24T04:40:00Z
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// The technical name of the graph bound to the worker. This field is empty if no graph is bound.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// Indicates whether the digital worker is enabled.
	//
	// example:
	//
	// true
	IsActive *bool `json:"isActive,omitempty" xml:"isActive,omitempty"`
	// The responsibility or job description of the digital worker.
	//
	// example:
	//
	// Follow up on sales opportunities
	JobDescription *string `json:"jobDescription,omitempty" xml:"jobDescription,omitempty"`
	// The list of root directory IDs of the enterprise knowledge base explicitly bound to the worker.
	LinkedDirectories []*string `json:"linkedDirectories,omitempty" xml:"linkedDirectories,omitempty" type:"Repeated"`
	// The business result description.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The technical name of the digital worker.
	//
	// example:
	//
	// sales_assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The technical name of the configured primary object type.
	//
	// example:
	//
	// customer
	PrimaryObjectType *string `json:"primaryObjectType,omitempty" xml:"primaryObjectType,omitempty"`
	// The list of codes of skills recommended for display. If the name bindings of historical workers with the same name cannot be distinguished, this list does not return valid binding values.
	RecommendedSkills []*string `json:"recommendedSkills,omitempty" xml:"recommendedSkills,omitempty" type:"Repeated"`
	// The list of technical names of associated object types.
	RelationObjectTypes []*string `json:"relationObjectTypes,omitempty" xml:"relationObjectTypes,omitempty" type:"Repeated"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of codes of associated skills. If the name bindings of historical workers with the same name cannot be distinguished, this list does not return valid binding values.
	Skills []*string `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
}

func (s GetAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentResponseBody) GetAgentId() *string {
	return s.AgentId
}

func (s *GetAgentResponseBody) GetAuthMode() *string {
	return s.AuthMode
}

func (s *GetAgentResponseBody) GetAvatarUrl() *string {
	return s.AvatarUrl
}

func (s *GetAgentResponseBody) GetBusinessAnalysis() []*string {
	return s.BusinessAnalysis
}

func (s *GetAgentResponseBody) GetBusinessLogics() []*string {
	return s.BusinessLogics
}

func (s *GetAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAgentResponseBody) GetConnectionCodes() []*string {
	return s.ConnectionCodes
}

func (s *GetAgentResponseBody) GetDepartmentId() *string {
	return s.DepartmentId
}

func (s *GetAgentResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetAgentResponseBody) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetAgentResponseBody) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAgentResponseBody) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAgentResponseBody) GetGraphName() *string {
	return s.GraphName
}

func (s *GetAgentResponseBody) GetIsActive() *bool {
	return s.IsActive
}

func (s *GetAgentResponseBody) GetJobDescription() *string {
	return s.JobDescription
}

func (s *GetAgentResponseBody) GetLinkedDirectories() []*string {
	return s.LinkedDirectories
}

func (s *GetAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAgentResponseBody) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *GetAgentResponseBody) GetPrimaryObjectType() *string {
	return s.PrimaryObjectType
}

func (s *GetAgentResponseBody) GetRecommendedSkills() []*string {
	return s.RecommendedSkills
}

func (s *GetAgentResponseBody) GetRelationObjectTypes() []*string {
	return s.RelationObjectTypes
}

func (s *GetAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentResponseBody) GetSkills() []*string {
	return s.Skills
}

func (s *GetAgentResponseBody) SetAgentId(v string) *GetAgentResponseBody {
	s.AgentId = &v
	return s
}

func (s *GetAgentResponseBody) SetAuthMode(v string) *GetAgentResponseBody {
	s.AuthMode = &v
	return s
}

func (s *GetAgentResponseBody) SetAvatarUrl(v string) *GetAgentResponseBody {
	s.AvatarUrl = &v
	return s
}

func (s *GetAgentResponseBody) SetBusinessAnalysis(v []*string) *GetAgentResponseBody {
	s.BusinessAnalysis = v
	return s
}

func (s *GetAgentResponseBody) SetBusinessLogics(v []*string) *GetAgentResponseBody {
	s.BusinessLogics = v
	return s
}

func (s *GetAgentResponseBody) SetCode(v string) *GetAgentResponseBody {
	s.Code = &v
	return s
}

func (s *GetAgentResponseBody) SetConnectionCodes(v []*string) *GetAgentResponseBody {
	s.ConnectionCodes = v
	return s
}

func (s *GetAgentResponseBody) SetDepartmentId(v string) *GetAgentResponseBody {
	s.DepartmentId = &v
	return s
}

func (s *GetAgentResponseBody) SetDescription(v string) *GetAgentResponseBody {
	s.Description = &v
	return s
}

func (s *GetAgentResponseBody) SetDisplayName(v string) *GetAgentResponseBody {
	s.DisplayName = &v
	return s
}

func (s *GetAgentResponseBody) SetGmtCreate(v string) *GetAgentResponseBody {
	s.GmtCreate = &v
	return s
}

func (s *GetAgentResponseBody) SetGmtModified(v string) *GetAgentResponseBody {
	s.GmtModified = &v
	return s
}

func (s *GetAgentResponseBody) SetGraphName(v string) *GetAgentResponseBody {
	s.GraphName = &v
	return s
}

func (s *GetAgentResponseBody) SetIsActive(v bool) *GetAgentResponseBody {
	s.IsActive = &v
	return s
}

func (s *GetAgentResponseBody) SetJobDescription(v string) *GetAgentResponseBody {
	s.JobDescription = &v
	return s
}

func (s *GetAgentResponseBody) SetLinkedDirectories(v []*string) *GetAgentResponseBody {
	s.LinkedDirectories = v
	return s
}

func (s *GetAgentResponseBody) SetMessage(v string) *GetAgentResponseBody {
	s.Message = &v
	return s
}

func (s *GetAgentResponseBody) SetOperatingObjectName(v string) *GetAgentResponseBody {
	s.OperatingObjectName = &v
	return s
}

func (s *GetAgentResponseBody) SetPrimaryObjectType(v string) *GetAgentResponseBody {
	s.PrimaryObjectType = &v
	return s
}

func (s *GetAgentResponseBody) SetRecommendedSkills(v []*string) *GetAgentResponseBody {
	s.RecommendedSkills = v
	return s
}

func (s *GetAgentResponseBody) SetRelationObjectTypes(v []*string) *GetAgentResponseBody {
	s.RelationObjectTypes = v
	return s
}

func (s *GetAgentResponseBody) SetRequestId(v string) *GetAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentResponseBody) SetSkills(v []*string) *GetAgentResponseBody {
	s.Skills = v
	return s
}

func (s *GetAgentResponseBody) Validate() error {
	return dara.Validate(s)
}
