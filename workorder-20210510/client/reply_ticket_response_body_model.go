// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplyTicketResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ReplyTicketResponseBody
	GetCode() *int32
	SetData(v string) *ReplyTicketResponseBody
	GetData() *string
	SetMessage(v string) *ReplyTicketResponseBody
	GetMessage() *string
	SetRequestId(v string) *ReplyTicketResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ReplyTicketResponseBody
	GetSuccess() *bool
}

type ReplyTicketResponseBody struct {
	Code      *int32  `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      *string `json:"Data,omitempty" xml:"Data,omitempty"`
	Message   *string `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ReplyTicketResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReplyTicketResponseBody) GoString() string {
	return s.String()
}

func (s *ReplyTicketResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ReplyTicketResponseBody) GetData() *string {
	return s.Data
}

func (s *ReplyTicketResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ReplyTicketResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReplyTicketResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ReplyTicketResponseBody) SetCode(v int32) *ReplyTicketResponseBody {
	s.Code = &v
	return s
}

func (s *ReplyTicketResponseBody) SetData(v string) *ReplyTicketResponseBody {
	s.Data = &v
	return s
}

func (s *ReplyTicketResponseBody) SetMessage(v string) *ReplyTicketResponseBody {
	s.Message = &v
	return s
}

func (s *ReplyTicketResponseBody) SetRequestId(v string) *ReplyTicketResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReplyTicketResponseBody) SetSuccess(v bool) *ReplyTicketResponseBody {
	s.Success = &v
	return s
}

func (s *ReplyTicketResponseBody) Validate() error {
	return dara.Validate(s)
}
