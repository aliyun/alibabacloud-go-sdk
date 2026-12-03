// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSiteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSiteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSiteResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSiteResponseBody) *DescribeSiteResponse
	GetBody() *DescribeSiteResponseBody
}

type DescribeSiteResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSiteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSiteResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteResponse) GoString() string {
	return s.String()
}

func (s *DescribeSiteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSiteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSiteResponse) GetBody() *DescribeSiteResponseBody {
	return s.Body
}

func (s *DescribeSiteResponse) SetHeaders(v map[string]*string) *DescribeSiteResponse {
	s.Headers = v
	return s
}

func (s *DescribeSiteResponse) SetStatusCode(v int32) *DescribeSiteResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSiteResponse) SetBody(v *DescribeSiteResponseBody) *DescribeSiteResponse {
	s.Body = v
	return s
}

func (s *DescribeSiteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
