// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactRegionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIncidentImpactRegionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIncidentImpactRegionsResponse
	GetStatusCode() *int32
	SetBody(v *ListIncidentImpactRegionsResponseBody) *ListIncidentImpactRegionsResponse
	GetBody() *ListIncidentImpactRegionsResponseBody
}

type ListIncidentImpactRegionsResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIncidentImpactRegionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIncidentImpactRegionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactRegionsResponse) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactRegionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIncidentImpactRegionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIncidentImpactRegionsResponse) GetBody() *ListIncidentImpactRegionsResponseBody {
	return s.Body
}

func (s *ListIncidentImpactRegionsResponse) SetHeaders(v map[string]*string) *ListIncidentImpactRegionsResponse {
	s.Headers = v
	return s
}

func (s *ListIncidentImpactRegionsResponse) SetStatusCode(v int32) *ListIncidentImpactRegionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIncidentImpactRegionsResponse) SetBody(v *ListIncidentImpactRegionsResponseBody) *ListIncidentImpactRegionsResponse {
	s.Body = v
	return s
}

func (s *ListIncidentImpactRegionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
