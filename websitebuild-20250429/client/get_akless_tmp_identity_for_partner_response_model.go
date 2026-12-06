// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAklessTmpIdentityForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAklessTmpIdentityForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAklessTmpIdentityForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *GetAklessTmpIdentityForPartnerResponseBody) *GetAklessTmpIdentityForPartnerResponse
	GetBody() *GetAklessTmpIdentityForPartnerResponseBody
}

type GetAklessTmpIdentityForPartnerResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAklessTmpIdentityForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAklessTmpIdentityForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAklessTmpIdentityForPartnerResponse) GoString() string {
	return s.String()
}

func (s *GetAklessTmpIdentityForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAklessTmpIdentityForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAklessTmpIdentityForPartnerResponse) GetBody() *GetAklessTmpIdentityForPartnerResponseBody {
	return s.Body
}

func (s *GetAklessTmpIdentityForPartnerResponse) SetHeaders(v map[string]*string) *GetAklessTmpIdentityForPartnerResponse {
	s.Headers = v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponse) SetStatusCode(v int32) *GetAklessTmpIdentityForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponse) SetBody(v *GetAklessTmpIdentityForPartnerResponseBody) *GetAklessTmpIdentityForPartnerResponse {
	s.Body = v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
