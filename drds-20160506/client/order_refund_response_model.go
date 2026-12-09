// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOrderRefundResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OrderRefundResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OrderRefundResponse
	GetStatusCode() *int32
	SetBody(v *OrderRefundResponseBody) *OrderRefundResponse
	GetBody() *OrderRefundResponseBody
}

type OrderRefundResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OrderRefundResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OrderRefundResponse) String() string {
	return dara.Prettify(s)
}

func (s OrderRefundResponse) GoString() string {
	return s.String()
}

func (s *OrderRefundResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OrderRefundResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OrderRefundResponse) GetBody() *OrderRefundResponseBody {
	return s.Body
}

func (s *OrderRefundResponse) SetHeaders(v map[string]*string) *OrderRefundResponse {
	s.Headers = v
	return s
}

func (s *OrderRefundResponse) SetStatusCode(v int32) *OrderRefundResponse {
	s.StatusCode = &v
	return s
}

func (s *OrderRefundResponse) SetBody(v *OrderRefundResponseBody) *OrderRefundResponse {
	s.Body = v
	return s
}

func (s *OrderRefundResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
