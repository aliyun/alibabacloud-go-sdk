// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFactTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteFactTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteFactTableResponse
	GetStatusCode() *int32
	SetBody(v *DeleteFactTableResponseBody) *DeleteFactTableResponse
	GetBody() *DeleteFactTableResponseBody
}

type DeleteFactTableResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteFactTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteFactTableResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteFactTableResponse) GoString() string {
	return s.String()
}

func (s *DeleteFactTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteFactTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteFactTableResponse) GetBody() *DeleteFactTableResponseBody {
	return s.Body
}

func (s *DeleteFactTableResponse) SetHeaders(v map[string]*string) *DeleteFactTableResponse {
	s.Headers = v
	return s
}

func (s *DeleteFactTableResponse) SetStatusCode(v int32) *DeleteFactTableResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteFactTableResponse) SetBody(v *DeleteFactTableResponseBody) *DeleteFactTableResponse {
	s.Body = v
	return s
}

func (s *DeleteFactTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
