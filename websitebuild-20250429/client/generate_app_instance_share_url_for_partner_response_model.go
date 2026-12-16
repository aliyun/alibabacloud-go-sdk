// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateAppInstanceShareUrlForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GenerateAppInstanceShareUrlForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GenerateAppInstanceShareUrlForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *GenerateAppInstanceShareUrlForPartnerResponseBody) *GenerateAppInstanceShareUrlForPartnerResponse
	GetBody() *GenerateAppInstanceShareUrlForPartnerResponseBody
}

type GenerateAppInstanceShareUrlForPartnerResponse struct {
	Headers    map[string]*string                                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GenerateAppInstanceShareUrlForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GenerateAppInstanceShareUrlForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s GenerateAppInstanceShareUrlForPartnerResponse) GoString() string {
	return s.String()
}

func (s *GenerateAppInstanceShareUrlForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GenerateAppInstanceShareUrlForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GenerateAppInstanceShareUrlForPartnerResponse) GetBody() *GenerateAppInstanceShareUrlForPartnerResponseBody {
	return s.Body
}

func (s *GenerateAppInstanceShareUrlForPartnerResponse) SetHeaders(v map[string]*string) *GenerateAppInstanceShareUrlForPartnerResponse {
	s.Headers = v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponse) SetStatusCode(v int32) *GenerateAppInstanceShareUrlForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponse) SetBody(v *GenerateAppInstanceShareUrlForPartnerResponseBody) *GenerateAppInstanceShareUrlForPartnerResponse {
	s.Body = v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
