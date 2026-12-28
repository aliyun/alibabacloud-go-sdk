// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iActiveContactChannelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ActiveContactChannelResponseBody
	GetCode() *string
	SetMessage(v string) *ActiveContactChannelResponseBody
	GetMessage() *string
	SetRequestId(v string) *ActiveContactChannelResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ActiveContactChannelResponseBody
	GetSuccess() *bool
}

type ActiveContactChannelResponseBody struct {
	// The business result code of the activation request.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the processing result for the activation request. This field may be omitted if the activation is successful. The example only illustrates the meaning of success, and the actual text is subject to the response. Use the Success field to determine whether the activation was successful.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID, which is used to track the processing status of the request.
	//
	// example:
	//
	// A1B2C3D4-5E6F-4789-8ABC-0123456789AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the activation was successful. A value of `true` indicates success.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ActiveContactChannelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ActiveContactChannelResponseBody) GoString() string {
	return s.String()
}

func (s *ActiveContactChannelResponseBody) GetCode() *string {
	return s.Code
}

func (s *ActiveContactChannelResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ActiveContactChannelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ActiveContactChannelResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ActiveContactChannelResponseBody) SetCode(v string) *ActiveContactChannelResponseBody {
	s.Code = &v
	return s
}

func (s *ActiveContactChannelResponseBody) SetMessage(v string) *ActiveContactChannelResponseBody {
	s.Message = &v
	return s
}

func (s *ActiveContactChannelResponseBody) SetRequestId(v string) *ActiveContactChannelResponseBody {
	s.RequestId = &v
	return s
}

func (s *ActiveContactChannelResponseBody) SetSuccess(v bool) *ActiveContactChannelResponseBody {
	s.Success = &v
	return s
}

func (s *ActiveContactChannelResponseBody) Validate() error {
	return dara.Validate(s)
}
