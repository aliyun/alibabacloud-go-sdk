// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCheckConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteCheckConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteCheckConfigResponse
	GetStatusCode() *int32
	SetBody(v *DeleteCheckConfigResponseBody) *DeleteCheckConfigResponse
	GetBody() *DeleteCheckConfigResponseBody
}

type DeleteCheckConfigResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteCheckConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteCheckConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteCheckConfigResponse) GoString() string {
	return s.String()
}

func (s *DeleteCheckConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteCheckConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteCheckConfigResponse) GetBody() *DeleteCheckConfigResponseBody {
	return s.Body
}

func (s *DeleteCheckConfigResponse) SetHeaders(v map[string]*string) *DeleteCheckConfigResponse {
	s.Headers = v
	return s
}

func (s *DeleteCheckConfigResponse) SetStatusCode(v int32) *DeleteCheckConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteCheckConfigResponse) SetBody(v *DeleteCheckConfigResponseBody) *DeleteCheckConfigResponse {
	s.Body = v
	return s
}

func (s *DeleteCheckConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
