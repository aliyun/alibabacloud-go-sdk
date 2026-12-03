// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantPasswordStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTenantPasswordStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTenantPasswordStrategyResponse
	GetStatusCode() *int32
	SetBody(v *GetTenantPasswordStrategyResponseBody) *GetTenantPasswordStrategyResponse
	GetBody() *GetTenantPasswordStrategyResponseBody
}

type GetTenantPasswordStrategyResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTenantPasswordStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTenantPasswordStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTenantPasswordStrategyResponse) GoString() string {
	return s.String()
}

func (s *GetTenantPasswordStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTenantPasswordStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTenantPasswordStrategyResponse) GetBody() *GetTenantPasswordStrategyResponseBody {
	return s.Body
}

func (s *GetTenantPasswordStrategyResponse) SetHeaders(v map[string]*string) *GetTenantPasswordStrategyResponse {
	s.Headers = v
	return s
}

func (s *GetTenantPasswordStrategyResponse) SetStatusCode(v int32) *GetTenantPasswordStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTenantPasswordStrategyResponse) SetBody(v *GetTenantPasswordStrategyResponseBody) *GetTenantPasswordStrategyResponse {
	s.Body = v
	return s
}

func (s *GetTenantPasswordStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
