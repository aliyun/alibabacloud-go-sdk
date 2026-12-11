// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupMembersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAffectedCount(v int64) *RemoveCollaborationGroupMembersResponseBody
	GetAffectedCount() *int64
	SetCode(v string) *RemoveCollaborationGroupMembersResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *RemoveCollaborationGroupMembersResponseBody
	GetCollaborationGroupId() *string
	SetMessage(v string) *RemoveCollaborationGroupMembersResponseBody
	GetMessage() *string
	SetRequestId(v string) *RemoveCollaborationGroupMembersResponseBody
	GetRequestId() *string
}

type RemoveCollaborationGroupMembersResponseBody struct {
	// The actual number of human members added or removed.
	//
	// example:
	//
	// 1
	AffectedCount *int64 `json:"affectedCount,omitempty" xml:"affectedCount,omitempty"`
	// The business status code. A value of 200 indicates success. If the request fails, an error code is returned to identify the cause.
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
	// The description of the business execution result. If the request fails, this field contains a description to help the caller identify the cause.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The tracking ID of the request, which is used to troubleshoot issues.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RemoveCollaborationGroupMembersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupMembersResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupMembersResponseBody) GetAffectedCount() *int64 {
	return s.AffectedCount
}

func (s *RemoveCollaborationGroupMembersResponseBody) GetCode() *string {
	return s.Code
}

func (s *RemoveCollaborationGroupMembersResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *RemoveCollaborationGroupMembersResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RemoveCollaborationGroupMembersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveCollaborationGroupMembersResponseBody) SetAffectedCount(v int64) *RemoveCollaborationGroupMembersResponseBody {
	s.AffectedCount = &v
	return s
}

func (s *RemoveCollaborationGroupMembersResponseBody) SetCode(v string) *RemoveCollaborationGroupMembersResponseBody {
	s.Code = &v
	return s
}

func (s *RemoveCollaborationGroupMembersResponseBody) SetCollaborationGroupId(v string) *RemoveCollaborationGroupMembersResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersResponseBody) SetMessage(v string) *RemoveCollaborationGroupMembersResponseBody {
	s.Message = &v
	return s
}

func (s *RemoveCollaborationGroupMembersResponseBody) SetRequestId(v string) *RemoveCollaborationGroupMembersResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersResponseBody) Validate() error {
	return dara.Validate(s)
}
