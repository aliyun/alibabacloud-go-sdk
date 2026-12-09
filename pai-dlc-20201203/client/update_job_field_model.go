// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateJobField interface {
	dara.Model
	String() string
	GoString() string
	SetExpectedValue(v string) *UpdateJobField
	GetExpectedValue() *string
	SetField(v string) *UpdateJobField
	GetField() *string
	SetOperationID(v string) *UpdateJobField
	GetOperationID() *string
	SetReasonCode(v string) *UpdateJobField
	GetReasonCode() *string
	SetReasonMessage(v string) *UpdateJobField
	GetReasonMessage() *string
	SetStatus(v string) *UpdateJobField
	GetStatus() *string
}

type UpdateJobField struct {
	// The expected value of the UpdateJob asynchronous operation.
	//
	// example:
	//
	// [\"dlcxxx-master-0\"]
	ExpectedValue *string `json:"ExpectedValue,omitempty" xml:"ExpectedValue,omitempty"`
	// The field of the UpdateJob asynchronous operation.
	//
	// example:
	//
	// HotReplace
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The ID of the UpdateJob asynchronous operation.
	//
	// example:
	//
	// oper14xxx
	OperationID *string `json:"OperationID,omitempty" xml:"OperationID,omitempty"`
	// The error code of the UpdateJob asynchronous operation.
	//
	// example:
	//
	// Completed
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The error message of the UpdateJob asynchronous operation.
	//
	// example:
	//
	// ""
	ReasonMessage *string `json:"ReasonMessage,omitempty" xml:"ReasonMessage,omitempty"`
	// The status of the UpdateJob asynchronous operation.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdateJobField) String() string {
	return dara.Prettify(s)
}

func (s UpdateJobField) GoString() string {
	return s.String()
}

func (s *UpdateJobField) GetExpectedValue() *string {
	return s.ExpectedValue
}

func (s *UpdateJobField) GetField() *string {
	return s.Field
}

func (s *UpdateJobField) GetOperationID() *string {
	return s.OperationID
}

func (s *UpdateJobField) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *UpdateJobField) GetReasonMessage() *string {
	return s.ReasonMessage
}

func (s *UpdateJobField) GetStatus() *string {
	return s.Status
}

func (s *UpdateJobField) SetExpectedValue(v string) *UpdateJobField {
	s.ExpectedValue = &v
	return s
}

func (s *UpdateJobField) SetField(v string) *UpdateJobField {
	s.Field = &v
	return s
}

func (s *UpdateJobField) SetOperationID(v string) *UpdateJobField {
	s.OperationID = &v
	return s
}

func (s *UpdateJobField) SetReasonCode(v string) *UpdateJobField {
	s.ReasonCode = &v
	return s
}

func (s *UpdateJobField) SetReasonMessage(v string) *UpdateJobField {
	s.ReasonMessage = &v
	return s
}

func (s *UpdateJobField) SetStatus(v string) *UpdateJobField {
	s.Status = &v
	return s
}

func (s *UpdateJobField) Validate() error {
	return dara.Validate(s)
}
