// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStaticIPPriceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeStaticIPPriceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeStaticIPPriceResponse
	GetStatusCode() *int32
	SetBody(v *DescribeStaticIPPriceResponseBody) *DescribeStaticIPPriceResponse
	GetBody() *DescribeStaticIPPriceResponseBody
}

type DescribeStaticIPPriceResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeStaticIPPriceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeStaticIPPriceResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeStaticIPPriceResponse) GoString() string {
	return s.String()
}

func (s *DescribeStaticIPPriceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeStaticIPPriceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeStaticIPPriceResponse) GetBody() *DescribeStaticIPPriceResponseBody {
	return s.Body
}

func (s *DescribeStaticIPPriceResponse) SetHeaders(v map[string]*string) *DescribeStaticIPPriceResponse {
	s.Headers = v
	return s
}

func (s *DescribeStaticIPPriceResponse) SetStatusCode(v int32) *DescribeStaticIPPriceResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeStaticIPPriceResponse) SetBody(v *DescribeStaticIPPriceResponseBody) *DescribeStaticIPPriceResponse {
	s.Body = v
	return s
}

func (s *DescribeStaticIPPriceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
