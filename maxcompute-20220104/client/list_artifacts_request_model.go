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
	SetSearch(v string) *ListArtifactsRequest
	GetSearch() *string
	SetType(v string) *ListArtifactsRequest
	GetType() *string
}

type ListArtifactsRequest struct {
	// The archive filter condition for managed dashboards. This parameter requires `managedOnly=true`. Set this parameter to `true` to query archived dashboards, or `false` to query unarchived dashboards. If you omit this parameter, dashboards in both states are returned.
	Archived *bool `json:"archived,omitempty" xml:"archived,omitempty"`
	// Filters the results by conversation ID. Only artifacts generated in the specified conversation are returned. If you leave this parameter empty, all artifacts for the current account are returned.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// Specifies whether to return only managed dashboards. Default value: `false`. If you set this parameter to `true`, you can use the `archived` parameter to filter dashboards by archive status.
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
	// Queries records whose artifact titles contain the specified text. The text can be up to 200 characters in length. When you paginate through the results, use the same filter conditions as the first query.
	//
	// example:
	//
	// Order dashboard
	Search *string `json:"search,omitempty" xml:"search,omitempty"`
	// Filters the results by artifact type. Valid values: dataset, table, chart, dashboard, report, sql, python, maxframe, and udf. If you leave this parameter empty, artifacts of all types are returned.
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
