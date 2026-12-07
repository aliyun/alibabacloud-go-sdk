// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAdOfficeSitesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAdOfficeSitesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAdOfficeSitesResponse
	GetStatusCode() *int32
	SetBody(v *ListAdOfficeSitesResponseBody) *ListAdOfficeSitesResponse
	GetBody() *ListAdOfficeSitesResponseBody
}

type ListAdOfficeSitesResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAdOfficeSitesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAdOfficeSitesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAdOfficeSitesResponse) GoString() string {
	return s.String()
}

func (s *ListAdOfficeSitesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAdOfficeSitesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAdOfficeSitesResponse) GetBody() *ListAdOfficeSitesResponseBody {
	return s.Body
}

func (s *ListAdOfficeSitesResponse) SetHeaders(v map[string]*string) *ListAdOfficeSitesResponse {
	s.Headers = v
	return s
}

func (s *ListAdOfficeSitesResponse) SetStatusCode(v int32) *ListAdOfficeSitesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAdOfficeSitesResponse) SetBody(v *ListAdOfficeSitesResponseBody) *ListAdOfficeSitesResponse {
	s.Body = v
	return s
}

func (s *ListAdOfficeSitesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
