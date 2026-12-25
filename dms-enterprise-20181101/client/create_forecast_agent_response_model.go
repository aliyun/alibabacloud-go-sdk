// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateForecastAgentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateForecastAgentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateForecastAgentResponse
	GetStatusCode() *int32
	SetBody(v *CreateForecastAgentResponseBody) *CreateForecastAgentResponse
	GetBody() *CreateForecastAgentResponseBody
}

type CreateForecastAgentResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateForecastAgentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateForecastAgentResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateForecastAgentResponse) GoString() string {
	return s.String()
}

func (s *CreateForecastAgentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateForecastAgentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateForecastAgentResponse) GetBody() *CreateForecastAgentResponseBody {
	return s.Body
}

func (s *CreateForecastAgentResponse) SetHeaders(v map[string]*string) *CreateForecastAgentResponse {
	s.Headers = v
	return s
}

func (s *CreateForecastAgentResponse) SetStatusCode(v int32) *CreateForecastAgentResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateForecastAgentResponse) SetBody(v *CreateForecastAgentResponseBody) *CreateForecastAgentResponse {
	s.Body = v
	return s
}

func (s *CreateForecastAgentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
