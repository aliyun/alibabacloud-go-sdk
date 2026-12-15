// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttachTempURLResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAttachTempURLResponseBody
	GetCode() *string
	SetData(v string) *GetAttachTempURLResponseBody
	GetData() *string
	SetMessage(v string) *GetAttachTempURLResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAttachTempURLResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAttachTempURLResponseBody
	GetSuccess() *bool
}

type GetAttachTempURLResponseBody struct {
	Code      *string `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      *string `json:"Data,omitempty" xml:"Data,omitempty"`
	Message   *string `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetAttachTempURLResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAttachTempURLResponseBody) GoString() string {
	return s.String()
}

func (s *GetAttachTempURLResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAttachTempURLResponseBody) GetData() *string {
	return s.Data
}

func (s *GetAttachTempURLResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAttachTempURLResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAttachTempURLResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAttachTempURLResponseBody) SetCode(v string) *GetAttachTempURLResponseBody {
	s.Code = &v
	return s
}

func (s *GetAttachTempURLResponseBody) SetData(v string) *GetAttachTempURLResponseBody {
	s.Data = &v
	return s
}

func (s *GetAttachTempURLResponseBody) SetMessage(v string) *GetAttachTempURLResponseBody {
	s.Message = &v
	return s
}

func (s *GetAttachTempURLResponseBody) SetRequestId(v string) *GetAttachTempURLResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAttachTempURLResponseBody) SetSuccess(v bool) *GetAttachTempURLResponseBody {
	s.Success = &v
	return s
}

func (s *GetAttachTempURLResponseBody) Validate() error {
	return dara.Validate(s)
}
