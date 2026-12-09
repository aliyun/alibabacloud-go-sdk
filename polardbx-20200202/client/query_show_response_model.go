// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryShowResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryShowResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryShowResponse
	GetStatusCode() *int32
	SetBody(v *QueryShowResponseBody) *QueryShowResponse
	GetBody() *QueryShowResponseBody
}

type QueryShowResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryShowResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryShowResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryShowResponse) GoString() string {
	return s.String()
}

func (s *QueryShowResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryShowResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryShowResponse) GetBody() *QueryShowResponseBody {
	return s.Body
}

func (s *QueryShowResponse) SetHeaders(v map[string]*string) *QueryShowResponse {
	s.Headers = v
	return s
}

func (s *QueryShowResponse) SetStatusCode(v int32) *QueryShowResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryShowResponse) SetBody(v *QueryShowResponseBody) *QueryShowResponse {
	s.Body = v
	return s
}

func (s *QueryShowResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
