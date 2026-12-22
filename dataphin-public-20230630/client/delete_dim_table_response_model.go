// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDimTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDimTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDimTableResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDimTableResponseBody) *DeleteDimTableResponse
	GetBody() *DeleteDimTableResponseBody
}

type DeleteDimTableResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDimTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDimTableResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDimTableResponse) GoString() string {
	return s.String()
}

func (s *DeleteDimTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDimTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDimTableResponse) GetBody() *DeleteDimTableResponseBody {
	return s.Body
}

func (s *DeleteDimTableResponse) SetHeaders(v map[string]*string) *DeleteDimTableResponse {
	s.Headers = v
	return s
}

func (s *DeleteDimTableResponse) SetStatusCode(v int32) *DeleteDimTableResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDimTableResponse) SetBody(v *DeleteDimTableResponseBody) *DeleteDimTableResponse {
	s.Body = v
	return s
}

func (s *DeleteDimTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
