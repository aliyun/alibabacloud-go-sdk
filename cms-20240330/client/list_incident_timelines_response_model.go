// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentTimelinesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIncidentTimelinesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIncidentTimelinesResponse
	GetStatusCode() *int32
	SetBody(v *ListIncidentTimelinesResponseBody) *ListIncidentTimelinesResponse
	GetBody() *ListIncidentTimelinesResponseBody
}

type ListIncidentTimelinesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIncidentTimelinesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIncidentTimelinesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentTimelinesResponse) GoString() string {
	return s.String()
}

func (s *ListIncidentTimelinesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIncidentTimelinesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIncidentTimelinesResponse) GetBody() *ListIncidentTimelinesResponseBody {
	return s.Body
}

func (s *ListIncidentTimelinesResponse) SetHeaders(v map[string]*string) *ListIncidentTimelinesResponse {
	s.Headers = v
	return s
}

func (s *ListIncidentTimelinesResponse) SetStatusCode(v int32) *ListIncidentTimelinesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIncidentTimelinesResponse) SetBody(v *ListIncidentTimelinesResponseBody) *ListIncidentTimelinesResponse {
	s.Body = v
	return s
}

func (s *ListIncidentTimelinesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
