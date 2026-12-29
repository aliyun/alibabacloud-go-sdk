// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieThreadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttributes(v map[string]*string) *GetLoopieThreadResponseBody
	GetAttributes() map[string]*string
	SetCreateTime(v string) *GetLoopieThreadResponseBody
	GetCreateTime() *string
	SetRequestId(v string) *GetLoopieThreadResponseBody
	GetRequestId() *string
	SetStatus(v string) *GetLoopieThreadResponseBody
	GetStatus() *string
	SetThreadId(v string) *GetLoopieThreadResponseBody
	GetThreadId() *string
	SetTitle(v string) *GetLoopieThreadResponseBody
	GetTitle() *string
	SetUpdateTime(v string) *GetLoopieThreadResponseBody
	GetUpdateTime() *string
	SetVariables(v *GetLoopieThreadResponseBodyVariables) *GetLoopieThreadResponseBody
	GetVariables() *GetLoopieThreadResponseBodyVariables
	SetVersion(v int64) *GetLoopieThreadResponseBody
	GetVersion() *int64
}

type GetLoopieThreadResponseBody struct {
	// The thread attributes. For a global assistant thread, the entry_type is global_assistant. The agentspace and business_region fields represent the business workspace and region, respectively.
	//
	// example:
	//
	// {"agentspace":"demo-space","entry_type":"global_assistant","business_region":"cn-beijing"}
	Attributes map[string]*string `json:"attributes,omitempty" xml:"attributes,omitempty"`
	// The time when the thread was created.
	//
	// example:
	//
	// 2026-12-01T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 7B6B5D4C-3F28-4AE2-9BCF-98B4A7A3C211
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The thread status, such as active or archived. The status of a thread with completed conversations may be archived. If the status is not set, this field may be empty.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The thread ID.
	//
	// example:
	//
	// thread-abc123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The thread title.
	//
	// example:
	//
	// Query dataset
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The time when the thread was last updated.
	//
	// example:
	//
	// 2026-12-01T08:05:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The project and workspace information associated with the thread.
	//
	// example:
	//
	// {"project":"demo-project","workspace":"demo-workspace"}
	Variables *GetLoopieThreadResponseBodyVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Struct"`
	// The thread version number. The server generates this value when a thread is created or updated. The value may be a 19-digit integer. Read this value as a 64-bit signed integer.
	//
	// example:
	//
	// 1796112300000000000
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetLoopieThreadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieThreadResponseBody) GoString() string {
	return s.String()
}

func (s *GetLoopieThreadResponseBody) GetAttributes() map[string]*string {
	return s.Attributes
}

func (s *GetLoopieThreadResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetLoopieThreadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLoopieThreadResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetLoopieThreadResponseBody) GetThreadId() *string {
	return s.ThreadId
}

func (s *GetLoopieThreadResponseBody) GetTitle() *string {
	return s.Title
}

func (s *GetLoopieThreadResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetLoopieThreadResponseBody) GetVariables() *GetLoopieThreadResponseBodyVariables {
	return s.Variables
}

func (s *GetLoopieThreadResponseBody) GetVersion() *int64 {
	return s.Version
}

func (s *GetLoopieThreadResponseBody) SetAttributes(v map[string]*string) *GetLoopieThreadResponseBody {
	s.Attributes = v
	return s
}

func (s *GetLoopieThreadResponseBody) SetCreateTime(v string) *GetLoopieThreadResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetLoopieThreadResponseBody) SetRequestId(v string) *GetLoopieThreadResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLoopieThreadResponseBody) SetStatus(v string) *GetLoopieThreadResponseBody {
	s.Status = &v
	return s
}

func (s *GetLoopieThreadResponseBody) SetThreadId(v string) *GetLoopieThreadResponseBody {
	s.ThreadId = &v
	return s
}

func (s *GetLoopieThreadResponseBody) SetTitle(v string) *GetLoopieThreadResponseBody {
	s.Title = &v
	return s
}

func (s *GetLoopieThreadResponseBody) SetUpdateTime(v string) *GetLoopieThreadResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetLoopieThreadResponseBody) SetVariables(v *GetLoopieThreadResponseBodyVariables) *GetLoopieThreadResponseBody {
	s.Variables = v
	return s
}

func (s *GetLoopieThreadResponseBody) SetVersion(v int64) *GetLoopieThreadResponseBody {
	s.Version = &v
	return s
}

func (s *GetLoopieThreadResponseBody) Validate() error {
	if s.Variables != nil {
		if err := s.Variables.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLoopieThreadResponseBodyVariables struct {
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

func (s GetLoopieThreadResponseBodyVariables) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieThreadResponseBodyVariables) GoString() string {
	return s.String()
}

func (s *GetLoopieThreadResponseBodyVariables) GetProject() *string {
	return s.Project
}

func (s *GetLoopieThreadResponseBodyVariables) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetLoopieThreadResponseBodyVariables) SetProject(v string) *GetLoopieThreadResponseBodyVariables {
	s.Project = &v
	return s
}

func (s *GetLoopieThreadResponseBodyVariables) SetWorkspace(v string) *GetLoopieThreadResponseBodyVariables {
	s.Workspace = &v
	return s
}

func (s *GetLoopieThreadResponseBodyVariables) Validate() error {
	return dara.Validate(s)
}
