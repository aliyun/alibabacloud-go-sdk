// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainBasicConfigsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDomainBasicConfigsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDomainBasicConfigsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDomainBasicConfigsResponseBody) *DescribeDomainBasicConfigsResponse
	GetBody() *DescribeDomainBasicConfigsResponseBody
}

type DescribeDomainBasicConfigsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDomainBasicConfigsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDomainBasicConfigsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainBasicConfigsResponse) GoString() string {
	return s.String()
}

func (s *DescribeDomainBasicConfigsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDomainBasicConfigsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDomainBasicConfigsResponse) GetBody() *DescribeDomainBasicConfigsResponseBody {
	return s.Body
}

func (s *DescribeDomainBasicConfigsResponse) SetHeaders(v map[string]*string) *DescribeDomainBasicConfigsResponse {
	s.Headers = v
	return s
}

func (s *DescribeDomainBasicConfigsResponse) SetStatusCode(v int32) *DescribeDomainBasicConfigsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponse) SetBody(v *DescribeDomainBasicConfigsResponseBody) *DescribeDomainBasicConfigsResponse {
	s.Body = v
	return s
}

func (s *DescribeDomainBasicConfigsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
