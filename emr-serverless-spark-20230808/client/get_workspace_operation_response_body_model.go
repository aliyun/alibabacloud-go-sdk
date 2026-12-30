// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceOperationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOperation(v *GetWorkspaceOperationResponseBodyOperation) *GetWorkspaceOperationResponseBody
	GetOperation() *GetWorkspaceOperationResponseBodyOperation
	SetRequestId(v string) *GetWorkspaceOperationResponseBody
	GetRequestId() *string
}

type GetWorkspaceOperationResponseBody struct {
	// The workspace operation details.
	Operation *GetWorkspaceOperationResponseBodyOperation `json:"operation,omitempty" xml:"operation,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C8944****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetWorkspaceOperationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceOperationResponseBody) GoString() string {
	return s.String()
}

func (s *GetWorkspaceOperationResponseBody) GetOperation() *GetWorkspaceOperationResponseBodyOperation {
	return s.Operation
}

func (s *GetWorkspaceOperationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWorkspaceOperationResponseBody) SetOperation(v *GetWorkspaceOperationResponseBodyOperation) *GetWorkspaceOperationResponseBody {
	s.Operation = v
	return s
}

func (s *GetWorkspaceOperationResponseBody) SetRequestId(v string) *GetWorkspaceOperationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWorkspaceOperationResponseBody) Validate() error {
	if s.Operation != nil {
		if err := s.Operation.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceOperationResponseBodyOperation struct {
	// The description of the operation.
	//
	// example:
	//
	// for create workspace
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The end time of the operation.
	//
	// example:
	//
	// 1689055247375
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The failure reason.
	//
	// example:
	//
	// cu is out of range
	FailReason *string `json:"failReason,omitempty" xml:"failReason,omitempty"`
	// The operation details.
	//
	// example:
	//
	// others
	OperationData *string `json:"operationData,omitempty" xml:"operationData,omitempty"`
	// The operation ID.
	//
	// example:
	//
	// op-******
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// The operation type.
	//
	// example:
	//
	// create_workspace
	OperationType *string `json:"operationType,omitempty" xml:"operationType,omitempty"`
	// The resource type.
	//
	// example:
	//
	// workspace
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The start time of the operation.
	//
	// example:
	//
	// 1689055247375
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The reason for the status change.
	StateChangeReason *GetWorkspaceOperationResponseBodyOperationStateChangeReason `json:"stateChangeReason,omitempty" xml:"stateChangeReason,omitempty" type:"Struct"`
	// The status of the operation.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// w-******
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetWorkspaceOperationResponseBodyOperation) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceOperationResponseBodyOperation) GoString() string {
	return s.String()
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetDescription() *string {
	return s.Description
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetFailReason() *string {
	return s.FailReason
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetOperationData() *string {
	return s.OperationData
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetOperationId() *string {
	return s.OperationId
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetOperationType() *string {
	return s.OperationType
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetStartTime() *int64 {
	return s.StartTime
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetStateChangeReason() *GetWorkspaceOperationResponseBodyOperationStateChangeReason {
	return s.StateChangeReason
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetStatus() *string {
	return s.Status
}

func (s *GetWorkspaceOperationResponseBodyOperation) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetDescription(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.Description = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetEndTime(v int64) *GetWorkspaceOperationResponseBodyOperation {
	s.EndTime = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetFailReason(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.FailReason = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetOperationData(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.OperationData = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetOperationId(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.OperationId = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetOperationType(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.OperationType = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetResourceType(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.ResourceType = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetStartTime(v int64) *GetWorkspaceOperationResponseBodyOperation {
	s.StartTime = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetStateChangeReason(v *GetWorkspaceOperationResponseBodyOperationStateChangeReason) *GetWorkspaceOperationResponseBodyOperation {
	s.StateChangeReason = v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetStatus(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.Status = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) SetWorkspaceId(v string) *GetWorkspaceOperationResponseBodyOperation {
	s.WorkspaceId = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperation) Validate() error {
	if s.StateChangeReason != nil {
		if err := s.StateChangeReason.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceOperationResponseBodyOperationStateChangeReason struct {
	// The error code.
	//
	// example:
	//
	// RESOURCE_EXHAUSTED
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The error message.
	//
	// example:
	//
	// cu is out of range
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s GetWorkspaceOperationResponseBodyOperationStateChangeReason) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceOperationResponseBodyOperationStateChangeReason) GoString() string {
	return s.String()
}

func (s *GetWorkspaceOperationResponseBodyOperationStateChangeReason) GetCode() *string {
	return s.Code
}

func (s *GetWorkspaceOperationResponseBodyOperationStateChangeReason) GetMessage() *string {
	return s.Message
}

func (s *GetWorkspaceOperationResponseBodyOperationStateChangeReason) SetCode(v string) *GetWorkspaceOperationResponseBodyOperationStateChangeReason {
	s.Code = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperationStateChangeReason) SetMessage(v string) *GetWorkspaceOperationResponseBodyOperationStateChangeReason {
	s.Message = &v
	return s
}

func (s *GetWorkspaceOperationResponseBodyOperationStateChangeReason) Validate() error {
	return dara.Validate(s)
}
