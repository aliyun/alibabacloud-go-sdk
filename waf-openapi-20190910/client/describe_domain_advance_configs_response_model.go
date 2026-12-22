// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainAdvanceConfigsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDomainAdvanceConfigsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDomainAdvanceConfigsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDomainAdvanceConfigsResponseBody) *DescribeDomainAdvanceConfigsResponse
	GetBody() *DescribeDomainAdvanceConfigsResponseBody
}

type DescribeDomainAdvanceConfigsResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDomainAdvanceConfigsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDomainAdvanceConfigsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainAdvanceConfigsResponse) GoString() string {
	return s.String()
}

func (s *DescribeDomainAdvanceConfigsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDomainAdvanceConfigsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDomainAdvanceConfigsResponse) GetBody() *DescribeDomainAdvanceConfigsResponseBody {
	return s.Body
}

func (s *DescribeDomainAdvanceConfigsResponse) SetHeaders(v map[string]*string) *DescribeDomainAdvanceConfigsResponse {
	s.Headers = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponse) SetStatusCode(v int32) *DescribeDomainAdvanceConfigsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponse) SetBody(v *DescribeDomainAdvanceConfigsResponseBody) *DescribeDomainAdvanceConfigsResponse {
	s.Body = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
