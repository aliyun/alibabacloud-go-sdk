// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetP2PTokenResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetP2PTokenResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetP2PTokenResponse
	GetStatusCode() *int32
	SetBody(v *GetP2PTokenResponseBody) *GetP2PTokenResponse
	GetBody() *GetP2PTokenResponseBody
}

type GetP2PTokenResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetP2PTokenResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetP2PTokenResponse) String() string {
	return dara.Prettify(s)
}

func (s GetP2PTokenResponse) GoString() string {
	return s.String()
}

func (s *GetP2PTokenResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetP2PTokenResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetP2PTokenResponse) GetBody() *GetP2PTokenResponseBody {
	return s.Body
}

func (s *GetP2PTokenResponse) SetHeaders(v map[string]*string) *GetP2PTokenResponse {
	s.Headers = v
	return s
}

func (s *GetP2PTokenResponse) SetStatusCode(v int32) *GetP2PTokenResponse {
	s.StatusCode = &v
	return s
}

func (s *GetP2PTokenResponse) SetBody(v *GetP2PTokenResponseBody) *GetP2PTokenResponse {
	s.Body = v
	return s
}

func (s *GetP2PTokenResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
