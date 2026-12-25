// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveOrderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApprovalNodeId(v int64) *ApproveOrderRequest
	GetApprovalNodeId() *int64
	SetApprovalNodePos(v string) *ApproveOrderRequest
	GetApprovalNodePos() *string
	SetApprovalType(v string) *ApproveOrderRequest
	GetApprovalType() *string
	SetComment(v string) *ApproveOrderRequest
	GetComment() *string
	SetNewApprover(v int64) *ApproveOrderRequest
	GetNewApprover() *int64
	SetNewApproverList(v string) *ApproveOrderRequest
	GetNewApproverList() *string
	SetOldApprover(v int64) *ApproveOrderRequest
	GetOldApprover() *int64
	SetRealLoginUserUid(v string) *ApproveOrderRequest
	GetRealLoginUserUid() *string
	SetTid(v int64) *ApproveOrderRequest
	GetTid() *int64
	SetWorkflowInstanceId(v int64) *ApproveOrderRequest
	GetWorkflowInstanceId() *int64
}

type ApproveOrderRequest struct {
	// The ID of the approval node to be added. The node must be a custom approval node. This parameter is required when the ApprovalType parameter is set to ADD_APPROVAL_NODE.
	//
	// example:
	//
	// 1
	ApprovalNodeId *int64 `json:"ApprovalNodeId,omitempty" xml:"ApprovalNodeId,omitempty"`
	// The position where the approval node is added. This parameter is required when the ApprovalType parameter is set to ADD_APPROVAL_NODE. Valid values:
	//
	// - **PRE_ADD_APPROVAL_NODE**: add the approval node before the current node
	//
	// - **POST_ADD_APPROVAL_NODE**: add the approval node after the current node
	//
	// example:
	//
	// POST_ADD_APPROVAL_NODE
	ApprovalNodePos *string `json:"ApprovalNodePos,omitempty" xml:"ApprovalNodePos,omitempty"`
	// The approval action. Valid values:
	//
	// - **AGREE**: agree
	//
	// - **CANCEL**: cancel
	//
	// - **REJECT**: reject
	//
	// - **TRANSFER**: transfer
	//
	// - **ADD_APPROVAL_NODE**: add an approval node
	//
	// This parameter is required.
	//
	// example:
	//
	// AGREE
	ApprovalType *string `json:"ApprovalType,omitempty" xml:"ApprovalType,omitempty"`
	// The comment.
	//
	// example:
	//
	// test
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The ID of the user to whom the ticket is transferred. This parameter is required when the ApprovalType parameter is set to TRANSFER.
	//
	// example:
	//
	// 12***
	NewApprover *int64 `json:"NewApprover,omitempty" xml:"NewApprover,omitempty"`
	// > Specify this parameter or the NewApprover parameter when the ApprovalType parameter is set to TRANSFER.
	//
	// The list of IDs of the users to whom the ticket is transferred. Separate multiple user IDs with commas (,).
	//
	// example:
	//
	// 154***,155***,156***
	NewApproverList *string `json:"NewApproverList,omitempty" xml:"NewApproverList,omitempty"`
	// The ID of the user who transfers the ticket. Default value: the ID of the current user. If the current user is an administrator or a database administrator (DBA), you can specify the ID of another relevant user.
	//
	// example:
	//
	// 23***
	OldApprover *int64 `json:"OldApprover,omitempty" xml:"OldApprover,omitempty"`
	// The Alibaba Cloud account UID of the user who actually calls the API operation. <props="china">For more information, see [Specify the API caller](https://help.aliyun.com/document_detail/2835451.html).
	//
	// example:
	//
	// 21400447956867****
	RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// The workflow instance ID. You can call the [GetOrderBaseInfo](https://help.aliyun.com/document_detail/144642.html) operation to obtain the value of this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234
	WorkflowInstanceId *int64 `json:"WorkflowInstanceId,omitempty" xml:"WorkflowInstanceId,omitempty"`
}

func (s ApproveOrderRequest) String() string {
	return dara.Prettify(s)
}

func (s ApproveOrderRequest) GoString() string {
	return s.String()
}

func (s *ApproveOrderRequest) GetApprovalNodeId() *int64 {
	return s.ApprovalNodeId
}

func (s *ApproveOrderRequest) GetApprovalNodePos() *string {
	return s.ApprovalNodePos
}

func (s *ApproveOrderRequest) GetApprovalType() *string {
	return s.ApprovalType
}

func (s *ApproveOrderRequest) GetComment() *string {
	return s.Comment
}

func (s *ApproveOrderRequest) GetNewApprover() *int64 {
	return s.NewApprover
}

func (s *ApproveOrderRequest) GetNewApproverList() *string {
	return s.NewApproverList
}

func (s *ApproveOrderRequest) GetOldApprover() *int64 {
	return s.OldApprover
}

func (s *ApproveOrderRequest) GetRealLoginUserUid() *string {
	return s.RealLoginUserUid
}

func (s *ApproveOrderRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ApproveOrderRequest) GetWorkflowInstanceId() *int64 {
	return s.WorkflowInstanceId
}

func (s *ApproveOrderRequest) SetApprovalNodeId(v int64) *ApproveOrderRequest {
	s.ApprovalNodeId = &v
	return s
}

func (s *ApproveOrderRequest) SetApprovalNodePos(v string) *ApproveOrderRequest {
	s.ApprovalNodePos = &v
	return s
}

func (s *ApproveOrderRequest) SetApprovalType(v string) *ApproveOrderRequest {
	s.ApprovalType = &v
	return s
}

func (s *ApproveOrderRequest) SetComment(v string) *ApproveOrderRequest {
	s.Comment = &v
	return s
}

func (s *ApproveOrderRequest) SetNewApprover(v int64) *ApproveOrderRequest {
	s.NewApprover = &v
	return s
}

func (s *ApproveOrderRequest) SetNewApproverList(v string) *ApproveOrderRequest {
	s.NewApproverList = &v
	return s
}

func (s *ApproveOrderRequest) SetOldApprover(v int64) *ApproveOrderRequest {
	s.OldApprover = &v
	return s
}

func (s *ApproveOrderRequest) SetRealLoginUserUid(v string) *ApproveOrderRequest {
	s.RealLoginUserUid = &v
	return s
}

func (s *ApproveOrderRequest) SetTid(v int64) *ApproveOrderRequest {
	s.Tid = &v
	return s
}

func (s *ApproveOrderRequest) SetWorkflowInstanceId(v int64) *ApproveOrderRequest {
	s.WorkflowInstanceId = &v
	return s
}

func (s *ApproveOrderRequest) Validate() error {
	return dara.Validate(s)
}
