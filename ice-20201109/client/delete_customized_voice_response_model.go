// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomizedVoiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteCustomizedVoiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteCustomizedVoiceResponse
	GetStatusCode() *int32
	SetBody(v *DeleteCustomizedVoiceResponseBody) *DeleteCustomizedVoiceResponse
	GetBody() *DeleteCustomizedVoiceResponseBody
}

type DeleteCustomizedVoiceResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteCustomizedVoiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteCustomizedVoiceResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomizedVoiceResponse) GoString() string {
	return s.String()
}

func (s *DeleteCustomizedVoiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteCustomizedVoiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteCustomizedVoiceResponse) GetBody() *DeleteCustomizedVoiceResponseBody {
	return s.Body
}

func (s *DeleteCustomizedVoiceResponse) SetHeaders(v map[string]*string) *DeleteCustomizedVoiceResponse {
	s.Headers = v
	return s
}

func (s *DeleteCustomizedVoiceResponse) SetStatusCode(v int32) *DeleteCustomizedVoiceResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteCustomizedVoiceResponse) SetBody(v *DeleteCustomizedVoiceResponseBody) *DeleteCustomizedVoiceResponse {
	s.Body = v
	return s
}

func (s *DeleteCustomizedVoiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
