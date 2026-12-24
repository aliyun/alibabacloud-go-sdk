// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArrayIndex(v string) *ListIncidentEventsRequest
	GetArrayIndex() *string
	SetDimension(v string) *ListIncidentEventsRequest
	GetDimension() *string
	SetEndTime(v int64) *ListIncidentEventsRequest
	GetEndTime() *int64
	SetGroupBy(v string) *ListIncidentEventsRequest
	GetGroupBy() *string
	SetIncidentUuid(v string) *ListIncidentEventsRequest
	GetIncidentUuid() *string
	SetLabels(v string) *ListIncidentEventsRequest
	GetLabels() *string
	SetMaxResults(v int32) *ListIncidentEventsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentEventsRequest
	GetNextToken() *string
	SetResourceDomain(v string) *ListIncidentEventsRequest
	GetResourceDomain() *string
	SetResourceEntityId(v string) *ListIncidentEventsRequest
	GetResourceEntityId() *string
	SetResourceEntityType(v string) *ListIncidentEventsRequest
	GetResourceEntityType() *string
	SetResourceProps(v string) *ListIncidentEventsRequest
	GetResourceProps() *string
	SetResourceTags(v string) *ListIncidentEventsRequest
	GetResourceTags() *string
	SetSeverity(v string) *ListIncidentEventsRequest
	GetSeverity() *string
	SetStartTime(v int64) *ListIncidentEventsRequest
	GetStartTime() *int64
	SetStatus(v int32) *ListIncidentEventsRequest
	GetStatus() *int32
	SetTextIndex(v string) *ListIncidentEventsRequest
	GetTextIndex() *string
	SetTitle(v string) *ListIncidentEventsRequest
	GetTitle() *string
	SetWorkspace(v string) *ListIncidentEventsRequest
	GetWorkspace() *string
}

type ListIncidentEventsRequest struct {
	// The array index used for filtering.
	//
	// example:
	//
	// 0
	ArrayIndex *string `json:"arrayIndex,omitempty" xml:"arrayIndex,omitempty"`
	// The dimension. Valid values: 1 (bill ID), 2 (order number), 3 (approval ticket), and 4 (invoice title).
	//
	// example:
	//
	// [\"API\",\"ParentUid\"]
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The end time of the query time range, inclusive. Use a UNIX timestamp in milliseconds. The maximum time span between the start time and end time is 30 days.
	//
	// example:
	//
	// 1782950400000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The field path.
	//
	// example:
	//
	// Region\"
	GroupBy *string `json:"groupBy,omitempty" xml:"groupBy,omitempty"`
	// The UUID of the associated incident used for filtering.
	//
	// example:
	//
	// a1b2c3d4-e5f6-7890-abcd-ef1234567890
	IncidentUuid *string `json:"incidentUuid,omitempty" xml:"incidentUuid,omitempty"`
	// Filters resources by labels. The available labels are described as follows:
	//
	// - metricCategory: the description of the metric category.
	//
	// - alertEnable: specifies whether to enable alerting.
	//
	// - alertUnit: the recommended alert unit.
	//
	// - unitFactor: the unit conversion factor.
	//
	// - minAlertPeriod: the minimum alert period.
	//
	// - productCategory: the product category.
	//
	// example:
	//
	// [{\"name\":\"productCategory\",\"value\":\"enhanced_nat_gateway\"}]
	Labels *string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The maximum number of results to return. The maximum value is 200.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// eyJjdXJzb3IiOjEwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The resource domain name.
	//
	// example:
	//
	// ecs
	ResourceDomain *string `json:"resourceDomain,omitempty" xml:"resourceDomain,omitempty"`
	// The resource entity ID.
	//
	// example:
	//
	// i-xxxxxxxxxxxx
	ResourceEntityId *string `json:"resourceEntityId,omitempty" xml:"resourceEntityId,omitempty"`
	// The resource entity type.
	//
	// example:
	//
	// instance
	ResourceEntityType *string `json:"resourceEntityType,omitempty" xml:"resourceEntityType,omitempty"`
	// The resource property conditions.
	//
	// example:
	//
	// {}
	ResourceProps *string `json:"resourceProps,omitempty" xml:"resourceProps,omitempty"`
	// The resource tags.
	//
	// example:
	//
	// [{"key":"env","value":"prod"}]
	ResourceTags *string `json:"resourceTags,omitempty" xml:"resourceTags,omitempty"`
	// The severity level.
	//
	// example:
	//
	// P1
	Severity *string `json:"severity,omitempty" xml:"severity,omitempty"`
	// The start time of the query time range, inclusive. Use a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1782864000000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// Filters events by status. Valid values: `1` (alert event), `2` (one-time event), and `100` (alert recovery event).
	//
	// example:
	//
	// 1
	Status *int32 `json:"status,omitempty" xml:"status,omitempty"`
	// The text index used for filtering.
	//
	// example:
	//
	// keyword
	TextIndex *string `json:"textIndex,omitempty" xml:"textIndex,omitempty"`
	// The session title.
	//
	// example:
	//
	// testLive
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListIncidentEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentEventsRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentEventsRequest) GetArrayIndex() *string {
	return s.ArrayIndex
}

func (s *ListIncidentEventsRequest) GetDimension() *string {
	return s.Dimension
}

func (s *ListIncidentEventsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListIncidentEventsRequest) GetGroupBy() *string {
	return s.GroupBy
}

func (s *ListIncidentEventsRequest) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *ListIncidentEventsRequest) GetLabels() *string {
	return s.Labels
}

func (s *ListIncidentEventsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentEventsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentEventsRequest) GetResourceDomain() *string {
	return s.ResourceDomain
}

func (s *ListIncidentEventsRequest) GetResourceEntityId() *string {
	return s.ResourceEntityId
}

func (s *ListIncidentEventsRequest) GetResourceEntityType() *string {
	return s.ResourceEntityType
}

func (s *ListIncidentEventsRequest) GetResourceProps() *string {
	return s.ResourceProps
}

func (s *ListIncidentEventsRequest) GetResourceTags() *string {
	return s.ResourceTags
}

func (s *ListIncidentEventsRequest) GetSeverity() *string {
	return s.Severity
}

func (s *ListIncidentEventsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListIncidentEventsRequest) GetStatus() *int32 {
	return s.Status
}

func (s *ListIncidentEventsRequest) GetTextIndex() *string {
	return s.TextIndex
}

func (s *ListIncidentEventsRequest) GetTitle() *string {
	return s.Title
}

func (s *ListIncidentEventsRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListIncidentEventsRequest) SetArrayIndex(v string) *ListIncidentEventsRequest {
	s.ArrayIndex = &v
	return s
}

func (s *ListIncidentEventsRequest) SetDimension(v string) *ListIncidentEventsRequest {
	s.Dimension = &v
	return s
}

func (s *ListIncidentEventsRequest) SetEndTime(v int64) *ListIncidentEventsRequest {
	s.EndTime = &v
	return s
}

func (s *ListIncidentEventsRequest) SetGroupBy(v string) *ListIncidentEventsRequest {
	s.GroupBy = &v
	return s
}

func (s *ListIncidentEventsRequest) SetIncidentUuid(v string) *ListIncidentEventsRequest {
	s.IncidentUuid = &v
	return s
}

func (s *ListIncidentEventsRequest) SetLabels(v string) *ListIncidentEventsRequest {
	s.Labels = &v
	return s
}

func (s *ListIncidentEventsRequest) SetMaxResults(v int32) *ListIncidentEventsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentEventsRequest) SetNextToken(v string) *ListIncidentEventsRequest {
	s.NextToken = &v
	return s
}

func (s *ListIncidentEventsRequest) SetResourceDomain(v string) *ListIncidentEventsRequest {
	s.ResourceDomain = &v
	return s
}

func (s *ListIncidentEventsRequest) SetResourceEntityId(v string) *ListIncidentEventsRequest {
	s.ResourceEntityId = &v
	return s
}

func (s *ListIncidentEventsRequest) SetResourceEntityType(v string) *ListIncidentEventsRequest {
	s.ResourceEntityType = &v
	return s
}

func (s *ListIncidentEventsRequest) SetResourceProps(v string) *ListIncidentEventsRequest {
	s.ResourceProps = &v
	return s
}

func (s *ListIncidentEventsRequest) SetResourceTags(v string) *ListIncidentEventsRequest {
	s.ResourceTags = &v
	return s
}

func (s *ListIncidentEventsRequest) SetSeverity(v string) *ListIncidentEventsRequest {
	s.Severity = &v
	return s
}

func (s *ListIncidentEventsRequest) SetStartTime(v int64) *ListIncidentEventsRequest {
	s.StartTime = &v
	return s
}

func (s *ListIncidentEventsRequest) SetStatus(v int32) *ListIncidentEventsRequest {
	s.Status = &v
	return s
}

func (s *ListIncidentEventsRequest) SetTextIndex(v string) *ListIncidentEventsRequest {
	s.TextIndex = &v
	return s
}

func (s *ListIncidentEventsRequest) SetTitle(v string) *ListIncidentEventsRequest {
	s.Title = &v
	return s
}

func (s *ListIncidentEventsRequest) SetWorkspace(v string) *ListIncidentEventsRequest {
	s.Workspace = &v
	return s
}

func (s *ListIncidentEventsRequest) Validate() error {
	return dara.Validate(s)
}
