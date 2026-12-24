// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentInvestigationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIncidentInvestigationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIncidentInvestigationsResponse
	GetStatusCode() *int32
	SetBody(v *ListIncidentInvestigationsResponseBody) *ListIncidentInvestigationsResponse
	GetBody() *ListIncidentInvestigationsResponseBody
}

type ListIncidentInvestigationsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIncidentInvestigationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIncidentInvestigationsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentInvestigationsResponse) GoString() string {
	return s.String()
}

func (s *ListIncidentInvestigationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIncidentInvestigationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIncidentInvestigationsResponse) GetBody() *ListIncidentInvestigationsResponseBody {
	return s.Body
}

func (s *ListIncidentInvestigationsResponse) SetHeaders(v map[string]*string) *ListIncidentInvestigationsResponse {
	s.Headers = v
	return s
}

func (s *ListIncidentInvestigationsResponse) SetStatusCode(v int32) *ListIncidentInvestigationsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIncidentInvestigationsResponse) SetBody(v *ListIncidentInvestigationsResponseBody) *ListIncidentInvestigationsResponse {
	s.Body = v
	return s
}

func (s *ListIncidentInvestigationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
