// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryParentTunnelMetricResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryParentTunnelMetricResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryParentTunnelMetricResponse
	GetStatusCode() *int32
	SetBody(v *QueryParentTunnelMetricResponseBody) *QueryParentTunnelMetricResponse
	GetBody() *QueryParentTunnelMetricResponseBody
}

type QueryParentTunnelMetricResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryParentTunnelMetricResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryParentTunnelMetricResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryParentTunnelMetricResponse) GoString() string {
	return s.String()
}

func (s *QueryParentTunnelMetricResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryParentTunnelMetricResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryParentTunnelMetricResponse) GetBody() *QueryParentTunnelMetricResponseBody {
	return s.Body
}

func (s *QueryParentTunnelMetricResponse) SetHeaders(v map[string]*string) *QueryParentTunnelMetricResponse {
	s.Headers = v
	return s
}

func (s *QueryParentTunnelMetricResponse) SetStatusCode(v int32) *QueryParentTunnelMetricResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryParentTunnelMetricResponse) SetBody(v *QueryParentTunnelMetricResponseBody) *QueryParentTunnelMetricResponse {
	s.Body = v
	return s
}

func (s *QueryParentTunnelMetricResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
