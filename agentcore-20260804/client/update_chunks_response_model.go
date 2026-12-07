// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateChunksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateChunksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateChunksResponse
	GetStatusCode() *int32
	SetBody(v *UpdateChunksResponseBody) *UpdateChunksResponse
	GetBody() *UpdateChunksResponseBody
}

type UpdateChunksResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateChunksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateChunksResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksResponse) GoString() string {
	return s.String()
}

func (s *UpdateChunksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateChunksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateChunksResponse) GetBody() *UpdateChunksResponseBody {
	return s.Body
}

func (s *UpdateChunksResponse) SetHeaders(v map[string]*string) *UpdateChunksResponse {
	s.Headers = v
	return s
}

func (s *UpdateChunksResponse) SetStatusCode(v int32) *UpdateChunksResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateChunksResponse) SetBody(v *UpdateChunksResponseBody) *UpdateChunksResponse {
	s.Body = v
	return s
}

func (s *UpdateChunksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
