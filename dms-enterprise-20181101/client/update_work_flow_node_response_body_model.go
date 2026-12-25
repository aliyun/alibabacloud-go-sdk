// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkFlowNodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *UpdateWorkFlowNodeResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *UpdateWorkFlowNodeResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *UpdateWorkFlowNodeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateWorkFlowNodeResponseBody
	GetSuccess() *bool
}

type UpdateWorkFlowNodeResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 403
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 34E01EDD-6A16-4CF0-9541-C644D1BE01AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// - **true**: The request was successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateWorkFlowNodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkFlowNodeResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateWorkFlowNodeResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateWorkFlowNodeResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *UpdateWorkFlowNodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateWorkFlowNodeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateWorkFlowNodeResponseBody) SetErrorCode(v string) *UpdateWorkFlowNodeResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateWorkFlowNodeResponseBody) SetErrorMessage(v string) *UpdateWorkFlowNodeResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *UpdateWorkFlowNodeResponseBody) SetRequestId(v string) *UpdateWorkFlowNodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateWorkFlowNodeResponseBody) SetSuccess(v bool) *UpdateWorkFlowNodeResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateWorkFlowNodeResponseBody) Validate() error {
	return dara.Validate(s)
}
