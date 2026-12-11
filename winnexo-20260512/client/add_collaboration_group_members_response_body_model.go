// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupMembersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAffectedCount(v int64) *AddCollaborationGroupMembersResponseBody
	GetAffectedCount() *int64
	SetCode(v string) *AddCollaborationGroupMembersResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *AddCollaborationGroupMembersResponseBody
	GetCollaborationGroupId() *string
	SetMessage(v string) *AddCollaborationGroupMembersResponseBody
	GetMessage() *string
	SetRequestId(v string) *AddCollaborationGroupMembersResponseBody
	GetRequestId() *string
}

type AddCollaborationGroupMembersResponseBody struct {
	// The number of real members that are actually added or removed.
	//
	// example:
	//
	// 1
	AffectedCount *int64 `json:"affectedCount,omitempty" xml:"affectedCount,omitempty"`
	// The business status code. The string 200 is returned upon success. If the call fails, use the error code to identify the cause.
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
	// The description of the business execution result. If the call fails, this parameter contains a description to help the caller locate the cause.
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
}

func (s AddCollaborationGroupMembersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupMembersResponseBody) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupMembersResponseBody) GetAffectedCount() *int64 {
	return s.AffectedCount
}

func (s *AddCollaborationGroupMembersResponseBody) GetCode() *string {
	return s.Code
}

func (s *AddCollaborationGroupMembersResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *AddCollaborationGroupMembersResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AddCollaborationGroupMembersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddCollaborationGroupMembersResponseBody) SetAffectedCount(v int64) *AddCollaborationGroupMembersResponseBody {
	s.AffectedCount = &v
	return s
}

func (s *AddCollaborationGroupMembersResponseBody) SetCode(v string) *AddCollaborationGroupMembersResponseBody {
	s.Code = &v
	return s
}

func (s *AddCollaborationGroupMembersResponseBody) SetCollaborationGroupId(v string) *AddCollaborationGroupMembersResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *AddCollaborationGroupMembersResponseBody) SetMessage(v string) *AddCollaborationGroupMembersResponseBody {
	s.Message = &v
	return s
}

func (s *AddCollaborationGroupMembersResponseBody) SetRequestId(v string) *AddCollaborationGroupMembersResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddCollaborationGroupMembersResponseBody) Validate() error {
	return dara.Validate(s)
}
