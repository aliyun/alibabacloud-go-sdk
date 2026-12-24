// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSiteMonitorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSiteMonitorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSiteMonitorResponse
	GetStatusCode() *int32
	SetBody(v *GetSiteMonitorResponseBody) *GetSiteMonitorResponse
	GetBody() *GetSiteMonitorResponseBody
}

type GetSiteMonitorResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSiteMonitorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSiteMonitorResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorResponse) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSiteMonitorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSiteMonitorResponse) GetBody() *GetSiteMonitorResponseBody {
	return s.Body
}

func (s *GetSiteMonitorResponse) SetHeaders(v map[string]*string) *GetSiteMonitorResponse {
	s.Headers = v
	return s
}

func (s *GetSiteMonitorResponse) SetStatusCode(v int32) *GetSiteMonitorResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSiteMonitorResponse) SetBody(v *GetSiteMonitorResponseBody) *GetSiteMonitorResponse {
	s.Body = v
	return s
}

func (s *GetSiteMonitorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
