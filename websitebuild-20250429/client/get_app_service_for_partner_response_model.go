// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppServiceForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAppServiceForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAppServiceForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *GetAppServiceForPartnerResponseBody) *GetAppServiceForPartnerResponse
	GetBody() *GetAppServiceForPartnerResponseBody
}

type GetAppServiceForPartnerResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAppServiceForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAppServiceForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAppServiceForPartnerResponse) GoString() string {
	return s.String()
}

func (s *GetAppServiceForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAppServiceForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAppServiceForPartnerResponse) GetBody() *GetAppServiceForPartnerResponseBody {
	return s.Body
}

func (s *GetAppServiceForPartnerResponse) SetHeaders(v map[string]*string) *GetAppServiceForPartnerResponse {
	s.Headers = v
	return s
}

func (s *GetAppServiceForPartnerResponse) SetStatusCode(v int32) *GetAppServiceForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAppServiceForPartnerResponse) SetBody(v *GetAppServiceForPartnerResponseBody) *GetAppServiceForPartnerResponse {
	s.Body = v
	return s
}

func (s *GetAppServiceForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
