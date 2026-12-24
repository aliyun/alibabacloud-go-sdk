// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGlobalConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetGlobalConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetGlobalConfigResponse
	GetStatusCode() *int32
	SetBody(v *GetGlobalConfigResponseBody) *GetGlobalConfigResponse
	GetBody() *GetGlobalConfigResponseBody
}

type GetGlobalConfigResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetGlobalConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetGlobalConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s GetGlobalConfigResponse) GoString() string {
	return s.String()
}

func (s *GetGlobalConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetGlobalConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetGlobalConfigResponse) GetBody() *GetGlobalConfigResponseBody {
	return s.Body
}

func (s *GetGlobalConfigResponse) SetHeaders(v map[string]*string) *GetGlobalConfigResponse {
	s.Headers = v
	return s
}

func (s *GetGlobalConfigResponse) SetStatusCode(v int32) *GetGlobalConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *GetGlobalConfigResponse) SetBody(v *GetGlobalConfigResponseBody) *GetGlobalConfigResponse {
	s.Body = v
	return s
}

func (s *GetGlobalConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
