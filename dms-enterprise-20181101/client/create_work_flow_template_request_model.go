// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkFlowTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *CreateWorkFlowTemplateRequest
	GetComment() *string
	SetNodeIdList(v string) *CreateWorkFlowTemplateRequest
	GetNodeIdList() *string
	SetTemplateName(v string) *CreateWorkFlowTemplateRequest
	GetTemplateName() *string
}

type CreateWorkFlowTemplateRequest struct {
	// The description of the approval template.
	//
	// This parameter is required.
	//
	// example:
	//
	// For test use
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The IDs of the approval nodes. Separate multiple node IDs with commas. You can call the ListWorkflowNode operation to obtain the node IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1,2
	NodeIdList *string `json:"NodeIdList,omitempty" xml:"NodeIdList,omitempty"`
	// The name of the approval template.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestTemplate
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s CreateWorkFlowTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkFlowTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkFlowTemplateRequest) GetComment() *string {
	return s.Comment
}

func (s *CreateWorkFlowTemplateRequest) GetNodeIdList() *string {
	return s.NodeIdList
}

func (s *CreateWorkFlowTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *CreateWorkFlowTemplateRequest) SetComment(v string) *CreateWorkFlowTemplateRequest {
	s.Comment = &v
	return s
}

func (s *CreateWorkFlowTemplateRequest) SetNodeIdList(v string) *CreateWorkFlowTemplateRequest {
	s.NodeIdList = &v
	return s
}

func (s *CreateWorkFlowTemplateRequest) SetTemplateName(v string) *CreateWorkFlowTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *CreateWorkFlowTemplateRequest) Validate() error {
	return dara.Validate(s)
}
