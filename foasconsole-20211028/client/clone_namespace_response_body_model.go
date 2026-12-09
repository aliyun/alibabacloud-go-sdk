// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneNamespaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrCode(v string) *CloneNamespaceResponseBody
	GetErrCode() *string
	SetMessage(v string) *CloneNamespaceResponseBody
	GetMessage() *string
	SetRequestId(v string) *CloneNamespaceResponseBody
	GetRequestId() *string
	SetResult(v bool) *CloneNamespaceResponseBody
	GetResult() *bool
}

type CloneNamespaceResponseBody struct {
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
	// The namespace clone request was accepted.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the cloning was successfully initiated.
	Result *bool `json:"Result,omitempty" xml:"Result,omitempty"`
}

func (s CloneNamespaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CloneNamespaceResponseBody) GoString() string {
	return s.String()
}

func (s *CloneNamespaceResponseBody) GetErrCode() *string {
	return s.ErrCode
}

func (s *CloneNamespaceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CloneNamespaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CloneNamespaceResponseBody) GetResult() *bool {
	return s.Result
}

func (s *CloneNamespaceResponseBody) SetErrCode(v string) *CloneNamespaceResponseBody {
	s.ErrCode = &v
	return s
}

func (s *CloneNamespaceResponseBody) SetMessage(v string) *CloneNamespaceResponseBody {
	s.Message = &v
	return s
}

func (s *CloneNamespaceResponseBody) SetRequestId(v string) *CloneNamespaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CloneNamespaceResponseBody) SetResult(v bool) *CloneNamespaceResponseBody {
	s.Result = &v
	return s
}

func (s *CloneNamespaceResponseBody) Validate() error {
	return dara.Validate(s)
}
