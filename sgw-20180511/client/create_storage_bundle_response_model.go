// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateStorageBundleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateStorageBundleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateStorageBundleResponse
	GetStatusCode() *int32
	SetBody(v *CreateStorageBundleResponseBody) *CreateStorageBundleResponse
	GetBody() *CreateStorageBundleResponseBody
}

type CreateStorageBundleResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateStorageBundleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateStorageBundleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateStorageBundleResponse) GoString() string {
	return s.String()
}

func (s *CreateStorageBundleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateStorageBundleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateStorageBundleResponse) GetBody() *CreateStorageBundleResponseBody {
	return s.Body
}

func (s *CreateStorageBundleResponse) SetHeaders(v map[string]*string) *CreateStorageBundleResponse {
	s.Headers = v
	return s
}

func (s *CreateStorageBundleResponse) SetStatusCode(v int32) *CreateStorageBundleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateStorageBundleResponse) SetBody(v *CreateStorageBundleResponseBody) *CreateStorageBundleResponse {
	s.Body = v
	return s
}

func (s *CreateStorageBundleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
