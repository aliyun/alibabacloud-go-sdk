// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteReferenceFileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteReferenceFileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteReferenceFileResponse
	GetStatusCode() *int32
	SetBody(v *DeleteReferenceFileResponseBody) *DeleteReferenceFileResponse
	GetBody() *DeleteReferenceFileResponseBody
}

type DeleteReferenceFileResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteReferenceFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteReferenceFileResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteReferenceFileResponse) GoString() string {
	return s.String()
}

func (s *DeleteReferenceFileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteReferenceFileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteReferenceFileResponse) GetBody() *DeleteReferenceFileResponseBody {
	return s.Body
}

func (s *DeleteReferenceFileResponse) SetHeaders(v map[string]*string) *DeleteReferenceFileResponse {
	s.Headers = v
	return s
}

func (s *DeleteReferenceFileResponse) SetStatusCode(v int32) *DeleteReferenceFileResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteReferenceFileResponse) SetBody(v *DeleteReferenceFileResponseBody) *DeleteReferenceFileResponse {
	s.Body = v
	return s
}

func (s *DeleteReferenceFileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
