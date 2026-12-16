// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateReferenceFileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateReferenceFileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateReferenceFileResponse
	GetStatusCode() *int32
	SetBody(v *CreateReferenceFileResponseBody) *CreateReferenceFileResponse
	GetBody() *CreateReferenceFileResponseBody
}

type CreateReferenceFileResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateReferenceFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateReferenceFileResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateReferenceFileResponse) GoString() string {
	return s.String()
}

func (s *CreateReferenceFileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateReferenceFileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateReferenceFileResponse) GetBody() *CreateReferenceFileResponseBody {
	return s.Body
}

func (s *CreateReferenceFileResponse) SetHeaders(v map[string]*string) *CreateReferenceFileResponse {
	s.Headers = v
	return s
}

func (s *CreateReferenceFileResponse) SetStatusCode(v int32) *CreateReferenceFileResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateReferenceFileResponse) SetBody(v *CreateReferenceFileResponseBody) *CreateReferenceFileResponse {
	s.Body = v
	return s
}

func (s *CreateReferenceFileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
