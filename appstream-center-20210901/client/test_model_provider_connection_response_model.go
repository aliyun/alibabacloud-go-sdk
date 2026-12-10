// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestModelProviderConnectionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TestModelProviderConnectionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TestModelProviderConnectionResponse
	GetStatusCode() *int32
	SetBody(v *TestModelProviderConnectionResponseBody) *TestModelProviderConnectionResponse
	GetBody() *TestModelProviderConnectionResponseBody
}

type TestModelProviderConnectionResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TestModelProviderConnectionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TestModelProviderConnectionResponse) String() string {
	return dara.Prettify(s)
}

func (s TestModelProviderConnectionResponse) GoString() string {
	return s.String()
}

func (s *TestModelProviderConnectionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TestModelProviderConnectionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TestModelProviderConnectionResponse) GetBody() *TestModelProviderConnectionResponseBody {
	return s.Body
}

func (s *TestModelProviderConnectionResponse) SetHeaders(v map[string]*string) *TestModelProviderConnectionResponse {
	s.Headers = v
	return s
}

func (s *TestModelProviderConnectionResponse) SetStatusCode(v int32) *TestModelProviderConnectionResponse {
	s.StatusCode = &v
	return s
}

func (s *TestModelProviderConnectionResponse) SetBody(v *TestModelProviderConnectionResponseBody) *TestModelProviderConnectionResponse {
	s.Body = v
	return s
}

func (s *TestModelProviderConnectionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
