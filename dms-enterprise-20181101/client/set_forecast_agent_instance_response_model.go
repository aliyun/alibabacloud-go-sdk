// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetForecastAgentInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetForecastAgentInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetForecastAgentInstanceResponse
	GetStatusCode() *int32
	SetBody(v *SetForecastAgentInstanceResponseBody) *SetForecastAgentInstanceResponse
	GetBody() *SetForecastAgentInstanceResponseBody
}

type SetForecastAgentInstanceResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetForecastAgentInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetForecastAgentInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s SetForecastAgentInstanceResponse) GoString() string {
	return s.String()
}

func (s *SetForecastAgentInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetForecastAgentInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetForecastAgentInstanceResponse) GetBody() *SetForecastAgentInstanceResponseBody {
	return s.Body
}

func (s *SetForecastAgentInstanceResponse) SetHeaders(v map[string]*string) *SetForecastAgentInstanceResponse {
	s.Headers = v
	return s
}

func (s *SetForecastAgentInstanceResponse) SetStatusCode(v int32) *SetForecastAgentInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *SetForecastAgentInstanceResponse) SetBody(v *SetForecastAgentInstanceResponseBody) *SetForecastAgentInstanceResponse {
	s.Body = v
	return s
}

func (s *SetForecastAgentInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
