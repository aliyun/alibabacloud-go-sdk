// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelCreateImageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelCreateImageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelCreateImageResponse
	GetStatusCode() *int32
	SetBody(v *CancelCreateImageResponseBody) *CancelCreateImageResponse
	GetBody() *CancelCreateImageResponseBody
}

type CancelCreateImageResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelCreateImageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelCreateImageResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelCreateImageResponse) GoString() string {
	return s.String()
}

func (s *CancelCreateImageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelCreateImageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelCreateImageResponse) GetBody() *CancelCreateImageResponseBody {
	return s.Body
}

func (s *CancelCreateImageResponse) SetHeaders(v map[string]*string) *CancelCreateImageResponse {
	s.Headers = v
	return s
}

func (s *CancelCreateImageResponse) SetStatusCode(v int32) *CancelCreateImageResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelCreateImageResponse) SetBody(v *CancelCreateImageResponseBody) *CancelCreateImageResponse {
	s.Body = v
	return s
}

func (s *CancelCreateImageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
