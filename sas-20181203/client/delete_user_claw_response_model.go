// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserClawResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteUserClawResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteUserClawResponse
	GetStatusCode() *int32
	SetBody(v *DeleteUserClawResponseBody) *DeleteUserClawResponse
	GetBody() *DeleteUserClawResponseBody
}

type DeleteUserClawResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteUserClawResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteUserClawResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserClawResponse) GoString() string {
	return s.String()
}

func (s *DeleteUserClawResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteUserClawResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteUserClawResponse) GetBody() *DeleteUserClawResponseBody {
	return s.Body
}

func (s *DeleteUserClawResponse) SetHeaders(v map[string]*string) *DeleteUserClawResponse {
	s.Headers = v
	return s
}

func (s *DeleteUserClawResponse) SetStatusCode(v int32) *DeleteUserClawResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteUserClawResponse) SetBody(v *DeleteUserClawResponseBody) *DeleteUserClawResponse {
	s.Body = v
	return s
}

func (s *DeleteUserClawResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
