// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelConcurrencyLimitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetModelConcurrencyLimitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetModelConcurrencyLimitResponse
	GetStatusCode() *int32
	SetBody(v *GetModelConcurrencyLimitResponseBody) *GetModelConcurrencyLimitResponse
	GetBody() *GetModelConcurrencyLimitResponseBody
}

type GetModelConcurrencyLimitResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetModelConcurrencyLimitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetModelConcurrencyLimitResponse) String() string {
	return dara.Prettify(s)
}

func (s GetModelConcurrencyLimitResponse) GoString() string {
	return s.String()
}

func (s *GetModelConcurrencyLimitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetModelConcurrencyLimitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetModelConcurrencyLimitResponse) GetBody() *GetModelConcurrencyLimitResponseBody {
	return s.Body
}

func (s *GetModelConcurrencyLimitResponse) SetHeaders(v map[string]*string) *GetModelConcurrencyLimitResponse {
	s.Headers = v
	return s
}

func (s *GetModelConcurrencyLimitResponse) SetStatusCode(v int32) *GetModelConcurrencyLimitResponse {
	s.StatusCode = &v
	return s
}

func (s *GetModelConcurrencyLimitResponse) SetBody(v *GetModelConcurrencyLimitResponseBody) *GetModelConcurrencyLimitResponse {
	s.Body = v
	return s
}

func (s *GetModelConcurrencyLimitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
