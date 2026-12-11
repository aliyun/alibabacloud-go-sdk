// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCollaborationGroupAgentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNames(v []*string) *UpdateCollaborationGroupAgentsResponseBody
	GetAgentNames() []*string
	SetCode(v string) *UpdateCollaborationGroupAgentsResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *UpdateCollaborationGroupAgentsResponseBody
	GetCollaborationGroupId() *string
	SetMessage(v string) *UpdateCollaborationGroupAgentsResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateCollaborationGroupAgentsResponseBody
	GetRequestId() *string
	SetVersion(v int64) *UpdateCollaborationGroupAgentsResponseBody
	GetVersion() *int64
}

type UpdateCollaborationGroupAgentsResponseBody struct {
	// The complete list of technical names of the digital employees after the update.
	//
	// example:
	//
	// ["sales_assistant"]
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// The business status code. A string value of 200 is returned for success. For failures, use the error code to identify the cause.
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
	// The description of the business execution result. For failures, this field contains a description to help the caller locate the cause.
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
	// The optimistic lock version of the workspace main table.
	//
	// example:
	//
	// 2
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s UpdateCollaborationGroupAgentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateCollaborationGroupAgentsResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateCollaborationGroupAgentsResponseBody) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *UpdateCollaborationGroupAgentsResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateCollaborationGroupAgentsResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *UpdateCollaborationGroupAgentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateCollaborationGroupAgentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateCollaborationGroupAgentsResponseBody) GetVersion() *int64 {
	return s.Version
}

func (s *UpdateCollaborationGroupAgentsResponseBody) SetAgentNames(v []*string) *UpdateCollaborationGroupAgentsResponseBody {
	s.AgentNames = v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponseBody) SetCode(v string) *UpdateCollaborationGroupAgentsResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponseBody) SetCollaborationGroupId(v string) *UpdateCollaborationGroupAgentsResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponseBody) SetMessage(v string) *UpdateCollaborationGroupAgentsResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponseBody) SetRequestId(v string) *UpdateCollaborationGroupAgentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponseBody) SetVersion(v int64) *UpdateCollaborationGroupAgentsResponseBody {
	s.Version = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponseBody) Validate() error {
	return dara.Validate(s)
}
