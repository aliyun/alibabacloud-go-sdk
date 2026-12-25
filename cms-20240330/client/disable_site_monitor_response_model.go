// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSiteMonitorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableSiteMonitorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableSiteMonitorResponse
	GetStatusCode() *int32
	SetBody(v *DisableSiteMonitorResponseBody) *DisableSiteMonitorResponse
	GetBody() *DisableSiteMonitorResponseBody
}

type DisableSiteMonitorResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableSiteMonitorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableSiteMonitorResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableSiteMonitorResponse) GoString() string {
	return s.String()
}

func (s *DisableSiteMonitorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableSiteMonitorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableSiteMonitorResponse) GetBody() *DisableSiteMonitorResponseBody {
	return s.Body
}

func (s *DisableSiteMonitorResponse) SetHeaders(v map[string]*string) *DisableSiteMonitorResponse {
	s.Headers = v
	return s
}

func (s *DisableSiteMonitorResponse) SetStatusCode(v int32) *DisableSiteMonitorResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableSiteMonitorResponse) SetBody(v *DisableSiteMonitorResponseBody) *DisableSiteMonitorResponse {
	s.Body = v
	return s
}

func (s *DisableSiteMonitorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
