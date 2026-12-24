// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentEventsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIncidentEventsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIncidentEventsResponse
	GetStatusCode() *int32
	SetBody(v *ListIncidentEventsResponseBody) *ListIncidentEventsResponse
	GetBody() *ListIncidentEventsResponseBody
}

type ListIncidentEventsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIncidentEventsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIncidentEventsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentEventsResponse) GoString() string {
	return s.String()
}

func (s *ListIncidentEventsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIncidentEventsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIncidentEventsResponse) GetBody() *ListIncidentEventsResponseBody {
	return s.Body
}

func (s *ListIncidentEventsResponse) SetHeaders(v map[string]*string) *ListIncidentEventsResponse {
	s.Headers = v
	return s
}

func (s *ListIncidentEventsResponse) SetStatusCode(v int32) *ListIncidentEventsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIncidentEventsResponse) SetBody(v *ListIncidentEventsResponseBody) *ListIncidentEventsResponse {
	s.Body = v
	return s
}

func (s *ListIncidentEventsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
