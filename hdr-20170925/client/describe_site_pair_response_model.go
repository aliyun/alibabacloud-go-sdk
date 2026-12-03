// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSitePairResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSitePairResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSitePairResponseBody) *DescribeSitePairResponse
	GetBody() *DescribeSitePairResponseBody
}

type DescribeSitePairResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSitePairResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSitePairResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairResponse) GoString() string {
	return s.String()
}

func (s *DescribeSitePairResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSitePairResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSitePairResponse) GetBody() *DescribeSitePairResponseBody {
	return s.Body
}

func (s *DescribeSitePairResponse) SetHeaders(v map[string]*string) *DescribeSitePairResponse {
	s.Headers = v
	return s
}

func (s *DescribeSitePairResponse) SetStatusCode(v int32) *DescribeSitePairResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSitePairResponse) SetBody(v *DescribeSitePairResponseBody) *DescribeSitePairResponse {
	s.Body = v
	return s
}

func (s *DescribeSitePairResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
