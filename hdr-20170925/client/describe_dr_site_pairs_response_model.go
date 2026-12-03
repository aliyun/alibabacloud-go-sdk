// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDrSitePairsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDrSitePairsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDrSitePairsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDrSitePairsResponseBody) *DescribeDrSitePairsResponse
	GetBody() *DescribeDrSitePairsResponseBody
}

type DescribeDrSitePairsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDrSitePairsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDrSitePairsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsResponse) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDrSitePairsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDrSitePairsResponse) GetBody() *DescribeDrSitePairsResponseBody {
	return s.Body
}

func (s *DescribeDrSitePairsResponse) SetHeaders(v map[string]*string) *DescribeDrSitePairsResponse {
	s.Headers = v
	return s
}

func (s *DescribeDrSitePairsResponse) SetStatusCode(v int32) *DescribeDrSitePairsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDrSitePairsResponse) SetBody(v *DescribeDrSitePairsResponseBody) *DescribeDrSitePairsResponse {
	s.Body = v
	return s
}

func (s *DescribeDrSitePairsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
