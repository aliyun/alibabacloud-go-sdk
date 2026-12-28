// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSiteMonitorsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSiteMonitorsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSiteMonitorsResponse
	GetStatusCode() *int32
	SetBody(v *ListSiteMonitorsResponseBody) *ListSiteMonitorsResponse
	GetBody() *ListSiteMonitorsResponseBody
}

type ListSiteMonitorsResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSiteMonitorsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSiteMonitorsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSiteMonitorsResponse) GoString() string {
	return s.String()
}

func (s *ListSiteMonitorsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSiteMonitorsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSiteMonitorsResponse) GetBody() *ListSiteMonitorsResponseBody {
	return s.Body
}

func (s *ListSiteMonitorsResponse) SetHeaders(v map[string]*string) *ListSiteMonitorsResponse {
	s.Headers = v
	return s
}

func (s *ListSiteMonitorsResponse) SetStatusCode(v int32) *ListSiteMonitorsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSiteMonitorsResponse) SetBody(v *ListSiteMonitorsResponseBody) *ListSiteMonitorsResponse {
	s.Body = v
	return s
}

func (s *ListSiteMonitorsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
