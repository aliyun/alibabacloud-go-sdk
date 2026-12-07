// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSamlIdpMetadataResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSamlIdpMetadataResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSamlIdpMetadataResponse
	GetStatusCode() *int32
	SetBody(v *GetSamlIdpMetadataResponseBody) *GetSamlIdpMetadataResponse
	GetBody() *GetSamlIdpMetadataResponseBody
}

type GetSamlIdpMetadataResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSamlIdpMetadataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSamlIdpMetadataResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSamlIdpMetadataResponse) GoString() string {
	return s.String()
}

func (s *GetSamlIdpMetadataResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSamlIdpMetadataResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSamlIdpMetadataResponse) GetBody() *GetSamlIdpMetadataResponseBody {
	return s.Body
}

func (s *GetSamlIdpMetadataResponse) SetHeaders(v map[string]*string) *GetSamlIdpMetadataResponse {
	s.Headers = v
	return s
}

func (s *GetSamlIdpMetadataResponse) SetStatusCode(v int32) *GetSamlIdpMetadataResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSamlIdpMetadataResponse) SetBody(v *GetSamlIdpMetadataResponseBody) *GetSamlIdpMetadataResponse {
	s.Body = v
	return s
}

func (s *GetSamlIdpMetadataResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
