// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveFotaImageUpdateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ApproveFotaImageUpdateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ApproveFotaImageUpdateResponse
	GetStatusCode() *int32
	SetBody(v *ApproveFotaImageUpdateResponseBody) *ApproveFotaImageUpdateResponse
	GetBody() *ApproveFotaImageUpdateResponseBody
}

type ApproveFotaImageUpdateResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ApproveFotaImageUpdateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ApproveFotaImageUpdateResponse) String() string {
	return dara.Prettify(s)
}

func (s ApproveFotaImageUpdateResponse) GoString() string {
	return s.String()
}

func (s *ApproveFotaImageUpdateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ApproveFotaImageUpdateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ApproveFotaImageUpdateResponse) GetBody() *ApproveFotaImageUpdateResponseBody {
	return s.Body
}

func (s *ApproveFotaImageUpdateResponse) SetHeaders(v map[string]*string) *ApproveFotaImageUpdateResponse {
	s.Headers = v
	return s
}

func (s *ApproveFotaImageUpdateResponse) SetStatusCode(v int32) *ApproveFotaImageUpdateResponse {
	s.StatusCode = &v
	return s
}

func (s *ApproveFotaImageUpdateResponse) SetBody(v *ApproveFotaImageUpdateResponseBody) *ApproveFotaImageUpdateResponse {
	s.Body = v
	return s
}

func (s *ApproveFotaImageUpdateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
