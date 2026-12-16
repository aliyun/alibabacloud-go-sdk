// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddOrUpdateAutoFixConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddOrUpdateAutoFixConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddOrUpdateAutoFixConfigResponse
	GetStatusCode() *int32
	SetBody(v *AddOrUpdateAutoFixConfigResponseBody) *AddOrUpdateAutoFixConfigResponse
	GetBody() *AddOrUpdateAutoFixConfigResponseBody
}

type AddOrUpdateAutoFixConfigResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddOrUpdateAutoFixConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddOrUpdateAutoFixConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s AddOrUpdateAutoFixConfigResponse) GoString() string {
	return s.String()
}

func (s *AddOrUpdateAutoFixConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddOrUpdateAutoFixConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddOrUpdateAutoFixConfigResponse) GetBody() *AddOrUpdateAutoFixConfigResponseBody {
	return s.Body
}

func (s *AddOrUpdateAutoFixConfigResponse) SetHeaders(v map[string]*string) *AddOrUpdateAutoFixConfigResponse {
	s.Headers = v
	return s
}

func (s *AddOrUpdateAutoFixConfigResponse) SetStatusCode(v int32) *AddOrUpdateAutoFixConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigResponse) SetBody(v *AddOrUpdateAutoFixConfigResponseBody) *AddOrUpdateAutoFixConfigResponse {
	s.Body = v
	return s
}

func (s *AddOrUpdateAutoFixConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
