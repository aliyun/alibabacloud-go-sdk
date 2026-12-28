// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAddonMetricsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAddonMetricsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAddonMetricsResponse
	GetStatusCode() *int32
	SetBody(v *GetAddonMetricsResponseBody) *GetAddonMetricsResponse
	GetBody() *GetAddonMetricsResponseBody
}

type GetAddonMetricsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAddonMetricsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAddonMetricsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAddonMetricsResponse) GoString() string {
	return s.String()
}

func (s *GetAddonMetricsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAddonMetricsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAddonMetricsResponse) GetBody() *GetAddonMetricsResponseBody {
	return s.Body
}

func (s *GetAddonMetricsResponse) SetHeaders(v map[string]*string) *GetAddonMetricsResponse {
	s.Headers = v
	return s
}

func (s *GetAddonMetricsResponse) SetStatusCode(v int32) *GetAddonMetricsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAddonMetricsResponse) SetBody(v *GetAddonMetricsResponseBody) *GetAddonMetricsResponse {
	s.Body = v
	return s
}

func (s *GetAddonMetricsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
