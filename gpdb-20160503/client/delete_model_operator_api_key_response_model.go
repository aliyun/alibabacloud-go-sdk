// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteModelOperatorApiKeyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteModelOperatorApiKeyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteModelOperatorApiKeyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteModelOperatorApiKeyResponseBody) *DeleteModelOperatorApiKeyResponse
	GetBody() *DeleteModelOperatorApiKeyResponseBody
}

type DeleteModelOperatorApiKeyResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteModelOperatorApiKeyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteModelOperatorApiKeyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteModelOperatorApiKeyResponse) GoString() string {
	return s.String()
}

func (s *DeleteModelOperatorApiKeyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteModelOperatorApiKeyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteModelOperatorApiKeyResponse) GetBody() *DeleteModelOperatorApiKeyResponseBody {
	return s.Body
}

func (s *DeleteModelOperatorApiKeyResponse) SetHeaders(v map[string]*string) *DeleteModelOperatorApiKeyResponse {
	s.Headers = v
	return s
}

func (s *DeleteModelOperatorApiKeyResponse) SetStatusCode(v int32) *DeleteModelOperatorApiKeyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteModelOperatorApiKeyResponse) SetBody(v *DeleteModelOperatorApiKeyResponseBody) *DeleteModelOperatorApiKeyResponse {
	s.Body = v
	return s
}

func (s *DeleteModelOperatorApiKeyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
