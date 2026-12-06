// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartAppInstanceLoginForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StartAppInstanceLoginForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StartAppInstanceLoginForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *StartAppInstanceLoginForPartnerResponseBody) *StartAppInstanceLoginForPartnerResponse
	GetBody() *StartAppInstanceLoginForPartnerResponseBody
}

type StartAppInstanceLoginForPartnerResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StartAppInstanceLoginForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StartAppInstanceLoginForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s StartAppInstanceLoginForPartnerResponse) GoString() string {
	return s.String()
}

func (s *StartAppInstanceLoginForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StartAppInstanceLoginForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StartAppInstanceLoginForPartnerResponse) GetBody() *StartAppInstanceLoginForPartnerResponseBody {
	return s.Body
}

func (s *StartAppInstanceLoginForPartnerResponse) SetHeaders(v map[string]*string) *StartAppInstanceLoginForPartnerResponse {
	s.Headers = v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponse) SetStatusCode(v int32) *StartAppInstanceLoginForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponse) SetBody(v *StartAppInstanceLoginForPartnerResponseBody) *StartAppInstanceLoginForPartnerResponse {
	s.Body = v
	return s
}

func (s *StartAppInstanceLoginForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
