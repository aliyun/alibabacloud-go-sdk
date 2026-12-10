// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddProviderTemplateToModelTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddProviderTemplateToModelTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddProviderTemplateToModelTemplateResponse
	GetStatusCode() *int32
	SetBody(v *AddProviderTemplateToModelTemplateResponseBody) *AddProviderTemplateToModelTemplateResponse
	GetBody() *AddProviderTemplateToModelTemplateResponseBody
}

type AddProviderTemplateToModelTemplateResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddProviderTemplateToModelTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddProviderTemplateToModelTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s AddProviderTemplateToModelTemplateResponse) GoString() string {
	return s.String()
}

func (s *AddProviderTemplateToModelTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddProviderTemplateToModelTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddProviderTemplateToModelTemplateResponse) GetBody() *AddProviderTemplateToModelTemplateResponseBody {
	return s.Body
}

func (s *AddProviderTemplateToModelTemplateResponse) SetHeaders(v map[string]*string) *AddProviderTemplateToModelTemplateResponse {
	s.Headers = v
	return s
}

func (s *AddProviderTemplateToModelTemplateResponse) SetStatusCode(v int32) *AddProviderTemplateToModelTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *AddProviderTemplateToModelTemplateResponse) SetBody(v *AddProviderTemplateToModelTemplateResponseBody) *AddProviderTemplateToModelTemplateResponse {
	s.Body = v
	return s
}

func (s *AddProviderTemplateToModelTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
