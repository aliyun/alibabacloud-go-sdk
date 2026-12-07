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
}

type ProcessApprovalRequest struct {
	// The ID of the approval request. The value can be up to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// APR-cn-hangzhou-00000000-0000-4000-8000-000000000001
	ApprovalReqId *string `json:"ApprovalReqId,omitempty" xml:"ApprovalReqId,omitempty"`
	// The action to perform on the approval request. Valid values:
	//
	// - Approve: Approves the request. Only designated approvers can approve the request.
	//
	// - Reject: Rejects the request. Only designated approvers can reject the request.
	//
	// - Recall: Recalls the request. Only the initiator can recall the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// Approve
	Decision *string `json:"Decision,omitempty" xml:"Decision,omitempty"`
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

func (s *ProcessApprovalRequest) SetApprovalReqId(v string) *ProcessApprovalRequest {
	s.ApprovalReqId = &v
	return s
}

func (s *ProcessApprovalRequest) SetDecision(v string) *ProcessApprovalRequest {
	s.Decision = &v
	return s
}

func (s *ProcessApprovalRequest) Validate() error {
	return dara.Validate(s)
}
