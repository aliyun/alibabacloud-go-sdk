// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasInstancesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSasInstancesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSasInstancesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSasInstancesResponseBody) *DescribeSasInstancesResponse
	GetBody() *DescribeSasInstancesResponseBody
}

type DescribeSasInstancesResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSasInstancesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSasInstancesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasInstancesResponse) GoString() string {
	return s.String()
}

func (s *DescribeSasInstancesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSasInstancesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSasInstancesResponse) GetBody() *DescribeSasInstancesResponseBody {
	return s.Body
}

func (s *DescribeSasInstancesResponse) SetHeaders(v map[string]*string) *DescribeSasInstancesResponse {
	s.Headers = v
	return s
}

func (s *DescribeSasInstancesResponse) SetStatusCode(v int32) *DescribeSasInstancesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSasInstancesResponse) SetBody(v *DescribeSasInstancesResponseBody) *DescribeSasInstancesResponse {
	s.Body = v
	return s
}

func (s *DescribeSasInstancesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
