// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelDashboardExecutionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelDashboardExecutionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelDashboardExecutionResponse
	GetStatusCode() *int32
	SetBody(v *CancelDashboardExecutionResponseBody) *CancelDashboardExecutionResponse
	GetBody() *CancelDashboardExecutionResponseBody
}

type CancelDashboardExecutionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelDashboardExecutionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelDashboardExecutionResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelDashboardExecutionResponse) GoString() string {
	return s.String()
}

func (s *CancelDashboardExecutionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelDashboardExecutionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelDashboardExecutionResponse) GetBody() *CancelDashboardExecutionResponseBody {
	return s.Body
}

func (s *CancelDashboardExecutionResponse) SetHeaders(v map[string]*string) *CancelDashboardExecutionResponse {
	s.Headers = v
	return s
}

func (s *CancelDashboardExecutionResponse) SetStatusCode(v int32) *CancelDashboardExecutionResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelDashboardExecutionResponse) SetBody(v *CancelDashboardExecutionResponseBody) *CancelDashboardExecutionResponse {
	s.Body = v
	return s
}

func (s *CancelDashboardExecutionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
