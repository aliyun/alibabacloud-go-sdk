// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBuyLxCommodityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BuyLxCommodityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BuyLxCommodityResponse
	GetStatusCode() *int32
	SetBody(v *BuyLxCommodityResponseBody) *BuyLxCommodityResponse
	GetBody() *BuyLxCommodityResponseBody
}

type BuyLxCommodityResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BuyLxCommodityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BuyLxCommodityResponse) String() string {
	return dara.Prettify(s)
}

func (s BuyLxCommodityResponse) GoString() string {
	return s.String()
}

func (s *BuyLxCommodityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BuyLxCommodityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BuyLxCommodityResponse) GetBody() *BuyLxCommodityResponseBody {
	return s.Body
}

func (s *BuyLxCommodityResponse) SetHeaders(v map[string]*string) *BuyLxCommodityResponse {
	s.Headers = v
	return s
}

func (s *BuyLxCommodityResponse) SetStatusCode(v int32) *BuyLxCommodityResponse {
	s.StatusCode = &v
	return s
}

func (s *BuyLxCommodityResponse) SetBody(v *BuyLxCommodityResponseBody) *BuyLxCommodityResponse {
	s.Body = v
	return s
}

func (s *BuyLxCommodityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
