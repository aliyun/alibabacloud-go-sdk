// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRemoteConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRemoteConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRemoteConfigResponse
	GetStatusCode() *int32
	SetBody(v *GetRemoteConfigResponseBody) *GetRemoteConfigResponse
	GetBody() *GetRemoteConfigResponseBody
}

type GetRemoteConfigResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRemoteConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRemoteConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRemoteConfigResponse) GoString() string {
	return s.String()
}

func (s *GetRemoteConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRemoteConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRemoteConfigResponse) GetBody() *GetRemoteConfigResponseBody {
	return s.Body
}

func (s *GetRemoteConfigResponse) SetHeaders(v map[string]*string) *GetRemoteConfigResponse {
	s.Headers = v
	return s
}

func (s *GetRemoteConfigResponse) SetStatusCode(v int32) *GetRemoteConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRemoteConfigResponse) SetBody(v *GetRemoteConfigResponseBody) *GetRemoteConfigResponse {
	s.Body = v
	return s
}

func (s *GetRemoteConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
