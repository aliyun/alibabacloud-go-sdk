// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairStatisticsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSitePairStatisticsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSitePairStatisticsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSitePairStatisticsResponseBody) *DescribeSitePairStatisticsResponse
	GetBody() *DescribeSitePairStatisticsResponseBody
}

type DescribeSitePairStatisticsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSitePairStatisticsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSitePairStatisticsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponse) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSitePairStatisticsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSitePairStatisticsResponse) GetBody() *DescribeSitePairStatisticsResponseBody {
	return s.Body
}

func (s *DescribeSitePairStatisticsResponse) SetHeaders(v map[string]*string) *DescribeSitePairStatisticsResponse {
	s.Headers = v
	return s
}

func (s *DescribeSitePairStatisticsResponse) SetStatusCode(v int32) *DescribeSitePairStatisticsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSitePairStatisticsResponse) SetBody(v *DescribeSitePairStatisticsResponseBody) *DescribeSitePairStatisticsResponse {
	s.Body = v
	return s
}

func (s *DescribeSitePairStatisticsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
