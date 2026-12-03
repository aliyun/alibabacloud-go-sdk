// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSamlIdpMetadataResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSamlIdpMetadataResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSamlIdpMetadataResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSamlIdpMetadataResponseBody) *DeleteSamlIdpMetadataResponse
	GetBody() *DeleteSamlIdpMetadataResponseBody
}

type DeleteSamlIdpMetadataResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSamlIdpMetadataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSamlIdpMetadataResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSamlIdpMetadataResponse) GoString() string {
	return s.String()
}

func (s *DeleteSamlIdpMetadataResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSamlIdpMetadataResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSamlIdpMetadataResponse) GetBody() *DeleteSamlIdpMetadataResponseBody {
	return s.Body
}

func (s *DeleteSamlIdpMetadataResponse) SetHeaders(v map[string]*string) *DeleteSamlIdpMetadataResponse {
	s.Headers = v
	return s
}

func (s *DeleteSamlIdpMetadataResponse) SetStatusCode(v int32) *DeleteSamlIdpMetadataResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSamlIdpMetadataResponse) SetBody(v *DeleteSamlIdpMetadataResponseBody) *DeleteSamlIdpMetadataResponse {
	s.Body = v
	return s
}

func (s *DeleteSamlIdpMetadataResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
