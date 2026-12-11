// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateUploadInstanceTrusteeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateUploadInstanceTrusteeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateUploadInstanceTrusteeResponse
	GetStatusCode() *int32
	SetBody(v *UpdateUploadInstanceTrusteeResponseBody) *UpdateUploadInstanceTrusteeResponse
	GetBody() *UpdateUploadInstanceTrusteeResponseBody
}

type UpdateUploadInstanceTrusteeResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateUploadInstanceTrusteeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateUploadInstanceTrusteeResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateUploadInstanceTrusteeResponse) GoString() string {
	return s.String()
}

func (s *UpdateUploadInstanceTrusteeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateUploadInstanceTrusteeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateUploadInstanceTrusteeResponse) GetBody() *UpdateUploadInstanceTrusteeResponseBody {
	return s.Body
}

func (s *UpdateUploadInstanceTrusteeResponse) SetHeaders(v map[string]*string) *UpdateUploadInstanceTrusteeResponse {
	s.Headers = v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponse) SetStatusCode(v int32) *UpdateUploadInstanceTrusteeResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponse) SetBody(v *UpdateUploadInstanceTrusteeResponseBody) *UpdateUploadInstanceTrusteeResponse {
	s.Body = v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
