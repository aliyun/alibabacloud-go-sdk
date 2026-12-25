// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkFlowNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *UpdateWorkFlowNodeRequest
	GetComment() *string
	SetNodeId(v int64) *UpdateWorkFlowNodeRequest
	GetNodeId() *int64
	SetNodeName(v string) *UpdateWorkFlowNodeRequest
	GetNodeName() *string
	SetUserIdList(v string) *UpdateWorkFlowNodeRequest
	GetUserIdList() *string
}

type UpdateWorkFlowNodeRequest struct {
	// The description of the approval node.
	//
	// This parameter is required.
	//
	// example:
	//
	// For test use
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The node ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	NodeId *int64 `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The name of the approval node.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestNode
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The list of DMS user IDs. Separate multiple user IDs with commas (,). You can call ListUsers to obtain user IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1,2
	UserIdList *string `json:"UserIdList,omitempty" xml:"UserIdList,omitempty"`
}

func (s UpdateWorkFlowNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkFlowNodeRequest) GoString() string {
	return s.String()
}

func (s *UpdateWorkFlowNodeRequest) GetComment() *string {
	return s.Comment
}

func (s *UpdateWorkFlowNodeRequest) GetNodeId() *int64 {
	return s.NodeId
}

func (s *UpdateWorkFlowNodeRequest) GetNodeName() *string {
	return s.NodeName
}

func (s *UpdateWorkFlowNodeRequest) GetUserIdList() *string {
	return s.UserIdList
}

func (s *UpdateWorkFlowNodeRequest) SetComment(v string) *UpdateWorkFlowNodeRequest {
	s.Comment = &v
	return s
}

func (s *UpdateWorkFlowNodeRequest) SetNodeId(v int64) *UpdateWorkFlowNodeRequest {
	s.NodeId = &v
	return s
}

func (s *UpdateWorkFlowNodeRequest) SetNodeName(v string) *UpdateWorkFlowNodeRequest {
	s.NodeName = &v
	return s
}

func (s *UpdateWorkFlowNodeRequest) SetUserIdList(v string) *UpdateWorkFlowNodeRequest {
	s.UserIdList = &v
	return s
}

func (s *UpdateWorkFlowNodeRequest) Validate() error {
	return dara.Validate(s)
}
