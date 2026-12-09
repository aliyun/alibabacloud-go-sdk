// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOrderRefundResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OrderRefundResponseBody
	GetCode() *string
	SetData(v string) *OrderRefundResponseBody
	GetData() *string
	SetMessage(v string) *OrderRefundResponseBody
	GetMessage() *string
	SetRequestId(v string) *OrderRefundResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OrderRefundResponseBody
	GetSuccess() *bool
}

type OrderRefundResponseBody struct {
	Code      *string `json:"code,omitempty" xml:"code,omitempty"`
	Data      *string `json:"data,omitempty" xml:"data,omitempty"`
	Message   *string `json:"message,omitempty" xml:"message,omitempty"`
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	Success   *bool   `json:"success,omitempty" xml:"success,omitempty"`
}

func (s OrderRefundResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OrderRefundResponseBody) GoString() string {
	return s.String()
}

func (s *OrderRefundResponseBody) GetCode() *string {
	return s.Code
}

func (s *OrderRefundResponseBody) GetData() *string {
	return s.Data
}

func (s *OrderRefundResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OrderRefundResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OrderRefundResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OrderRefundResponseBody) SetCode(v string) *OrderRefundResponseBody {
	s.Code = &v
	return s
}

func (s *OrderRefundResponseBody) SetData(v string) *OrderRefundResponseBody {
	s.Data = &v
	return s
}

func (s *OrderRefundResponseBody) SetMessage(v string) *OrderRefundResponseBody {
	s.Message = &v
	return s
}

func (s *OrderRefundResponseBody) SetRequestId(v string) *OrderRefundResponseBody {
	s.RequestId = &v
	return s
}

func (s *OrderRefundResponseBody) SetSuccess(v bool) *OrderRefundResponseBody {
	s.Success = &v
	return s
}

func (s *OrderRefundResponseBody) Validate() error {
	return dara.Validate(s)
}
