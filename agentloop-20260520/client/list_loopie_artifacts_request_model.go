// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoopieArtifactsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArtifactPath(v string) *ListLoopieArtifactsRequest
	GetArtifactPath() *string
	SetMaxResults(v int32) *ListLoopieArtifactsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListLoopieArtifactsRequest
	GetNextToken() *string
}

type ListLoopieArtifactsRequest struct {
	// The path of the folder to list. You can specify threads/{threadId}/ or upload/ and their subdirectories. The maximum length of the path is 1,024 bytes.
	//
	// This parameter is required.
	//
	// example:
	//
	// threads/thread-abc123/
	ArtifactPath *string `json:"artifactPath,omitempty" xml:"artifactPath,omitempty"`
	// The maximum number of files and folders to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Omit this parameter for the first query. For subsequent queries in the same folder, pass the nextToken value from the previous response.
	//
	// example:
	//
	// token-example-001
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListLoopieArtifactsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieArtifactsRequest) GoString() string {
	return s.String()
}

func (s *ListLoopieArtifactsRequest) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *ListLoopieArtifactsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListLoopieArtifactsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListLoopieArtifactsRequest) SetArtifactPath(v string) *ListLoopieArtifactsRequest {
	s.ArtifactPath = &v
	return s
}

func (s *ListLoopieArtifactsRequest) SetMaxResults(v int32) *ListLoopieArtifactsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListLoopieArtifactsRequest) SetNextToken(v string) *ListLoopieArtifactsRequest {
	s.NextToken = &v
	return s
}

func (s *ListLoopieArtifactsRequest) Validate() error {
	return dara.Validate(s)
}
