// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySQLCatalogProfileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifySQLCatalogProfileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifySQLCatalogProfileResponse
	GetStatusCode() *int32
	SetBody(v *ModifySQLCatalogProfileResponseBody) *ModifySQLCatalogProfileResponse
	GetBody() *ModifySQLCatalogProfileResponseBody
}

type ModifySQLCatalogProfileResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifySQLCatalogProfileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifySQLCatalogProfileResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifySQLCatalogProfileResponse) GoString() string {
	return s.String()
}

func (s *ModifySQLCatalogProfileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifySQLCatalogProfileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifySQLCatalogProfileResponse) GetBody() *ModifySQLCatalogProfileResponseBody {
	return s.Body
}

func (s *ModifySQLCatalogProfileResponse) SetHeaders(v map[string]*string) *ModifySQLCatalogProfileResponse {
	s.Headers = v
	return s
}

func (s *ModifySQLCatalogProfileResponse) SetStatusCode(v int32) *ModifySQLCatalogProfileResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifySQLCatalogProfileResponse) SetBody(v *ModifySQLCatalogProfileResponseBody) *ModifySQLCatalogProfileResponse {
	s.Body = v
	return s
}

func (s *ModifySQLCatalogProfileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
