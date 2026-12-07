// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTaskTypeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTaskTypeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTaskTypeResponse
	GetStatusCode() *int32
	SetBody(v *GetTaskTypeResponseBody) *GetTaskTypeResponse
	GetBody() *GetTaskTypeResponseBody
}

type GetTaskTypeResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTaskTypeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTaskTypeResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTaskTypeResponse) GoString() string {
	return s.String()
}

func (s *GetTaskTypeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTaskTypeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTaskTypeResponse) GetBody() *GetTaskTypeResponseBody {
	return s.Body
}

func (s *GetTaskTypeResponse) SetHeaders(v map[string]*string) *GetTaskTypeResponse {
	s.Headers = v
	return s
}

func (s *GetTaskTypeResponse) SetStatusCode(v int32) *GetTaskTypeResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTaskTypeResponse) SetBody(v *GetTaskTypeResponseBody) *GetTaskTypeResponse {
	s.Body = v
	return s
}

func (s *GetTaskTypeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
