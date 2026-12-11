// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupAgentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAffectedCount(v int64) *AddCollaborationGroupAgentsResponseBody
	GetAffectedCount() *int64
	SetCode(v string) *AddCollaborationGroupAgentsResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *AddCollaborationGroupAgentsResponseBody
	GetCollaborationGroupId() *string
	SetMessage(v string) *AddCollaborationGroupAgentsResponseBody
	GetMessage() *string
	SetRequestId(v string) *AddCollaborationGroupAgentsResponseBody
	GetRequestId() *string
	SetVersion(v int64) *AddCollaborationGroupAgentsResponseBody
	GetVersion() *int64
}

type AddCollaborationGroupAgentsResponseBody struct {
	// The actual number of digital employees added or removed.
	//
	// example:
	//
	// 1
	AffectedCount *int64 `json:"affectedCount,omitempty" xml:"affectedCount,omitempty"`
	// The business status code. Returns the string 200 upon success. Upon failure, an error code is returned to identify the cause.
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
	// The description of the business execution result. Upon failure, this includes a description to help the caller identify the cause.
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
	// The optimistic lock version of the main workspace table.
	//
	// example:
	//
	// 2
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s AddCollaborationGroupAgentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupAgentsResponseBody) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupAgentsResponseBody) GetAffectedCount() *int64 {
	return s.AffectedCount
}

func (s *AddCollaborationGroupAgentsResponseBody) GetCode() *string {
	return s.Code
}

func (s *AddCollaborationGroupAgentsResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *AddCollaborationGroupAgentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AddCollaborationGroupAgentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddCollaborationGroupAgentsResponseBody) GetVersion() *int64 {
	return s.Version
}

func (s *AddCollaborationGroupAgentsResponseBody) SetAffectedCount(v int64) *AddCollaborationGroupAgentsResponseBody {
	s.AffectedCount = &v
	return s
}

func (s *AddCollaborationGroupAgentsResponseBody) SetCode(v string) *AddCollaborationGroupAgentsResponseBody {
	s.Code = &v
	return s
}

func (s *AddCollaborationGroupAgentsResponseBody) SetCollaborationGroupId(v string) *AddCollaborationGroupAgentsResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *AddCollaborationGroupAgentsResponseBody) SetMessage(v string) *AddCollaborationGroupAgentsResponseBody {
	s.Message = &v
	return s
}

func (s *AddCollaborationGroupAgentsResponseBody) SetRequestId(v string) *AddCollaborationGroupAgentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddCollaborationGroupAgentsResponseBody) SetVersion(v int64) *AddCollaborationGroupAgentsResponseBody {
	s.Version = &v
	return s
}

func (s *AddCollaborationGroupAgentsResponseBody) Validate() error {
	return dara.Validate(s)
}
