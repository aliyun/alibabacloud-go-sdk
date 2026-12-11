// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupAgentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAffectedCount(v int64) *RemoveCollaborationGroupAgentsResponseBody
	GetAffectedCount() *int64
	SetCode(v string) *RemoveCollaborationGroupAgentsResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *RemoveCollaborationGroupAgentsResponseBody
	GetCollaborationGroupId() *string
	SetMessage(v string) *RemoveCollaborationGroupAgentsResponseBody
	GetMessage() *string
	SetRequestId(v string) *RemoveCollaborationGroupAgentsResponseBody
	GetRequestId() *string
	SetVersion(v int64) *RemoveCollaborationGroupAgentsResponseBody
	GetVersion() *int64
}

type RemoveCollaborationGroupAgentsResponseBody struct {
	// The actual number of digital employees added or removed.
	//
	// example:
	//
	// 1
	AffectedCount *int64 `json:"affectedCount,omitempty" xml:"affectedCount,omitempty"`
	// The business status code. A string value of 200 is returned upon success. Upon failure, an error code is returned to identify the cause.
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
	// The description of the business execution result. Upon failure, this field contains a description to help the caller identify the cause.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The tracking ID of the request, which is used to troubleshoot call issues.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The optimistic lock version of the main table for the workspace.
	//
	// example:
	//
	// 2
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s RemoveCollaborationGroupAgentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupAgentsResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupAgentsResponseBody) GetAffectedCount() *int64 {
	return s.AffectedCount
}

func (s *RemoveCollaborationGroupAgentsResponseBody) GetCode() *string {
	return s.Code
}

func (s *RemoveCollaborationGroupAgentsResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *RemoveCollaborationGroupAgentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RemoveCollaborationGroupAgentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveCollaborationGroupAgentsResponseBody) GetVersion() *int64 {
	return s.Version
}

func (s *RemoveCollaborationGroupAgentsResponseBody) SetAffectedCount(v int64) *RemoveCollaborationGroupAgentsResponseBody {
	s.AffectedCount = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponseBody) SetCode(v string) *RemoveCollaborationGroupAgentsResponseBody {
	s.Code = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponseBody) SetCollaborationGroupId(v string) *RemoveCollaborationGroupAgentsResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponseBody) SetMessage(v string) *RemoveCollaborationGroupAgentsResponseBody {
	s.Message = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponseBody) SetRequestId(v string) *RemoveCollaborationGroupAgentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponseBody) SetVersion(v int64) *RemoveCollaborationGroupAgentsResponseBody {
	s.Version = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponseBody) Validate() error {
	return dara.Validate(s)
}
