// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSitePairsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSitePairsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSitePairsResponseBody) *DescribeSitePairsResponse
	GetBody() *DescribeSitePairsResponseBody
}

type DescribeSitePairsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSitePairsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSitePairsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairsResponse) GoString() string {
	return s.String()
}

func (s *DescribeSitePairsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSitePairsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSitePairsResponse) GetBody() *DescribeSitePairsResponseBody {
	return s.Body
}

func (s *DescribeSitePairsResponse) SetHeaders(v map[string]*string) *DescribeSitePairsResponse {
	s.Headers = v
	return s
}

func (s *DescribeSitePairsResponse) SetStatusCode(v int32) *DescribeSitePairsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSitePairsResponse) SetBody(v *DescribeSitePairsResponseBody) *DescribeSitePairsResponse {
	s.Body = v
	return s
}

func (s *DescribeSitePairsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
