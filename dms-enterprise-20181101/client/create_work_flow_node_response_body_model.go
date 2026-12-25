// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkFlowNodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int64) *CreateWorkFlowNodeResponseBody
	GetData() *int64
	SetErrorCode(v string) *CreateWorkFlowNodeResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *CreateWorkFlowNodeResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *CreateWorkFlowNodeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateWorkFlowNodeResponseBody
	GetSuccess() *bool
}

type CreateWorkFlowNodeResponseBody struct {
	// The ID of the approval node.
	//
	// example:
	//
	// 1
	Data *int64 `json:"Data,omitempty" xml:"Data,omitempty"`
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

func (s CreateWorkFlowNodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkFlowNodeResponseBody) GoString() string {
	return s.String()
}

func (s *CreateWorkFlowNodeResponseBody) GetData() *int64 {
	return s.Data
}

func (s *CreateWorkFlowNodeResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateWorkFlowNodeResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *CreateWorkFlowNodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateWorkFlowNodeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateWorkFlowNodeResponseBody) SetData(v int64) *CreateWorkFlowNodeResponseBody {
	s.Data = &v
	return s
}

func (s *CreateWorkFlowNodeResponseBody) SetErrorCode(v string) *CreateWorkFlowNodeResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateWorkFlowNodeResponseBody) SetErrorMessage(v string) *CreateWorkFlowNodeResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *CreateWorkFlowNodeResponseBody) SetRequestId(v string) *CreateWorkFlowNodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateWorkFlowNodeResponseBody) SetSuccess(v bool) *CreateWorkFlowNodeResponseBody {
	s.Success = &v
	return s
}

func (s *CreateWorkFlowNodeResponseBody) Validate() error {
	return dara.Validate(s)
}
