// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopWorkflowInstancesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *StopWorkflowInstancesShrinkRequest
	GetComment() *string
	SetIdsShrink(v string) *StopWorkflowInstancesShrinkRequest
	GetIdsShrink() *string
}

type StopWorkflowInstancesShrinkRequest struct {
	// The comment.
	//
	// example:
	//
	// this is a comment
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The IDs of the workflow instances to stop. You can obtain them from the `PagingInfo.WorkflowInstances[].Id` field in the response of the [ListWorkflowInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListWorkflowInstances) operation.
	//
	// This parameter is required.
	IdsShrink *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
}

func (s StopWorkflowInstancesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s StopWorkflowInstancesShrinkRequest) GoString() string {
	return s.String()
}

func (s *StopWorkflowInstancesShrinkRequest) GetComment() *string {
	return s.Comment
}

func (s *StopWorkflowInstancesShrinkRequest) GetIdsShrink() *string {
	return s.IdsShrink
}

func (s *StopWorkflowInstancesShrinkRequest) SetComment(v string) *StopWorkflowInstancesShrinkRequest {
	s.Comment = &v
	return s
}

func (s *StopWorkflowInstancesShrinkRequest) SetIdsShrink(v string) *StopWorkflowInstancesShrinkRequest {
	s.IdsShrink = &v
	return s
}

func (s *StopWorkflowInstancesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
