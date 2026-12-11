// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArrayIndex(v string) *ListIncidentsRequest
	GetArrayIndex() *string
	SetEndTime(v int64) *ListIncidentsRequest
	GetEndTime() *int64
	SetMaxResults(v int32) *ListIncidentsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentsRequest
	GetNextToken() *string
	SetOperator(v string) *ListIncidentsRequest
	GetOperator() *string
	SetOwner(v string) *ListIncidentsRequest
	GetOwner() *string
	SetParticipant(v string) *ListIncidentsRequest
	GetParticipant() *string
	SetPlanId(v string) *ListIncidentsRequest
	GetPlanId() *string
	SetRelatedIncidentUuid(v string) *ListIncidentsRequest
	GetRelatedIncidentUuid() *string
	SetResourceDomain(v string) *ListIncidentsRequest
	GetResourceDomain() *string
	SetResourceEntityId(v string) *ListIncidentsRequest
	GetResourceEntityId() *string
	SetResourceEntityType(v string) *ListIncidentsRequest
	GetResourceEntityType() *string
	SetResourceProps(v string) *ListIncidentsRequest
	GetResourceProps() *string
	SetResourceTags(v string) *ListIncidentsRequest
	GetResourceTags() *string
	SetRootCauseCategory(v string) *ListIncidentsRequest
	GetRootCauseCategory() *string
	SetSeverity(v string) *ListIncidentsRequest
	GetSeverity() *string
	SetSolution(v string) *ListIncidentsRequest
	GetSolution() *string
	SetStartTime(v int64) *ListIncidentsRequest
	GetStartTime() *int64
	SetState(v string) *ListIncidentsRequest
	GetState() *string
	SetTags(v string) *ListIncidentsRequest
	GetTags() *string
	SetTextIndex(v string) *ListIncidentsRequest
	GetTextIndex() *string
	SetTitle(v string) *ListIncidentsRequest
	GetTitle() *string
	SetWorkspace(v string) *ListIncidentsRequest
	GetWorkspace() *string
}

type ListIncidentsRequest struct {
	// The array node index.
	//
	// example:
	//
	// 0
	ArrayIndex *string `json:"arrayIndex,omitempty" xml:"arrayIndex,omitempty"`
	// The effective end time.
	//
	// example:
	//
	// 1762949372000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The maximum number of results to return for the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// aW5jaWRlbnQtbmV4dC1wYWdlLTI=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The comparison operator that determines how to match tag values.
	//
	// example:
	//
	// lessThan
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// The memory owner.
	//
	// example:
	//
	// test
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The account ID of the participant.
	//
	// example:
	//
	// user-contact-001
	Participant *string `json:"participant,omitempty" xml:"participant,omitempty"`
	// The backup plan ID.
	//
	// example:
	//
	// 1300000107
	PlanId *string `json:"planId,omitempty" xml:"planId,omitempty"`
	// The UUID of the associated incident.
	//
	// example:
	//
	// The UUID of the target incident to disassociate.
	RelatedIncidentUuid *string `json:"relatedIncidentUuid,omitempty" xml:"relatedIncidentUuid,omitempty"`
	// The resource product, such as ECS.
	//
	// example:
	//
	// ECS
	ResourceDomain *string `json:"resourceDomain,omitempty" xml:"resourceDomain,omitempty"`
	// The resource entity ID.
	//
	// example:
	//
	// i-bp1234567890abcdef
	ResourceEntityId *string `json:"resourceEntityId,omitempty" xml:"resourceEntityId,omitempty"`
	// The resource entity type.
	//
	// example:
	//
	// ACS::ECS::Instance
	ResourceEntityType *string `json:"resourceEntityType,omitempty" xml:"resourceEntityType,omitempty"`
	// The list of resource properties.
	//
	// example:
	//
	// [{"resourceDomain":"ECS"}]
	ResourceProps *string `json:"resourceProps,omitempty" xml:"resourceProps,omitempty"`
	// The resource tags.
	//
	// example:
	//
	// [{"key":"env","value":"prod"}]
	ResourceTags *string `json:"resourceTags,omitempty" xml:"resourceTags,omitempty"`
	// The root cause category.
	//
	// example:
	//
	// CONFIGURATION_ERROR
	RootCauseCategory *string `json:"rootCauseCategory,omitempty" xml:"rootCauseCategory,omitempty"`
	// The severity level.
	//
	// example:
	//
	// P1
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
	// The solution description.
	//
	// example:
	//
	// Normal operation is restored after restarting the service
	Solution *string `json:"solution,omitempty" xml:"solution,omitempty"`
	// The effective start time.
	//
	// example:
	//
	// 1764296003000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The collector state.
	//
	// example:
	//
	// triggered
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The tag array.
	//
	// example:
	//
	// [{"key":"biz_line","value":"02 Cloud Payment Gateway"}]
	Tags *string `json:"tags,omitempty" xml:"tags,omitempty"`
	// The text node index.
	//
	// example:
	//
	// 0
	TextIndex *string `json:"textIndex,omitempty" xml:"textIndex,omitempty"`
	// The session title.
	//
	// example:
	//
	// testLive
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The workspace name.
	//
	// This parameter is required.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListIncidentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentsRequest) GetArrayIndex() *string {
	return s.ArrayIndex
}

func (s *ListIncidentsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListIncidentsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentsRequest) GetOperator() *string {
	return s.Operator
}

func (s *ListIncidentsRequest) GetOwner() *string {
	return s.Owner
}

func (s *ListIncidentsRequest) GetParticipant() *string {
	return s.Participant
}

func (s *ListIncidentsRequest) GetPlanId() *string {
	return s.PlanId
}

func (s *ListIncidentsRequest) GetRelatedIncidentUuid() *string {
	return s.RelatedIncidentUuid
}

func (s *ListIncidentsRequest) GetResourceDomain() *string {
	return s.ResourceDomain
}

func (s *ListIncidentsRequest) GetResourceEntityId() *string {
	return s.ResourceEntityId
}

func (s *ListIncidentsRequest) GetResourceEntityType() *string {
	return s.ResourceEntityType
}

func (s *ListIncidentsRequest) GetResourceProps() *string {
	return s.ResourceProps
}

func (s *ListIncidentsRequest) GetResourceTags() *string {
	return s.ResourceTags
}

func (s *ListIncidentsRequest) GetRootCauseCategory() *string {
	return s.RootCauseCategory
}

func (s *ListIncidentsRequest) GetSeverity() *string {
	return s.Severity
}

func (s *ListIncidentsRequest) GetSolution() *string {
	return s.Solution
}

func (s *ListIncidentsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListIncidentsRequest) GetState() *string {
	return s.State
}

func (s *ListIncidentsRequest) GetTags() *string {
	return s.Tags
}

func (s *ListIncidentsRequest) GetTextIndex() *string {
	return s.TextIndex
}

func (s *ListIncidentsRequest) GetTitle() *string {
	return s.Title
}

func (s *ListIncidentsRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListIncidentsRequest) SetArrayIndex(v string) *ListIncidentsRequest {
	s.ArrayIndex = &v
	return s
}

func (s *ListIncidentsRequest) SetEndTime(v int64) *ListIncidentsRequest {
	s.EndTime = &v
	return s
}

func (s *ListIncidentsRequest) SetMaxResults(v int32) *ListIncidentsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentsRequest) SetNextToken(v string) *ListIncidentsRequest {
	s.NextToken = &v
	return s
}

func (s *ListIncidentsRequest) SetOperator(v string) *ListIncidentsRequest {
	s.Operator = &v
	return s
}

func (s *ListIncidentsRequest) SetOwner(v string) *ListIncidentsRequest {
	s.Owner = &v
	return s
}

func (s *ListIncidentsRequest) SetParticipant(v string) *ListIncidentsRequest {
	s.Participant = &v
	return s
}

func (s *ListIncidentsRequest) SetPlanId(v string) *ListIncidentsRequest {
	s.PlanId = &v
	return s
}

func (s *ListIncidentsRequest) SetRelatedIncidentUuid(v string) *ListIncidentsRequest {
	s.RelatedIncidentUuid = &v
	return s
}

func (s *ListIncidentsRequest) SetResourceDomain(v string) *ListIncidentsRequest {
	s.ResourceDomain = &v
	return s
}

func (s *ListIncidentsRequest) SetResourceEntityId(v string) *ListIncidentsRequest {
	s.ResourceEntityId = &v
	return s
}

func (s *ListIncidentsRequest) SetResourceEntityType(v string) *ListIncidentsRequest {
	s.ResourceEntityType = &v
	return s
}

func (s *ListIncidentsRequest) SetResourceProps(v string) *ListIncidentsRequest {
	s.ResourceProps = &v
	return s
}

func (s *ListIncidentsRequest) SetResourceTags(v string) *ListIncidentsRequest {
	s.ResourceTags = &v
	return s
}

func (s *ListIncidentsRequest) SetRootCauseCategory(v string) *ListIncidentsRequest {
	s.RootCauseCategory = &v
	return s
}

func (s *ListIncidentsRequest) SetSeverity(v string) *ListIncidentsRequest {
	s.Severity = &v
	return s
}

func (s *ListIncidentsRequest) SetSolution(v string) *ListIncidentsRequest {
	s.Solution = &v
	return s
}

func (s *ListIncidentsRequest) SetStartTime(v int64) *ListIncidentsRequest {
	s.StartTime = &v
	return s
}

func (s *ListIncidentsRequest) SetState(v string) *ListIncidentsRequest {
	s.State = &v
	return s
}

func (s *ListIncidentsRequest) SetTags(v string) *ListIncidentsRequest {
	s.Tags = &v
	return s
}

func (s *ListIncidentsRequest) SetTextIndex(v string) *ListIncidentsRequest {
	s.TextIndex = &v
	return s
}

func (s *ListIncidentsRequest) SetTitle(v string) *ListIncidentsRequest {
	s.Title = &v
	return s
}

func (s *ListIncidentsRequest) SetWorkspace(v string) *ListIncidentsRequest {
	s.Workspace = &v
	return s
}

func (s *ListIncidentsRequest) Validate() error {
	return dara.Validate(s)
}
