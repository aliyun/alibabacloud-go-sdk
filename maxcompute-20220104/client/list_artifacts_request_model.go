// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListArtifactsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArchived(v bool) *ListArtifactsRequest
	GetArchived() *bool
	SetConversationId(v string) *ListArtifactsRequest
	GetConversationId() *string
	SetManagedOnly(v bool) *ListArtifactsRequest
	GetManagedOnly() *bool
	SetMaxResults(v int32) *ListArtifactsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListArtifactsRequest
	GetNextToken() *string
	SetReportPath(v string) *ListArtifactsRequest
	GetReportPath() *string
	SetSearch(v string) *ListArtifactsRequest
	GetSearch() *string
	SetType(v string) *ListArtifactsRequest
	GetType() *string
}

type ListArtifactsRequest struct {
	// The archive filter condition for managed dashboards. This parameter requires managedOnly to be set to true. A value of true queries archived dashboards, and a value of false queries unarchived dashboards. If omitted, dashboards in both states are returned.
	Archived *bool `json:"archived,omitempty" xml:"archived,omitempty"`
	// Filters the results by conversation ID to return only the artifacts generated in the specified conversation. If left empty, all artifacts of the current account are returned.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// Specifies whether to return only managed dashboards. Default value: false. If set to true, you can use the archived parameter to filter dashboards by archive status.
	ManagedOnly *bool `json:"managedOnly,omitempty" xml:"managedOnly,omitempty"`
	// The maximum number of artifacts to return in the current request. Valid values: 1 to 200. Default value: 50.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Leave this parameter empty for the first query. For subsequent queries, pass the nextToken value returned in the previous response. If the returned nextToken is empty, no more data is available.
	//
	// example:
	//
	// eyJvZmZzZXQiOjUwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The file path of the shared report for a system task, which is obtained from the artifact list of the same system task conversation. If you specify this parameter, you must also specify conversationId.
	//
	// example:
	//
	// artifacts/1000000000000000#cn-shanghai#ma-exec-01jf8t2k6z1r3h5n7q9xb2cd4e/8f3e4a1c7b582d0690e2f431-m.md
	ReportPath *string `json:"reportPath,omitempty" xml:"reportPath,omitempty"`
	// Searches for records whose artifact titles contain the specified text. The text can be up to 200 characters in length. The filter conditions from the initial query are retained during pagination.
	//
	// example:
	//
	// Order Dashboard
	Search *string `json:"search,omitempty" xml:"search,omitempty"`
	// Filters the results by artifact type. Valid values: dataset, table, chart, dashboard, report, sql, python, maxframe, and udf. If left empty, artifacts of all types are returned.
	//
	// example:
	//
	// report
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListArtifactsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsRequest) GoString() string {
	return s.String()
}

func (s *ListArtifactsRequest) GetArchived() *bool {
	return s.Archived
}

func (s *ListArtifactsRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListArtifactsRequest) GetManagedOnly() *bool {
	return s.ManagedOnly
}

func (s *ListArtifactsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListArtifactsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListArtifactsRequest) GetReportPath() *string {
	return s.ReportPath
}

func (s *ListArtifactsRequest) GetSearch() *string {
	return s.Search
}

func (s *ListArtifactsRequest) GetType() *string {
	return s.Type
}

func (s *ListArtifactsRequest) SetArchived(v bool) *ListArtifactsRequest {
	s.Archived = &v
	return s
}

func (s *ListArtifactsRequest) SetConversationId(v string) *ListArtifactsRequest {
	s.ConversationId = &v
	return s
}

func (s *ListArtifactsRequest) SetManagedOnly(v bool) *ListArtifactsRequest {
	s.ManagedOnly = &v
	return s
}

func (s *ListArtifactsRequest) SetMaxResults(v int32) *ListArtifactsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListArtifactsRequest) SetNextToken(v string) *ListArtifactsRequest {
	s.NextToken = &v
	return s
}

func (s *ListArtifactsRequest) SetReportPath(v string) *ListArtifactsRequest {
	s.ReportPath = &v
	return s
}

func (s *ListArtifactsRequest) SetSearch(v string) *ListArtifactsRequest {
	s.Search = &v
	return s
}

func (s *ListArtifactsRequest) SetType(v string) *ListArtifactsRequest {
	s.Type = &v
	return s
}

func (s *ListArtifactsRequest) Validate() error {
	return dara.Validate(s)
}
