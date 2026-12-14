// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessageTagResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *GetMessageTagResponseBody
	GetCode() *int32
	SetData(v string) *GetMessageTagResponseBody
	GetData() *string
	SetMessage(v string) *GetMessageTagResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetMessageTagResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetMessageTagResponseBody
	GetSuccess() *bool
}

type GetMessageTagResponseBody struct {
	Code      *int32  `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      *string `json:"Data,omitempty" xml:"Data,omitempty"`
	Message   *string `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetMessageTagResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMessageTagResponseBody) GoString() string {
	return s.String()
}

func (s *GetMessageTagResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *GetMessageTagResponseBody) GetData() *string {
	return s.Data
}

func (s *GetMessageTagResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetMessageTagResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMessageTagResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetMessageTagResponseBody) SetCode(v int32) *GetMessageTagResponseBody {
	s.Code = &v
	return s
}

func (s *GetMessageTagResponseBody) SetData(v string) *GetMessageTagResponseBody {
	s.Data = &v
	return s
}

func (s *GetMessageTagResponseBody) SetMessage(v string) *GetMessageTagResponseBody {
	s.Message = &v
	return s
}

func (s *GetMessageTagResponseBody) SetRequestId(v string) *GetMessageTagResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMessageTagResponseBody) SetSuccess(v bool) *GetMessageTagResponseBody {
	s.Success = &v
	return s
}

func (s *GetMessageTagResponseBody) Validate() error {
	return dara.Validate(s)
}
