// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoopieThreadsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListLoopieThreadsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListLoopieThreadsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListLoopieThreadsResponseBody
	GetRequestId() *string
	SetThreadId(v string) *ListLoopieThreadsResponseBody
	GetThreadId() *string
	SetThreads(v []*ListLoopieThreadsResponseBodyThreads) *ListLoopieThreadsResponseBody
	GetThreads() []*ListLoopieThreadsResponseBodyThreads
	SetTotal(v int32) *ListLoopieThreadsResponseBody
	GetTotal() *int32
}

type ListLoopieThreadsResponseBody struct {
	// The maximum number of records to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. If this value is not empty, use it as the nextToken parameter in the next request. If this value is not returned or is empty, stop pagination.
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
	// A reserved field. Ignore this field. To read the ID of each session in the list, use the threadId field in the threads array.
	//
	// example:
	//
	// thread-abc123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The list of sessions on the current page. The list may be empty after filtering. Even so, check the nextToken value.
	//
	// example:
	//
	// [{"threadId":"thread-abc123","title":"Query dataset","status":"active","createTime":"2026-12-01T08:00:00Z","updateTime":"2026-12-01T08:05:00Z","version":1796112300000000000,"variables":{"project":"demo-project","workspace":"demo-workspace"},"attributes":{"agentspace":"demo-space","entry_type":"global_assistant","business_region":"cn-beijing"}}]
	Threads []*ListLoopieThreadsResponseBodyThreads `json:"threads,omitempty" xml:"threads,omitempty" type:"Repeated"`
	// This field is not returned in the current version. Determine whether to continue pagination based on the nextToken value.
	//
	// example:
	//
	// 1
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListLoopieThreadsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieThreadsResponseBody) GoString() string {
	return s.String()
}

func (s *ListLoopieThreadsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListLoopieThreadsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListLoopieThreadsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLoopieThreadsResponseBody) GetThreadId() *string {
	return s.ThreadId
}

func (s *ListLoopieThreadsResponseBody) GetThreads() []*ListLoopieThreadsResponseBodyThreads {
	return s.Threads
}

func (s *ListLoopieThreadsResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *ListLoopieThreadsResponseBody) SetMaxResults(v int32) *ListLoopieThreadsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListLoopieThreadsResponseBody) SetNextToken(v string) *ListLoopieThreadsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListLoopieThreadsResponseBody) SetRequestId(v string) *ListLoopieThreadsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLoopieThreadsResponseBody) SetThreadId(v string) *ListLoopieThreadsResponseBody {
	s.ThreadId = &v
	return s
}

func (s *ListLoopieThreadsResponseBody) SetThreads(v []*ListLoopieThreadsResponseBodyThreads) *ListLoopieThreadsResponseBody {
	s.Threads = v
	return s
}

func (s *ListLoopieThreadsResponseBody) SetTotal(v int32) *ListLoopieThreadsResponseBody {
	s.Total = &v
	return s
}

func (s *ListLoopieThreadsResponseBody) Validate() error {
	if s.Threads != nil {
		for _, item := range s.Threads {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLoopieThreadsResponseBodyThreads struct {
	// The session attributes. For global assistant sessions, the entry_type attribute is global_assistant. The agentspace and business_region attributes indicate the business workspace and region, respectively.
	//
	// example:
	//
	// {"agentspace":"demo-space","entry_type":"global_assistant","business_region":"cn-beijing"}
	Attributes map[string]*string `json:"attributes,omitempty" xml:"attributes,omitempty"`
	// The time when the session was created.
	//
	// example:
	//
	// 2026-12-01T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The session status, such as active or archived. Sessions with completed conversations may have the archived status. This field may be empty if the status is not set.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The session ID.
	//
	// example:
	//
	// thread-abc123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The session title.
	//
	// example:
	//
	// Query dataset
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The time when the session was last updated.
	//
	// example:
	//
	// 2026-12-01T08:05:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The information about the project and workspace associated with the session.
	//
	// example:
	//
	// {"project":"demo-project","workspace":"demo-workspace"}
	Variables *ListLoopieThreadsResponseBodyThreadsVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Struct"`
	// The session version number. The server generates this value when creating or updating a session. The value may be a 19-digit integer. Read this value as a 64-bit signed integer.
	//
	// example:
	//
	// 1796112300000000000
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListLoopieThreadsResponseBodyThreads) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieThreadsResponseBodyThreads) GoString() string {
	return s.String()
}

func (s *ListLoopieThreadsResponseBodyThreads) GetAttributes() map[string]*string {
	return s.Attributes
}

func (s *ListLoopieThreadsResponseBodyThreads) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListLoopieThreadsResponseBodyThreads) GetStatus() *string {
	return s.Status
}

func (s *ListLoopieThreadsResponseBodyThreads) GetThreadId() *string {
	return s.ThreadId
}

func (s *ListLoopieThreadsResponseBodyThreads) GetTitle() *string {
	return s.Title
}

func (s *ListLoopieThreadsResponseBodyThreads) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListLoopieThreadsResponseBodyThreads) GetVariables() *ListLoopieThreadsResponseBodyThreadsVariables {
	return s.Variables
}

func (s *ListLoopieThreadsResponseBodyThreads) GetVersion() *int64 {
	return s.Version
}

func (s *ListLoopieThreadsResponseBodyThreads) SetAttributes(v map[string]*string) *ListLoopieThreadsResponseBodyThreads {
	s.Attributes = v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) SetCreateTime(v string) *ListLoopieThreadsResponseBodyThreads {
	s.CreateTime = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) SetStatus(v string) *ListLoopieThreadsResponseBodyThreads {
	s.Status = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) SetThreadId(v string) *ListLoopieThreadsResponseBodyThreads {
	s.ThreadId = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) SetTitle(v string) *ListLoopieThreadsResponseBodyThreads {
	s.Title = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) SetUpdateTime(v string) *ListLoopieThreadsResponseBodyThreads {
	s.UpdateTime = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) SetVariables(v *ListLoopieThreadsResponseBodyThreadsVariables) *ListLoopieThreadsResponseBodyThreads {
	s.Variables = v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) SetVersion(v int64) *ListLoopieThreadsResponseBodyThreads {
	s.Version = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreads) Validate() error {
	if s.Variables != nil {
		if err := s.Variables.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListLoopieThreadsResponseBodyThreadsVariables struct {
	// The project name.
	//
	// example:
	//
	// demo-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The workspace name.
	//
	// example:
	//
	// demo-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListLoopieThreadsResponseBodyThreadsVariables) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieThreadsResponseBodyThreadsVariables) GoString() string {
	return s.String()
}

func (s *ListLoopieThreadsResponseBodyThreadsVariables) GetProject() *string {
	return s.Project
}

func (s *ListLoopieThreadsResponseBodyThreadsVariables) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListLoopieThreadsResponseBodyThreadsVariables) SetProject(v string) *ListLoopieThreadsResponseBodyThreadsVariables {
	s.Project = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreadsVariables) SetWorkspace(v string) *ListLoopieThreadsResponseBodyThreadsVariables {
	s.Workspace = &v
	return s
}

func (s *ListLoopieThreadsResponseBodyThreadsVariables) Validate() error {
	return dara.Validate(s)
}
