// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLivyServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateLivyServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateLivyServerResponse
	GetStatusCode() *int32
	SetBody(v *UpdateLivyServerResponseBody) *UpdateLivyServerResponse
	GetBody() *UpdateLivyServerResponseBody
}

type UpdateLivyServerResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateLivyServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateLivyServerResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateLivyServerResponse) GoString() string {
	return s.String()
}

func (s *UpdateLivyServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateLivyServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateLivyServerResponse) GetBody() *UpdateLivyServerResponseBody {
	return s.Body
}

func (s *UpdateLivyServerResponse) SetHeaders(v map[string]*string) *UpdateLivyServerResponse {
	s.Headers = v
	return s
}

func (s *UpdateLivyServerResponse) SetStatusCode(v int32) *UpdateLivyServerResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateLivyServerResponse) SetBody(v *UpdateLivyServerResponseBody) *UpdateLivyServerResponse {
	s.Body = v
	return s
}

func (s *UpdateLivyServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
