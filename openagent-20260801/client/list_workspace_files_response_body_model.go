// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceFilesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListWorkspaceFilesResponseBodyData) *ListWorkspaceFilesResponseBody
	GetData() *ListWorkspaceFilesResponseBodyData
	SetRequestId(v string) *ListWorkspaceFilesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListWorkspaceFilesResponseBody
	GetSuccess() *bool
}

type ListWorkspaceFilesResponseBody struct {
	// The list of session workspace files and pagination information.
	//
	// This parameter is required.
	Data *ListWorkspaceFilesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success.
	//
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListWorkspaceFilesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceFilesResponseBody) GoString() string {
	return s.String()
}

func (s *ListWorkspaceFilesResponseBody) GetData() *ListWorkspaceFilesResponseBodyData {
	return s.Data
}

func (s *ListWorkspaceFilesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListWorkspaceFilesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListWorkspaceFilesResponseBody) SetData(v *ListWorkspaceFilesResponseBodyData) *ListWorkspaceFilesResponseBody {
	s.Data = v
	return s
}

func (s *ListWorkspaceFilesResponseBody) SetRequestId(v string) *ListWorkspaceFilesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListWorkspaceFilesResponseBody) SetSuccess(v bool) *ListWorkspaceFilesResponseBody {
	s.Success = &v
	return s
}

func (s *ListWorkspaceFilesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListWorkspaceFilesResponseBodyData struct {
	// The list of workspace file entries.
	Files []*ListWorkspaceFilesResponseBodyDataFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
	// The maximum number of entries returned on a single page for the current query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor for the next page. If this parameter is empty or not returned, the last page has been reached.
	//
	// example:
	//
	// eyJjdXJzb3IiOiJleGFtcGxlIn0=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The session ID. You can obtain the session ID by calling CreateSession or ListSessions.
	//
	// This parameter is required.
	//
	// example:
	//
	// session_example_001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
}

func (s ListWorkspaceFilesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceFilesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListWorkspaceFilesResponseBodyData) GetFiles() []*ListWorkspaceFilesResponseBodyDataFiles {
	return s.Files
}

func (s *ListWorkspaceFilesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspaceFilesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceFilesResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *ListWorkspaceFilesResponseBodyData) SetFiles(v []*ListWorkspaceFilesResponseBodyDataFiles) *ListWorkspaceFilesResponseBodyData {
	s.Files = v
	return s
}

func (s *ListWorkspaceFilesResponseBodyData) SetMaxResults(v int32) *ListWorkspaceFilesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceFilesResponseBodyData) SetNextToken(v string) *ListWorkspaceFilesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceFilesResponseBodyData) SetSessionId(v string) *ListWorkspaceFilesResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *ListWorkspaceFilesResponseBodyData) Validate() error {
	if s.Files != nil {
		for _, item := range s.Files {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListWorkspaceFilesResponseBodyDataFiles struct {
	// The relative path of the file in the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// output/report.md
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The size of the file, in bytes.
	//
	// example:
	//
	// 2048
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
	// The last update time of the file, in ISO 8601 format (UTC).
	//
	// example:
	//
	// 2026-01-01T00:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListWorkspaceFilesResponseBodyDataFiles) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceFilesResponseBodyDataFiles) GoString() string {
	return s.String()
}

func (s *ListWorkspaceFilesResponseBodyDataFiles) GetPath() *string {
	return s.Path
}

func (s *ListWorkspaceFilesResponseBodyDataFiles) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ListWorkspaceFilesResponseBodyDataFiles) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListWorkspaceFilesResponseBodyDataFiles) SetPath(v string) *ListWorkspaceFilesResponseBodyDataFiles {
	s.Path = &v
	return s
}

func (s *ListWorkspaceFilesResponseBodyDataFiles) SetSizeBytes(v int64) *ListWorkspaceFilesResponseBodyDataFiles {
	s.SizeBytes = &v
	return s
}

func (s *ListWorkspaceFilesResponseBodyDataFiles) SetUpdatedAt(v string) *ListWorkspaceFilesResponseBodyDataFiles {
	s.UpdatedAt = &v
	return s
}

func (s *ListWorkspaceFilesResponseBodyDataFiles) Validate() error {
	return dara.Validate(s)
}
