// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeForecastAgentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeForecastAgentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeForecastAgentResponse
	GetStatusCode() *int32
	SetBody(v *DescribeForecastAgentResponseBody) *DescribeForecastAgentResponse
	GetBody() *DescribeForecastAgentResponseBody
}

type DescribeForecastAgentResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeForecastAgentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeForecastAgentResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeForecastAgentResponse) GoString() string {
	return s.String()
}

func (s *DescribeForecastAgentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeForecastAgentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeForecastAgentResponse) GetBody() *DescribeForecastAgentResponseBody {
	return s.Body
}

func (s *DescribeForecastAgentResponse) SetHeaders(v map[string]*string) *DescribeForecastAgentResponse {
	s.Headers = v
	return s
}

func (s *DescribeForecastAgentResponse) SetStatusCode(v int32) *DescribeForecastAgentResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeForecastAgentResponse) SetBody(v *DescribeForecastAgentResponseBody) *DescribeForecastAgentResponse {
	s.Body = v
	return s
}

func (s *DescribeForecastAgentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
