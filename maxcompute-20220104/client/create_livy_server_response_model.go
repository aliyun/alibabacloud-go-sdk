// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLivyServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateLivyServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateLivyServerResponse
	GetStatusCode() *int32
	SetBody(v *CreateLivyServerResponseBody) *CreateLivyServerResponse
	GetBody() *CreateLivyServerResponseBody
}

type CreateLivyServerResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateLivyServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateLivyServerResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateLivyServerResponse) GoString() string {
	return s.String()
}

func (s *CreateLivyServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateLivyServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateLivyServerResponse) GetBody() *CreateLivyServerResponseBody {
	return s.Body
}

func (s *CreateLivyServerResponse) SetHeaders(v map[string]*string) *CreateLivyServerResponse {
	s.Headers = v
	return s
}

func (s *CreateLivyServerResponse) SetStatusCode(v int32) *CreateLivyServerResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateLivyServerResponse) SetBody(v *CreateLivyServerResponseBody) *CreateLivyServerResponse {
	s.Body = v
	return s
}

func (s *CreateLivyServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
