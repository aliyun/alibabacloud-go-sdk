// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkFlowTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *UpdateWorkFlowTemplateResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *UpdateWorkFlowTemplateResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *UpdateWorkFlowTemplateResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateWorkFlowTemplateResponseBody
	GetSuccess() *bool
}

type UpdateWorkFlowTemplateResponseBody struct {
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
	// The ID of the request.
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

func (s UpdateWorkFlowTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkFlowTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateWorkFlowTemplateResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateWorkFlowTemplateResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *UpdateWorkFlowTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateWorkFlowTemplateResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateWorkFlowTemplateResponseBody) SetErrorCode(v string) *UpdateWorkFlowTemplateResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateWorkFlowTemplateResponseBody) SetErrorMessage(v string) *UpdateWorkFlowTemplateResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *UpdateWorkFlowTemplateResponseBody) SetRequestId(v string) *UpdateWorkFlowTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateWorkFlowTemplateResponseBody) SetSuccess(v bool) *UpdateWorkFlowTemplateResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateWorkFlowTemplateResponseBody) Validate() error {
	return dara.Validate(s)
}
