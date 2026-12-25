// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetForecastAgentInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetForecastAgentInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetForecastAgentInstanceResponse
	GetStatusCode() *int32
	SetBody(v *GetForecastAgentInstanceResponseBody) *GetForecastAgentInstanceResponse
	GetBody() *GetForecastAgentInstanceResponseBody
}

type GetForecastAgentInstanceResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetForecastAgentInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetForecastAgentInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s GetForecastAgentInstanceResponse) GoString() string {
	return s.String()
}

func (s *GetForecastAgentInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetForecastAgentInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetForecastAgentInstanceResponse) GetBody() *GetForecastAgentInstanceResponseBody {
	return s.Body
}

func (s *GetForecastAgentInstanceResponse) SetHeaders(v map[string]*string) *GetForecastAgentInstanceResponse {
	s.Headers = v
	return s
}

func (s *GetForecastAgentInstanceResponse) SetStatusCode(v int32) *GetForecastAgentInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *GetForecastAgentInstanceResponse) SetBody(v *GetForecastAgentInstanceResponseBody) *GetForecastAgentInstanceResponse {
	s.Body = v
	return s
}

func (s *GetForecastAgentInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
