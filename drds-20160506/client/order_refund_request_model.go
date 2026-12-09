// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOrderRefundRequest interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *OrderRefundRequest
	GetData() *string
}

type OrderRefundRequest struct {
	// This parameter is required.
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s OrderRefundRequest) String() string {
	return dara.Prettify(s)
}

func (s OrderRefundRequest) GoString() string {
	return s.String()
}

func (s *OrderRefundRequest) GetData() *string {
	return s.Data
}

func (s *OrderRefundRequest) SetData(v string) *OrderRefundRequest {
	s.Data = &v
	return s
}

func (s *OrderRefundRequest) Validate() error {
	return dara.Validate(s)
}
