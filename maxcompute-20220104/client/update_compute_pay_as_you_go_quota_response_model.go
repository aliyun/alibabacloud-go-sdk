// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateComputePayAsYouGoQuotaResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateComputePayAsYouGoQuotaResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateComputePayAsYouGoQuotaResponse
	GetStatusCode() *int32
	SetBody(v *UpdateComputePayAsYouGoQuotaResponseBody) *UpdateComputePayAsYouGoQuotaResponse
	GetBody() *UpdateComputePayAsYouGoQuotaResponseBody
}

type UpdateComputePayAsYouGoQuotaResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateComputePayAsYouGoQuotaResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateComputePayAsYouGoQuotaResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputePayAsYouGoQuotaResponse) GoString() string {
	return s.String()
}

func (s *UpdateComputePayAsYouGoQuotaResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateComputePayAsYouGoQuotaResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateComputePayAsYouGoQuotaResponse) GetBody() *UpdateComputePayAsYouGoQuotaResponseBody {
	return s.Body
}

func (s *UpdateComputePayAsYouGoQuotaResponse) SetHeaders(v map[string]*string) *UpdateComputePayAsYouGoQuotaResponse {
	s.Headers = v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponse) SetStatusCode(v int32) *UpdateComputePayAsYouGoQuotaResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponse) SetBody(v *UpdateComputePayAsYouGoQuotaResponseBody) *UpdateComputePayAsYouGoQuotaResponse {
	s.Body = v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
