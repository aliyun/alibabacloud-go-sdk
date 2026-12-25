// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSiteMonitorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSiteMonitorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSiteMonitorResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSiteMonitorResponseBody) *UpdateSiteMonitorResponse
	GetBody() *UpdateSiteMonitorResponseBody
}

type UpdateSiteMonitorResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSiteMonitorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSiteMonitorResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSiteMonitorResponse) GoString() string {
	return s.String()
}

func (s *UpdateSiteMonitorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSiteMonitorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSiteMonitorResponse) GetBody() *UpdateSiteMonitorResponseBody {
	return s.Body
}

func (s *UpdateSiteMonitorResponse) SetHeaders(v map[string]*string) *UpdateSiteMonitorResponse {
	s.Headers = v
	return s
}

func (s *UpdateSiteMonitorResponse) SetStatusCode(v int32) *UpdateSiteMonitorResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSiteMonitorResponse) SetBody(v *UpdateSiteMonitorResponseBody) *UpdateSiteMonitorResponse {
	s.Body = v
	return s
}

func (s *UpdateSiteMonitorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
