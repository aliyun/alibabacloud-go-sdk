// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddAppLoginMethodResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddAppLoginMethodResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddAppLoginMethodResponse
	GetStatusCode() *int32
	SetBody(v *AddAppLoginMethodResponseBody) *AddAppLoginMethodResponse
	GetBody() *AddAppLoginMethodResponseBody
}

type AddAppLoginMethodResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddAppLoginMethodResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddAppLoginMethodResponse) String() string {
	return dara.Prettify(s)
}

func (s AddAppLoginMethodResponse) GoString() string {
	return s.String()
}

func (s *AddAppLoginMethodResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddAppLoginMethodResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddAppLoginMethodResponse) GetBody() *AddAppLoginMethodResponseBody {
	return s.Body
}

func (s *AddAppLoginMethodResponse) SetHeaders(v map[string]*string) *AddAppLoginMethodResponse {
	s.Headers = v
	return s
}

func (s *AddAppLoginMethodResponse) SetStatusCode(v int32) *AddAppLoginMethodResponse {
	s.StatusCode = &v
	return s
}

func (s *AddAppLoginMethodResponse) SetBody(v *AddAppLoginMethodResponseBody) *AddAppLoginMethodResponse {
	s.Body = v
	return s
}

func (s *AddAppLoginMethodResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
