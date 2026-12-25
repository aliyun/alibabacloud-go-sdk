// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkFlowTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int64) *CreateWorkFlowTemplateResponseBody
	GetData() *int64
	SetErrorCode(v string) *CreateWorkFlowTemplateResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *CreateWorkFlowTemplateResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *CreateWorkFlowTemplateResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateWorkFlowTemplateResponseBody
	GetSuccess() *bool
}

type CreateWorkFlowTemplateResponseBody struct {
	// The ID of the approval template.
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
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateWorkFlowTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkFlowTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *CreateWorkFlowTemplateResponseBody) GetData() *int64 {
	return s.Data
}

func (s *CreateWorkFlowTemplateResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateWorkFlowTemplateResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *CreateWorkFlowTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateWorkFlowTemplateResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateWorkFlowTemplateResponseBody) SetData(v int64) *CreateWorkFlowTemplateResponseBody {
	s.Data = &v
	return s
}

func (s *CreateWorkFlowTemplateResponseBody) SetErrorCode(v string) *CreateWorkFlowTemplateResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateWorkFlowTemplateResponseBody) SetErrorMessage(v string) *CreateWorkFlowTemplateResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *CreateWorkFlowTemplateResponseBody) SetRequestId(v string) *CreateWorkFlowTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateWorkFlowTemplateResponseBody) SetSuccess(v bool) *CreateWorkFlowTemplateResponseBody {
	s.Success = &v
	return s
}

func (s *CreateWorkFlowTemplateResponseBody) Validate() error {
	return dara.Validate(s)
}
