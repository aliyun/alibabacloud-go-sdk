// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedRegisterServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ReversedRegisterServerResponseBody
	GetCode() *string
	SetMessage(v string) *ReversedRegisterServerResponseBody
	GetMessage() *string
	SetRequestId(v string) *ReversedRegisterServerResponseBody
	GetRequestId() *string
	SetServerId(v string) *ReversedRegisterServerResponseBody
	GetServerId() *string
	SetSuccess(v bool) *ReversedRegisterServerResponseBody
	GetSuccess() *bool
}

type ReversedRegisterServerResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F30C5967-3CBC-5E3A-8ADC-EAF9EEF200D9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the reverse-registered server.
	//
	// example:
	//
	// sr-000fzufp79icz33l4pak
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// Indicates whether the API call was successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ReversedRegisterServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReversedRegisterServerResponseBody) GoString() string {
	return s.String()
}

func (s *ReversedRegisterServerResponseBody) GetCode() *string {
	return s.Code
}

func (s *ReversedRegisterServerResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ReversedRegisterServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReversedRegisterServerResponseBody) GetServerId() *string {
	return s.ServerId
}

func (s *ReversedRegisterServerResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ReversedRegisterServerResponseBody) SetCode(v string) *ReversedRegisterServerResponseBody {
	s.Code = &v
	return s
}

func (s *ReversedRegisterServerResponseBody) SetMessage(v string) *ReversedRegisterServerResponseBody {
	s.Message = &v
	return s
}

func (s *ReversedRegisterServerResponseBody) SetRequestId(v string) *ReversedRegisterServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReversedRegisterServerResponseBody) SetServerId(v string) *ReversedRegisterServerResponseBody {
	s.ServerId = &v
	return s
}

func (s *ReversedRegisterServerResponseBody) SetSuccess(v bool) *ReversedRegisterServerResponseBody {
	s.Success = &v
	return s
}

func (s *ReversedRegisterServerResponseBody) Validate() error {
	return dara.Validate(s)
}
