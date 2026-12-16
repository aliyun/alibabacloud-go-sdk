// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReferenceFileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetReferenceFileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetReferenceFileResponse
	GetStatusCode() *int32
	SetBody(v *GetReferenceFileResponseBody) *GetReferenceFileResponse
	GetBody() *GetReferenceFileResponseBody
}

type GetReferenceFileResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetReferenceFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetReferenceFileResponse) String() string {
	return dara.Prettify(s)
}

func (s GetReferenceFileResponse) GoString() string {
	return s.String()
}

func (s *GetReferenceFileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetReferenceFileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetReferenceFileResponse) GetBody() *GetReferenceFileResponseBody {
	return s.Body
}

func (s *GetReferenceFileResponse) SetHeaders(v map[string]*string) *GetReferenceFileResponse {
	s.Headers = v
	return s
}

func (s *GetReferenceFileResponse) SetStatusCode(v int32) *GetReferenceFileResponse {
	s.StatusCode = &v
	return s
}

func (s *GetReferenceFileResponse) SetBody(v *GetReferenceFileResponseBody) *GetReferenceFileResponse {
	s.Body = v
	return s
}

func (s *GetReferenceFileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
