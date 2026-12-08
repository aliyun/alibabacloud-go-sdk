// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCreditsQuotaResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCreditsQuotaResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCreditsQuotaResponse
	GetStatusCode() *int32
	SetBody(v *GetCreditsQuotaResponseBody) *GetCreditsQuotaResponse
	GetBody() *GetCreditsQuotaResponseBody
}

type GetCreditsQuotaResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCreditsQuotaResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCreditsQuotaResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCreditsQuotaResponse) GoString() string {
	return s.String()
}

func (s *GetCreditsQuotaResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCreditsQuotaResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCreditsQuotaResponse) GetBody() *GetCreditsQuotaResponseBody {
	return s.Body
}

func (s *GetCreditsQuotaResponse) SetHeaders(v map[string]*string) *GetCreditsQuotaResponse {
	s.Headers = v
	return s
}

func (s *GetCreditsQuotaResponse) SetStatusCode(v int32) *GetCreditsQuotaResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCreditsQuotaResponse) SetBody(v *GetCreditsQuotaResponseBody) *GetCreditsQuotaResponse {
	s.Body = v
	return s
}

func (s *GetCreditsQuotaResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
