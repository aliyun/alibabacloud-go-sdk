// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateReferenceFileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateReferenceFileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateReferenceFileResponse
	GetStatusCode() *int32
	SetBody(v *UpdateReferenceFileResponseBody) *UpdateReferenceFileResponse
	GetBody() *UpdateReferenceFileResponseBody
}

type UpdateReferenceFileResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateReferenceFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateReferenceFileResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateReferenceFileResponse) GoString() string {
	return s.String()
}

func (s *UpdateReferenceFileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateReferenceFileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateReferenceFileResponse) GetBody() *UpdateReferenceFileResponseBody {
	return s.Body
}

func (s *UpdateReferenceFileResponse) SetHeaders(v map[string]*string) *UpdateReferenceFileResponse {
	s.Headers = v
	return s
}

func (s *UpdateReferenceFileResponse) SetStatusCode(v int32) *UpdateReferenceFileResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateReferenceFileResponse) SetBody(v *UpdateReferenceFileResponseBody) *UpdateReferenceFileResponse {
	s.Body = v
	return s
}

func (s *UpdateReferenceFileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
