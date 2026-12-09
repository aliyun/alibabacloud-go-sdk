// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGymResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGymResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGymResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGymResponseBody) *DeleteGymResponse
	GetBody() *DeleteGymResponseBody
}

type DeleteGymResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGymResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGymResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGymResponse) GoString() string {
	return s.String()
}

func (s *DeleteGymResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGymResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGymResponse) GetBody() *DeleteGymResponseBody {
	return s.Body
}

func (s *DeleteGymResponse) SetHeaders(v map[string]*string) *DeleteGymResponse {
	s.Headers = v
	return s
}

func (s *DeleteGymResponse) SetStatusCode(v int32) *DeleteGymResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGymResponse) SetBody(v *DeleteGymResponseBody) *DeleteGymResponse {
	s.Body = v
	return s
}

func (s *DeleteGymResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
