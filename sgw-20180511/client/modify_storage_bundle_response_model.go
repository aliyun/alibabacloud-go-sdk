// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyStorageBundleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyStorageBundleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyStorageBundleResponse
	GetStatusCode() *int32
	SetBody(v *ModifyStorageBundleResponseBody) *ModifyStorageBundleResponse
	GetBody() *ModifyStorageBundleResponseBody
}

type ModifyStorageBundleResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyStorageBundleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyStorageBundleResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyStorageBundleResponse) GoString() string {
	return s.String()
}

func (s *ModifyStorageBundleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyStorageBundleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyStorageBundleResponse) GetBody() *ModifyStorageBundleResponseBody {
	return s.Body
}

func (s *ModifyStorageBundleResponse) SetHeaders(v map[string]*string) *ModifyStorageBundleResponse {
	s.Headers = v
	return s
}

func (s *ModifyStorageBundleResponse) SetStatusCode(v int32) *ModifyStorageBundleResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyStorageBundleResponse) SetBody(v *ModifyStorageBundleResponseBody) *ModifyStorageBundleResponse {
	s.Body = v
	return s
}

func (s *ModifyStorageBundleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
