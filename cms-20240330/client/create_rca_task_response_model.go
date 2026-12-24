// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRcaTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateRcaTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateRcaTaskResponse
	GetStatusCode() *int32
	SetBody(v *CreateRcaTaskResponseBody) *CreateRcaTaskResponse
	GetBody() *CreateRcaTaskResponseBody
}

type CreateRcaTaskResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateRcaTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateRcaTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateRcaTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateRcaTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateRcaTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateRcaTaskResponse) GetBody() *CreateRcaTaskResponseBody {
	return s.Body
}

func (s *CreateRcaTaskResponse) SetHeaders(v map[string]*string) *CreateRcaTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateRcaTaskResponse) SetStatusCode(v int32) *CreateRcaTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateRcaTaskResponse) SetBody(v *CreateRcaTaskResponseBody) *CreateRcaTaskResponse {
	s.Body = v
	return s
}

func (s *CreateRcaTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
