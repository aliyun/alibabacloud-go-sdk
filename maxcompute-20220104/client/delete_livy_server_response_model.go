// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLivyServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteLivyServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteLivyServerResponse
	GetStatusCode() *int32
	SetBody(v *DeleteLivyServerResponseBody) *DeleteLivyServerResponse
	GetBody() *DeleteLivyServerResponseBody
}

type DeleteLivyServerResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteLivyServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteLivyServerResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteLivyServerResponse) GoString() string {
	return s.String()
}

func (s *DeleteLivyServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteLivyServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteLivyServerResponse) GetBody() *DeleteLivyServerResponseBody {
	return s.Body
}

func (s *DeleteLivyServerResponse) SetHeaders(v map[string]*string) *DeleteLivyServerResponse {
	s.Headers = v
	return s
}

func (s *DeleteLivyServerResponse) SetStatusCode(v int32) *DeleteLivyServerResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteLivyServerResponse) SetBody(v *DeleteLivyServerResponseBody) *DeleteLivyServerResponse {
	s.Body = v
	return s
}

func (s *DeleteLivyServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
