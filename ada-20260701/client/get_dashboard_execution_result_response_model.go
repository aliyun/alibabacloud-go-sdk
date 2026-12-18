// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardExecutionResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDashboardExecutionResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDashboardExecutionResultResponse
	GetStatusCode() *int32
	SetBody(v *GetDashboardExecutionResultResponseBody) *GetDashboardExecutionResultResponse
	GetBody() *GetDashboardExecutionResultResponseBody
}

type GetDashboardExecutionResultResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDashboardExecutionResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDashboardExecutionResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionResultResponse) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDashboardExecutionResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDashboardExecutionResultResponse) GetBody() *GetDashboardExecutionResultResponseBody {
	return s.Body
}

func (s *GetDashboardExecutionResultResponse) SetHeaders(v map[string]*string) *GetDashboardExecutionResultResponse {
	s.Headers = v
	return s
}

func (s *GetDashboardExecutionResultResponse) SetStatusCode(v int32) *GetDashboardExecutionResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDashboardExecutionResultResponse) SetBody(v *GetDashboardExecutionResultResponseBody) *GetDashboardExecutionResultResponse {
	s.Body = v
	return s
}

func (s *GetDashboardExecutionResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
