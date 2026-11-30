// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iActivateQwenCreateApiResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ActivateQwenCreateApiResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ActivateQwenCreateApiResponse
	GetStatusCode() *int32
	SetBody(v *ActivateQwenCreateApiResponseBody) *ActivateQwenCreateApiResponse
	GetBody() *ActivateQwenCreateApiResponseBody
}

type ActivateQwenCreateApiResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ActivateQwenCreateApiResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ActivateQwenCreateApiResponse) String() string {
	return dara.Prettify(s)
}

func (s ActivateQwenCreateApiResponse) GoString() string {
	return s.String()
}

func (s *ActivateQwenCreateApiResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ActivateQwenCreateApiResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ActivateQwenCreateApiResponse) GetBody() *ActivateQwenCreateApiResponseBody {
	return s.Body
}

func (s *ActivateQwenCreateApiResponse) SetHeaders(v map[string]*string) *ActivateQwenCreateApiResponse {
	s.Headers = v
	return s
}

func (s *ActivateQwenCreateApiResponse) SetStatusCode(v int32) *ActivateQwenCreateApiResponse {
	s.StatusCode = &v
	return s
}

func (s *ActivateQwenCreateApiResponse) SetBody(v *ActivateQwenCreateApiResponseBody) *ActivateQwenCreateApiResponse {
	s.Body = v
	return s
}

func (s *ActivateQwenCreateApiResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
