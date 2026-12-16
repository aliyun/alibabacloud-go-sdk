// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveProcessInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApprovalAction(v string) *ApproveProcessInstanceRequest
	GetApprovalAction() *string
	SetApprovalComment(v string) *ApproveProcessInstanceRequest
	GetApprovalComment() *string
	SetClientToken(v string) *ApproveProcessInstanceRequest
	GetClientToken() *string
	SetNewExpiration(v int64) *ApproveProcessInstanceRequest
	GetNewExpiration() *int64
	SetProcessInstanceId(v string) *ApproveProcessInstanceRequest
	GetProcessInstanceId() *string
}

type ApproveProcessInstanceRequest struct {
	// The approval action. Valid values:
	//
	// - Agree: Approves the request.
	//
	// - Deny: Rejects the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// Agree
	ApprovalAction *string `json:"ApprovalAction,omitempty" xml:"ApprovalAction,omitempty"`
	// The approval comment.
	//
	// This parameter is required.
	//
	// example:
	//
	// Approve authorization
	ApprovalComment *string `json:"ApprovalComment,omitempty" xml:"ApprovalComment,omitempty"`
	// The idempotency token. A UUID is recommended.
	//
	// example:
	//
	// 1AFAE64E-D1BE-432B-A9*****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The new expiration time of the authorization. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1782541464000
	NewExpiration *int64 `json:"NewExpiration,omitempty" xml:"NewExpiration,omitempty"`
	// The process instance ID. Approval tickets from both the new and legacy Security Center are supported.
	//
	// Call the [ListPendingApprovals](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListPendingApprovals) operation with the same caller identity and filter the results by the `DefSchema` and `ResourceType` of the application ticket, such as `DefSchema=MaxCompute` and `ResourceType=["table"]`. Obtain the value from `Data.Data[].ProcessInstanceId` of the target record. When you call the [ListMyRelatedApprovals](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListMyRelatedApprovals) operation, you can also specify `Statuses=["WaitApproval"]` to filter pending approval records. The return path for the process instance ID is the same.
	//
	// This parameter is required.
	//
	// example:
	//
	// 332066440109224007
	ProcessInstanceId *string `json:"ProcessInstanceId,omitempty" xml:"ProcessInstanceId,omitempty"`
}

func (s ApproveProcessInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ApproveProcessInstanceRequest) GoString() string {
	return s.String()
}

func (s *ApproveProcessInstanceRequest) GetApprovalAction() *string {
	return s.ApprovalAction
}

func (s *ApproveProcessInstanceRequest) GetApprovalComment() *string {
	return s.ApprovalComment
}

func (s *ApproveProcessInstanceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ApproveProcessInstanceRequest) GetNewExpiration() *int64 {
	return s.NewExpiration
}

func (s *ApproveProcessInstanceRequest) GetProcessInstanceId() *string {
	return s.ProcessInstanceId
}

func (s *ApproveProcessInstanceRequest) SetApprovalAction(v string) *ApproveProcessInstanceRequest {
	s.ApprovalAction = &v
	return s
}

func (s *ApproveProcessInstanceRequest) SetApprovalComment(v string) *ApproveProcessInstanceRequest {
	s.ApprovalComment = &v
	return s
}

func (s *ApproveProcessInstanceRequest) SetClientToken(v string) *ApproveProcessInstanceRequest {
	s.ClientToken = &v
	return s
}

func (s *ApproveProcessInstanceRequest) SetNewExpiration(v int64) *ApproveProcessInstanceRequest {
	s.NewExpiration = &v
	return s
}

func (s *ApproveProcessInstanceRequest) SetProcessInstanceId(v string) *ApproveProcessInstanceRequest {
	s.ProcessInstanceId = &v
	return s
}

func (s *ApproveProcessInstanceRequest) Validate() error {
	return dara.Validate(s)
}
