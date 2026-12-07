// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOrCreateAgwBindTokenResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetOrCreateAgwBindTokenResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetOrCreateAgwBindTokenResponse
	GetStatusCode() *int32
	SetBody(v *GetOrCreateAgwBindTokenResponseBody) *GetOrCreateAgwBindTokenResponse
	GetBody() *GetOrCreateAgwBindTokenResponseBody
}

type GetOrCreateAgwBindTokenResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetOrCreateAgwBindTokenResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetOrCreateAgwBindTokenResponse) String() string {
	return dara.Prettify(s)
}

func (s GetOrCreateAgwBindTokenResponse) GoString() string {
	return s.String()
}

func (s *GetOrCreateAgwBindTokenResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetOrCreateAgwBindTokenResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetOrCreateAgwBindTokenResponse) GetBody() *GetOrCreateAgwBindTokenResponseBody {
	return s.Body
}

func (s *GetOrCreateAgwBindTokenResponse) SetHeaders(v map[string]*string) *GetOrCreateAgwBindTokenResponse {
	s.Headers = v
	return s
}

func (s *GetOrCreateAgwBindTokenResponse) SetStatusCode(v int32) *GetOrCreateAgwBindTokenResponse {
	s.StatusCode = &v
	return s
}

func (s *GetOrCreateAgwBindTokenResponse) SetBody(v *GetOrCreateAgwBindTokenResponseBody) *GetOrCreateAgwBindTokenResponse {
	s.Body = v
	return s
}

func (s *GetOrCreateAgwBindTokenResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
