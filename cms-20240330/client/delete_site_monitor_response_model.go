// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSiteMonitorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSiteMonitorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSiteMonitorResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSiteMonitorResponseBody) *DeleteSiteMonitorResponse
	GetBody() *DeleteSiteMonitorResponseBody
}

type DeleteSiteMonitorResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSiteMonitorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSiteMonitorResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSiteMonitorResponse) GoString() string {
	return s.String()
}

func (s *DeleteSiteMonitorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSiteMonitorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSiteMonitorResponse) GetBody() *DeleteSiteMonitorResponseBody {
	return s.Body
}

func (s *DeleteSiteMonitorResponse) SetHeaders(v map[string]*string) *DeleteSiteMonitorResponse {
	s.Headers = v
	return s
}

func (s *DeleteSiteMonitorResponse) SetStatusCode(v int32) *DeleteSiteMonitorResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSiteMonitorResponse) SetBody(v *DeleteSiteMonitorResponseBody) *DeleteSiteMonitorResponse {
	s.Body = v
	return s
}

func (s *DeleteSiteMonitorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
