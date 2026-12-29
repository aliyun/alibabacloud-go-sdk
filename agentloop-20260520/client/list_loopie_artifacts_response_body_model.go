// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoopieArtifactsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v []*ListLoopieArtifactsResponseBodyArtifacts) *ListLoopieArtifactsResponseBody
	GetArtifacts() []*ListLoopieArtifactsResponseBodyArtifacts
	SetMaxResults(v int32) *ListLoopieArtifactsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListLoopieArtifactsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListLoopieArtifactsResponseBody
	GetRequestId() *string
}

type ListLoopieArtifactsResponseBody struct {
	// The list of files and subdirectories in the current directory.
	//
	// example:
	//
	// [{"path":"threads/thread-abc123/report.md","size":2048,"lastModified":"2026-12-01T08:05:00Z","isDirectory":false}]
	Artifacts []*ListLoopieArtifactsResponseBodyArtifacts `json:"artifacts,omitempty" xml:"artifacts,omitempty" type:"Repeated"`
	// The maximum number of files and directories to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. If this parameter is not returned or is empty, it indicates that the last page is reached.
	//
	// example:
	//
	// token-example-002
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 7B6B5D4C-3F28-4AE2-9BCF-98B4A7A3C211
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListLoopieArtifactsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieArtifactsResponseBody) GoString() string {
	return s.String()
}

func (s *ListLoopieArtifactsResponseBody) GetArtifacts() []*ListLoopieArtifactsResponseBodyArtifacts {
	return s.Artifacts
}

func (s *ListLoopieArtifactsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListLoopieArtifactsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListLoopieArtifactsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLoopieArtifactsResponseBody) SetArtifacts(v []*ListLoopieArtifactsResponseBodyArtifacts) *ListLoopieArtifactsResponseBody {
	s.Artifacts = v
	return s
}

func (s *ListLoopieArtifactsResponseBody) SetMaxResults(v int32) *ListLoopieArtifactsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListLoopieArtifactsResponseBody) SetNextToken(v string) *ListLoopieArtifactsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListLoopieArtifactsResponseBody) SetRequestId(v string) *ListLoopieArtifactsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLoopieArtifactsResponseBody) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLoopieArtifactsResponseBodyArtifacts struct {
	// Indicates whether the item is a directory. A value of true indicates a directory, and a value of false indicates a file.
	//
	// example:
	//
	// false
	IsDirectory *bool `json:"isDirectory,omitempty" xml:"isDirectory,omitempty"`
	// The last modified time of the file. An empty string may be returned for a directory.
	//
	// example:
	//
	// 2026-12-01T08:05:00Z
	LastModified *string `json:"lastModified,omitempty" xml:"lastModified,omitempty"`
	// The relative path of the file or directory. When downloading a file, pass the file path as the artifactPath parameter.
	//
	// example:
	//
	// threads/thread-abc123/report.md
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The size of the file, in bytes.
	//
	// example:
	//
	// 2048
	Size *int64 `json:"size,omitempty" xml:"size,omitempty"`
}

func (s ListLoopieArtifactsResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieArtifactsResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) GetIsDirectory() *bool {
	return s.IsDirectory
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) GetLastModified() *string {
	return s.LastModified
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) GetPath() *string {
	return s.Path
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) GetSize() *int64 {
	return s.Size
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) SetIsDirectory(v bool) *ListLoopieArtifactsResponseBodyArtifacts {
	s.IsDirectory = &v
	return s
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) SetLastModified(v string) *ListLoopieArtifactsResponseBodyArtifacts {
	s.LastModified = &v
	return s
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) SetPath(v string) *ListLoopieArtifactsResponseBodyArtifacts {
	s.Path = &v
	return s
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) SetSize(v int64) *ListLoopieArtifactsResponseBodyArtifacts {
	s.Size = &v
	return s
}

func (s *ListLoopieArtifactsResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}
