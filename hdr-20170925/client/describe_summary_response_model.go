// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSummaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSummaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSummaryResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSummaryResponseBody) *DescribeSummaryResponse
	GetBody() *DescribeSummaryResponseBody
}

type DescribeSummaryResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSummaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSummaryResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponse) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSummaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSummaryResponse) GetBody() *DescribeSummaryResponseBody {
	return s.Body
}

func (s *DescribeSummaryResponse) SetHeaders(v map[string]*string) *DescribeSummaryResponse {
	s.Headers = v
	return s
}

func (s *DescribeSummaryResponse) SetStatusCode(v int32) *DescribeSummaryResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSummaryResponse) SetBody(v *DescribeSummaryResponseBody) *DescribeSummaryResponse {
	s.Body = v
	return s
}

func (s *DescribeSummaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
