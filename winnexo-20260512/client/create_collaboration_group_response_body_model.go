// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCollaborationGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateCollaborationGroupResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *CreateCollaborationGroupResponseBody
	GetCollaborationGroupId() *string
	SetMessage(v string) *CreateCollaborationGroupResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateCollaborationGroupResponseBody
	GetRequestId() *string
	SetScopeVersion(v int64) *CreateCollaborationGroupResponseBody
	GetScopeVersion() *int64
	SetVersion(v int64) *CreateCollaborationGroupResponseBody
	GetVersion() *int64
}

type CreateCollaborationGroupResponseBody struct {
	// The business status code. Returns the string 200 upon success. For failures, use the error code to identify the cause.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The ID of the collaboration workspace, such as cg_123456.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The description of the business execution result. For failures, it includes a description to help the caller identify the cause.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The tracking ID of the request, used to troubleshoot call issues.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The scope version. No business scope is configured during creation, so the version is 0.
	//
	// example:
	//
	// 1
	ScopeVersion *int64 `json:"scopeVersion,omitempty" xml:"scopeVersion,omitempty"`
	// The optimistic lock version of the workspace main table.
	//
	// example:
	//
	// 2
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s CreateCollaborationGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCollaborationGroupResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCollaborationGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateCollaborationGroupResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *CreateCollaborationGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateCollaborationGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCollaborationGroupResponseBody) GetScopeVersion() *int64 {
	return s.ScopeVersion
}

func (s *CreateCollaborationGroupResponseBody) GetVersion() *int64 {
	return s.Version
}

func (s *CreateCollaborationGroupResponseBody) SetCode(v string) *CreateCollaborationGroupResponseBody {
	s.Code = &v
	return s
}

func (s *CreateCollaborationGroupResponseBody) SetCollaborationGroupId(v string) *CreateCollaborationGroupResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *CreateCollaborationGroupResponseBody) SetMessage(v string) *CreateCollaborationGroupResponseBody {
	s.Message = &v
	return s
}

func (s *CreateCollaborationGroupResponseBody) SetRequestId(v string) *CreateCollaborationGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCollaborationGroupResponseBody) SetScopeVersion(v int64) *CreateCollaborationGroupResponseBody {
	s.ScopeVersion = &v
	return s
}

func (s *CreateCollaborationGroupResponseBody) SetVersion(v int64) *CreateCollaborationGroupResponseBody {
	s.Version = &v
	return s
}

func (s *CreateCollaborationGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
