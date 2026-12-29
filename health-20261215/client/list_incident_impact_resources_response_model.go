// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactResourcesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIncidentImpactResourcesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIncidentImpactResourcesResponse
	GetStatusCode() *int32
	SetBody(v *ListIncidentImpactResourcesResponseBody) *ListIncidentImpactResourcesResponse
	GetBody() *ListIncidentImpactResourcesResponseBody
}

type ListIncidentImpactResourcesResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIncidentImpactResourcesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIncidentImpactResourcesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponse) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIncidentImpactResourcesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIncidentImpactResourcesResponse) GetBody() *ListIncidentImpactResourcesResponseBody {
	return s.Body
}

func (s *ListIncidentImpactResourcesResponse) SetHeaders(v map[string]*string) *ListIncidentImpactResourcesResponse {
	s.Headers = v
	return s
}

func (s *ListIncidentImpactResourcesResponse) SetStatusCode(v int32) *ListIncidentImpactResourcesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIncidentImpactResourcesResponse) SetBody(v *ListIncidentImpactResourcesResponseBody) *ListIncidentImpactResourcesResponse {
	s.Body = v
	return s
}

func (s *ListIncidentImpactResourcesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
