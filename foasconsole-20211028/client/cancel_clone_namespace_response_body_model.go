// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelCloneNamespaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrCode(v string) *CancelCloneNamespaceResponseBody
	GetErrCode() *string
	SetMessage(v string) *CancelCloneNamespaceResponseBody
	GetMessage() *string
	SetRequestId(v string) *CancelCloneNamespaceResponseBody
	GetRequestId() *string
	SetResult(v bool) *CancelCloneNamespaceResponseBody
	GetResult() *bool
}

type CancelCloneNamespaceResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 000000
	ErrCode *string `json:"ErrCode,omitempty" xml:"ErrCode,omitempty"`
	// The returned message.
	//
	// example:
	//
	// The request to stop the namespace clone was accepted.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request to stop the cloning task was successfully submitted.
	Result *bool `json:"Result,omitempty" xml:"Result,omitempty"`
}

func (s CancelCloneNamespaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelCloneNamespaceResponseBody) GoString() string {
	return s.String()
}

func (s *CancelCloneNamespaceResponseBody) GetErrCode() *string {
	return s.ErrCode
}

func (s *CancelCloneNamespaceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CancelCloneNamespaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelCloneNamespaceResponseBody) GetResult() *bool {
	return s.Result
}

func (s *CancelCloneNamespaceResponseBody) SetErrCode(v string) *CancelCloneNamespaceResponseBody {
	s.ErrCode = &v
	return s
}

func (s *CancelCloneNamespaceResponseBody) SetMessage(v string) *CancelCloneNamespaceResponseBody {
	s.Message = &v
	return s
}

func (s *CancelCloneNamespaceResponseBody) SetRequestId(v string) *CancelCloneNamespaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelCloneNamespaceResponseBody) SetResult(v bool) *CancelCloneNamespaceResponseBody {
	s.Result = &v
	return s
}

func (s *CancelCloneNamespaceResponseBody) Validate() error {
	return dara.Validate(s)
}
