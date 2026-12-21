// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListArtifactsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArtifactPath(v string) *ListArtifactsRequest
	GetArtifactPath() *string
	SetMaxResults(v int32) *ListArtifactsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListArtifactsRequest
	GetNextToken() *string
}

type ListArtifactsRequest struct {
	// The path for which to list artifacts.
	//
	// This parameter is required.
	//
	// example:
	//
	// missions/mission-report-demo/artifacts
	ArtifactPath *string `json:"artifactPath,omitempty" xml:"artifactPath,omitempty"`
	// The maximum number of artifact entries to return per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token used to query the next page. Use the `nextToken` value from the previous response.
	//
	// example:
	//
	// agents/1234567890123456/de-report-demo/home/starops/missions/mission-report-demo/artifacts/summary.md
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListArtifactsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsRequest) GoString() string {
	return s.String()
}

func (s *ListArtifactsRequest) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *ListArtifactsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListArtifactsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListArtifactsRequest) SetArtifactPath(v string) *ListArtifactsRequest {
	s.ArtifactPath = &v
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

func (s *ListArtifactsRequest) Validate() error {
	return dara.Validate(s)
}
