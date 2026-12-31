// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHandleApprovalTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHandleCommand(v *HandleApprovalTaskRequestHandleCommand) *HandleApprovalTaskRequest
	GetHandleCommand() *HandleApprovalTaskRequestHandleCommand
	SetOpTenantId(v int64) *HandleApprovalTaskRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *HandleApprovalTaskRequest
	GetOpUserId() *string
}

type HandleApprovalTaskRequest struct {
	// The approval task processing request.
	//
	// This parameter is required.
	HandleCommand *HandleApprovalTaskRequestHandleCommand `json:"HandleCommand,omitempty" xml:"HandleCommand,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
}

func (s HandleApprovalTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s HandleApprovalTaskRequest) GoString() string {
	return s.String()
}

func (s *HandleApprovalTaskRequest) GetHandleCommand() *HandleApprovalTaskRequestHandleCommand {
	return s.HandleCommand
}

func (s *HandleApprovalTaskRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *HandleApprovalTaskRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *HandleApprovalTaskRequest) SetHandleCommand(v *HandleApprovalTaskRequestHandleCommand) *HandleApprovalTaskRequest {
	s.HandleCommand = v
	return s
}

func (s *HandleApprovalTaskRequest) SetOpTenantId(v int64) *HandleApprovalTaskRequest {
	s.OpTenantId = &v
	return s
}

func (s *HandleApprovalTaskRequest) SetOpUserId(v string) *HandleApprovalTaskRequest {
	s.OpUserId = &v
	return s
}

func (s *HandleApprovalTaskRequest) Validate() error {
	if s.HandleCommand != nil {
		if err := s.HandleCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type HandleApprovalTaskRequestHandleCommand struct {
	// The approval comment.
	//
	// This parameter is required.
	//
	// example:
	//
	// Approved
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The ID of the approval flow. This value must be the same as the FlowId returned by GetApprovalTaskDetail.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	FlowId *int64 `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// The processing operation. Valid values: APPROVE and REJECT.
	//
	// This parameter is required.
	//
	// example:
	//
	// APPROVE
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
}

func (s HandleApprovalTaskRequestHandleCommand) String() string {
	return dara.Prettify(s)
}

func (s HandleApprovalTaskRequestHandleCommand) GoString() string {
	return s.String()
}

func (s *HandleApprovalTaskRequestHandleCommand) GetComment() *string {
	return s.Comment
}

func (s *HandleApprovalTaskRequestHandleCommand) GetFlowId() *int64 {
	return s.FlowId
}

func (s *HandleApprovalTaskRequestHandleCommand) GetOperation() *string {
	return s.Operation
}

func (s *HandleApprovalTaskRequestHandleCommand) SetComment(v string) *HandleApprovalTaskRequestHandleCommand {
	s.Comment = &v
	return s
}

func (s *HandleApprovalTaskRequestHandleCommand) SetFlowId(v int64) *HandleApprovalTaskRequestHandleCommand {
	s.FlowId = &v
	return s
}

func (s *HandleApprovalTaskRequestHandleCommand) SetOperation(v string) *HandleApprovalTaskRequestHandleCommand {
	s.Operation = &v
	return s
}

func (s *HandleApprovalTaskRequestHandleCommand) Validate() error {
	return dara.Validate(s)
}
