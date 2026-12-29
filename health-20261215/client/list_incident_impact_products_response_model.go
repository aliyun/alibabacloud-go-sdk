// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactProductsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIncidentImpactProductsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIncidentImpactProductsResponse
	GetStatusCode() *int32
	SetBody(v *ListIncidentImpactProductsResponseBody) *ListIncidentImpactProductsResponse
	GetBody() *ListIncidentImpactProductsResponseBody
}

type ListIncidentImpactProductsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIncidentImpactProductsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIncidentImpactProductsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactProductsResponse) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactProductsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIncidentImpactProductsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIncidentImpactProductsResponse) GetBody() *ListIncidentImpactProductsResponseBody {
	return s.Body
}

func (s *ListIncidentImpactProductsResponse) SetHeaders(v map[string]*string) *ListIncidentImpactProductsResponse {
	s.Headers = v
	return s
}

func (s *ListIncidentImpactProductsResponse) SetStatusCode(v int32) *ListIncidentImpactProductsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIncidentImpactProductsResponse) SetBody(v *ListIncidentImpactProductsResponseBody) *ListIncidentImpactProductsResponse {
	s.Body = v
	return s
}

func (s *ListIncidentImpactProductsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
