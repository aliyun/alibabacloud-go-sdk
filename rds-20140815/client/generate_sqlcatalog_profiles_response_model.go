// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateSQLCatalogProfilesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GenerateSQLCatalogProfilesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GenerateSQLCatalogProfilesResponse
	GetStatusCode() *int32
	SetBody(v *GenerateSQLCatalogProfilesResponseBody) *GenerateSQLCatalogProfilesResponse
	GetBody() *GenerateSQLCatalogProfilesResponseBody
}

type GenerateSQLCatalogProfilesResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GenerateSQLCatalogProfilesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GenerateSQLCatalogProfilesResponse) String() string {
	return dara.Prettify(s)
}

func (s GenerateSQLCatalogProfilesResponse) GoString() string {
	return s.String()
}

func (s *GenerateSQLCatalogProfilesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GenerateSQLCatalogProfilesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GenerateSQLCatalogProfilesResponse) GetBody() *GenerateSQLCatalogProfilesResponseBody {
	return s.Body
}

func (s *GenerateSQLCatalogProfilesResponse) SetHeaders(v map[string]*string) *GenerateSQLCatalogProfilesResponse {
	s.Headers = v
	return s
}

func (s *GenerateSQLCatalogProfilesResponse) SetStatusCode(v int32) *GenerateSQLCatalogProfilesResponse {
	s.StatusCode = &v
	return s
}

func (s *GenerateSQLCatalogProfilesResponse) SetBody(v *GenerateSQLCatalogProfilesResponseBody) *GenerateSQLCatalogProfilesResponse {
	s.Body = v
	return s
}

func (s *GenerateSQLCatalogProfilesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
