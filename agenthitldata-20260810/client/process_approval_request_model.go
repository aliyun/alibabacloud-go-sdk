// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProcessApprovalRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApprovalReqId(v string) *ProcessApprovalRequest
	GetApprovalReqId() *string
	SetDecision(v string) *ProcessApprovalRequest
	GetDecision() *string
	SetPostApprovalExecutionMode(v string) *ProcessApprovalRequest
	GetPostApprovalExecutionMode() *string
}

type ProcessApprovalRequest struct {
	// The ID of the approval ticket. The value can be up to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// APR-cn-hangzhou-00000000-0000-4000-8000-000000000001
	ApprovalReqId *string `json:"ApprovalReqId,omitempty" xml:"ApprovalReqId,omitempty"`
	// The action to perform on the approval ticket. Valid values:
	//
	// - Approve: Approves the ticket. Only designated approvers can approve the ticket.
	//
	// - Reject: Rejects the ticket. Only designated approvers can reject the ticket.
	//
	// - Recall: Recalls the ticket. Only the initiator can recall the ticket.
	//
	// This parameter is required.
	//
	// example:
	//
	// Approve
	Decision *string `json:"Decision,omitempty" xml:"Decision,omitempty"`
	// The execution mode after the approval ticket is approved.
	//
	// example:
	//
	// AutoExecute
	PostApprovalExecutionMode *string `json:"PostApprovalExecutionMode,omitempty" xml:"PostApprovalExecutionMode,omitempty"`
}

func (s ProcessApprovalRequest) String() string {
	return dara.Prettify(s)
}

func (s ProcessApprovalRequest) GoString() string {
	return s.String()
}

func (s *ProcessApprovalRequest) GetApprovalReqId() *string {
	return s.ApprovalReqId
}

func (s *ProcessApprovalRequest) GetDecision() *string {
	return s.Decision
}

func (s *ProcessApprovalRequest) GetPostApprovalExecutionMode() *string {
	return s.PostApprovalExecutionMode
}

func (s *ProcessApprovalRequest) SetApprovalReqId(v string) *ProcessApprovalRequest {
	s.ApprovalReqId = &v
	return s
}

func (s *ProcessApprovalRequest) SetDecision(v string) *ProcessApprovalRequest {
	s.Decision = &v
	return s
}

func (s *ProcessApprovalRequest) SetPostApprovalExecutionMode(v string) *ProcessApprovalRequest {
	s.PostApprovalExecutionMode = &v
	return s
}

func (s *ProcessApprovalRequest) Validate() error {
	return dara.Validate(s)
}
