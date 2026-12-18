// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardExecutionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDashboardExecutionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDashboardExecutionResponse
	GetStatusCode() *int32
	SetBody(v *GetDashboardExecutionResponseBody) *GetDashboardExecutionResponse
	GetBody() *GetDashboardExecutionResponseBody
}

type GetDashboardExecutionResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDashboardExecutionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDashboardExecutionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionResponse) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDashboardExecutionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDashboardExecutionResponse) GetBody() *GetDashboardExecutionResponseBody {
	return s.Body
}

func (s *GetDashboardExecutionResponse) SetHeaders(v map[string]*string) *GetDashboardExecutionResponse {
	s.Headers = v
	return s
}

func (s *GetDashboardExecutionResponse) SetStatusCode(v int32) *GetDashboardExecutionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDashboardExecutionResponse) SetBody(v *GetDashboardExecutionResponseBody) *GetDashboardExecutionResponse {
	s.Body = v
	return s
}

func (s *GetDashboardExecutionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
