// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCollaborationGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateCollaborationGroupResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *UpdateCollaborationGroupResponseBody
	GetCollaborationGroupId() *string
	SetGoal(v string) *UpdateCollaborationGroupResponseBody
	GetGoal() *string
	SetMessage(v string) *UpdateCollaborationGroupResponseBody
	GetMessage() *string
	SetName(v string) *UpdateCollaborationGroupResponseBody
	GetName() *string
	SetRequestId(v string) *UpdateCollaborationGroupResponseBody
	GetRequestId() *string
	SetVersion(v int64) *UpdateCollaborationGroupResponseBody
	GetVersion() *int64
}

type UpdateCollaborationGroupResponseBody struct {
	// The business status code. Returns the string 200 upon success. Use the error code to identify the cause upon failure.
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
	// The current workspace goal. Empty if not set.
	//
	// example:
	//
	// Follow up on key opportunities weekly
	Goal *string `json:"goal,omitempty" xml:"goal,omitempty"`
	// The description of the business execution result. Contains a description for the caller to locate the cause upon failure.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The current workspace name.
	//
	// example:
	//
	// Sales collaboration workspace
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The tracking ID of the request, used to troubleshoot call issues.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The optimistic locking version of the workspace main table.
	//
	// example:
	//
	// 2
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s UpdateCollaborationGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateCollaborationGroupResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateCollaborationGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateCollaborationGroupResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *UpdateCollaborationGroupResponseBody) GetGoal() *string {
	return s.Goal
}

func (s *UpdateCollaborationGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateCollaborationGroupResponseBody) GetName() *string {
	return s.Name
}

func (s *UpdateCollaborationGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateCollaborationGroupResponseBody) GetVersion() *int64 {
	return s.Version
}

func (s *UpdateCollaborationGroupResponseBody) SetCode(v string) *UpdateCollaborationGroupResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateCollaborationGroupResponseBody) SetCollaborationGroupId(v string) *UpdateCollaborationGroupResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *UpdateCollaborationGroupResponseBody) SetGoal(v string) *UpdateCollaborationGroupResponseBody {
	s.Goal = &v
	return s
}

func (s *UpdateCollaborationGroupResponseBody) SetMessage(v string) *UpdateCollaborationGroupResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateCollaborationGroupResponseBody) SetName(v string) *UpdateCollaborationGroupResponseBody {
	s.Name = &v
	return s
}

func (s *UpdateCollaborationGroupResponseBody) SetRequestId(v string) *UpdateCollaborationGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateCollaborationGroupResponseBody) SetVersion(v int64) *UpdateCollaborationGroupResponseBody {
	s.Version = &v
	return s
}

func (s *UpdateCollaborationGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
