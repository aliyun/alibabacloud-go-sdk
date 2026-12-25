// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkFlowNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *CreateWorkFlowNodeRequest
	GetComment() *string
	SetNodeName(v string) *CreateWorkFlowNodeRequest
	GetNodeName() *string
	SetUserIdList(v string) *CreateWorkFlowNodeRequest
	GetUserIdList() *string
}

type CreateWorkFlowNodeRequest struct {
	// The description of the approval node.
	//
	// This parameter is required.
	//
	// example:
	//
	// For test use
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The name of the approval node.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestNode
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The list of DMS user IDs. Separate multiple user IDs with commas (,). You can call the ListUsers operation to obtain the user IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1,2
	UserIdList *string `json:"UserIdList,omitempty" xml:"UserIdList,omitempty"`
}

func (s CreateWorkFlowNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkFlowNodeRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkFlowNodeRequest) GetComment() *string {
	return s.Comment
}

func (s *CreateWorkFlowNodeRequest) GetNodeName() *string {
	return s.NodeName
}

func (s *CreateWorkFlowNodeRequest) GetUserIdList() *string {
	return s.UserIdList
}

func (s *CreateWorkFlowNodeRequest) SetComment(v string) *CreateWorkFlowNodeRequest {
	s.Comment = &v
	return s
}

func (s *CreateWorkFlowNodeRequest) SetNodeName(v string) *CreateWorkFlowNodeRequest {
	s.NodeName = &v
	return s
}

func (s *CreateWorkFlowNodeRequest) SetUserIdList(v string) *CreateWorkFlowNodeRequest {
	s.UserIdList = &v
	return s
}

func (s *CreateWorkFlowNodeRequest) Validate() error {
	return dara.Validate(s)
}
