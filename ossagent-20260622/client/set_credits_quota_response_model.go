// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetCreditsQuotaResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetCreditsQuotaResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetCreditsQuotaResponse
	GetStatusCode() *int32
	SetBody(v *SetCreditsQuotaResponseBody) *SetCreditsQuotaResponse
	GetBody() *SetCreditsQuotaResponseBody
}

type SetCreditsQuotaResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetCreditsQuotaResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetCreditsQuotaResponse) String() string {
	return dara.Prettify(s)
}

func (s SetCreditsQuotaResponse) GoString() string {
	return s.String()
}

func (s *SetCreditsQuotaResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetCreditsQuotaResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetCreditsQuotaResponse) GetBody() *SetCreditsQuotaResponseBody {
	return s.Body
}

func (s *SetCreditsQuotaResponse) SetHeaders(v map[string]*string) *SetCreditsQuotaResponse {
	s.Headers = v
	return s
}

func (s *SetCreditsQuotaResponse) SetStatusCode(v int32) *SetCreditsQuotaResponse {
	s.StatusCode = &v
	return s
}

func (s *SetCreditsQuotaResponse) SetBody(v *SetCreditsQuotaResponseBody) *SetCreditsQuotaResponse {
	s.Body = v
	return s
}

func (s *SetCreditsQuotaResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
