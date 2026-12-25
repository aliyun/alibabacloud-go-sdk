// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkFlowTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *UpdateWorkFlowTemplateRequest
	GetComment() *string
	SetNodeIdList(v string) *UpdateWorkFlowTemplateRequest
	GetNodeIdList() *string
	SetTemplateId(v int64) *UpdateWorkFlowTemplateRequest
	GetTemplateId() *int64
	SetTemplateName(v string) *UpdateWorkFlowTemplateRequest
	GetTemplateName() *string
}

type UpdateWorkFlowTemplateRequest struct {
	// The description of the approval template.
	//
	// This parameter is required.
	//
	// example:
	//
	// For test use
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The IDs of the approval nodes. Separate multiple node IDs with commas. You can call ListWorkflowNode to obtain the node IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1,2
	NodeIdList *string `json:"NodeIdList,omitempty" xml:"NodeIdList,omitempty"`
	// The ID of the approval template.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The name of the approval template.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestTemplate
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s UpdateWorkFlowTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkFlowTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateWorkFlowTemplateRequest) GetComment() *string {
	return s.Comment
}

func (s *UpdateWorkFlowTemplateRequest) GetNodeIdList() *string {
	return s.NodeIdList
}

func (s *UpdateWorkFlowTemplateRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *UpdateWorkFlowTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *UpdateWorkFlowTemplateRequest) SetComment(v string) *UpdateWorkFlowTemplateRequest {
	s.Comment = &v
	return s
}

func (s *UpdateWorkFlowTemplateRequest) SetNodeIdList(v string) *UpdateWorkFlowTemplateRequest {
	s.NodeIdList = &v
	return s
}

func (s *UpdateWorkFlowTemplateRequest) SetTemplateId(v int64) *UpdateWorkFlowTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *UpdateWorkFlowTemplateRequest) SetTemplateName(v string) *UpdateWorkFlowTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *UpdateWorkFlowTemplateRequest) Validate() error {
	return dara.Validate(s)
}
