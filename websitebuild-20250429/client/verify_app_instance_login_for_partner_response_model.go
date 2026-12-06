// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyAppInstanceLoginForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *VerifyAppInstanceLoginForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *VerifyAppInstanceLoginForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *VerifyAppInstanceLoginForPartnerResponseBody) *VerifyAppInstanceLoginForPartnerResponse
	GetBody() *VerifyAppInstanceLoginForPartnerResponseBody
}

type VerifyAppInstanceLoginForPartnerResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *VerifyAppInstanceLoginForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s VerifyAppInstanceLoginForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s VerifyAppInstanceLoginForPartnerResponse) GoString() string {
	return s.String()
}

func (s *VerifyAppInstanceLoginForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *VerifyAppInstanceLoginForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *VerifyAppInstanceLoginForPartnerResponse) GetBody() *VerifyAppInstanceLoginForPartnerResponseBody {
	return s.Body
}

func (s *VerifyAppInstanceLoginForPartnerResponse) SetHeaders(v map[string]*string) *VerifyAppInstanceLoginForPartnerResponse {
	s.Headers = v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponse) SetStatusCode(v int32) *VerifyAppInstanceLoginForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponse) SetBody(v *VerifyAppInstanceLoginForPartnerResponseBody) *VerifyAppInstanceLoginForPartnerResponse {
	s.Body = v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
