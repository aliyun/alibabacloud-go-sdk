// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasApplicationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSasApplicationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSasApplicationsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSasApplicationsResponseBody) *DescribeSasApplicationsResponse
	GetBody() *DescribeSasApplicationsResponseBody
}

type DescribeSasApplicationsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSasApplicationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSasApplicationsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasApplicationsResponse) GoString() string {
	return s.String()
}

func (s *DescribeSasApplicationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSasApplicationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSasApplicationsResponse) GetBody() *DescribeSasApplicationsResponseBody {
	return s.Body
}

func (s *DescribeSasApplicationsResponse) SetHeaders(v map[string]*string) *DescribeSasApplicationsResponse {
	s.Headers = v
	return s
}

func (s *DescribeSasApplicationsResponse) SetStatusCode(v int32) *DescribeSasApplicationsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSasApplicationsResponse) SetBody(v *DescribeSasApplicationsResponseBody) *DescribeSasApplicationsResponse {
	s.Body = v
	return s
}

func (s *DescribeSasApplicationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
