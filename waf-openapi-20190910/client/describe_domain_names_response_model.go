// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainNamesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDomainNamesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDomainNamesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDomainNamesResponseBody) *DescribeDomainNamesResponse
	GetBody() *DescribeDomainNamesResponseBody
}

type DescribeDomainNamesResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDomainNamesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDomainNamesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainNamesResponse) GoString() string {
	return s.String()
}

func (s *DescribeDomainNamesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDomainNamesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDomainNamesResponse) GetBody() *DescribeDomainNamesResponseBody {
	return s.Body
}

func (s *DescribeDomainNamesResponse) SetHeaders(v map[string]*string) *DescribeDomainNamesResponse {
	s.Headers = v
	return s
}

func (s *DescribeDomainNamesResponse) SetStatusCode(v int32) *DescribeDomainNamesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDomainNamesResponse) SetBody(v *DescribeDomainNamesResponseBody) *DescribeDomainNamesResponse {
	s.Body = v
	return s
}

func (s *DescribeDomainNamesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
