// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetricResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMetricResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMetricResponse
	GetStatusCode() *int32
	SetBody(v *GetMetricResponseBody) *GetMetricResponse
	GetBody() *GetMetricResponseBody
}

type GetMetricResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMetricResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMetricResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMetricResponse) GoString() string {
	return s.String()
}

func (s *GetMetricResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMetricResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMetricResponse) GetBody() *GetMetricResponseBody {
	return s.Body
}

func (s *GetMetricResponse) SetHeaders(v map[string]*string) *GetMetricResponse {
	s.Headers = v
	return s
}

func (s *GetMetricResponse) SetStatusCode(v int32) *GetMetricResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMetricResponse) SetBody(v *GetMetricResponseBody) *GetMetricResponse {
	s.Body = v
	return s
}

func (s *GetMetricResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
