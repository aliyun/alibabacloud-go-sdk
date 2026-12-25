// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteStorageBundleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteStorageBundleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteStorageBundleResponse
	GetStatusCode() *int32
	SetBody(v *DeleteStorageBundleResponseBody) *DeleteStorageBundleResponse
	GetBody() *DeleteStorageBundleResponseBody
}

type DeleteStorageBundleResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteStorageBundleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteStorageBundleResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteStorageBundleResponse) GoString() string {
	return s.String()
}

func (s *DeleteStorageBundleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteStorageBundleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteStorageBundleResponse) GetBody() *DeleteStorageBundleResponseBody {
	return s.Body
}

func (s *DeleteStorageBundleResponse) SetHeaders(v map[string]*string) *DeleteStorageBundleResponse {
	s.Headers = v
	return s
}

func (s *DeleteStorageBundleResponse) SetStatusCode(v int32) *DeleteStorageBundleResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteStorageBundleResponse) SetBody(v *DeleteStorageBundleResponseBody) *DeleteStorageBundleResponse {
	s.Body = v
	return s
}

func (s *DeleteStorageBundleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
