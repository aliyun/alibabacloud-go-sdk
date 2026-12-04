// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPeriodicTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPeriodicTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPeriodicTaskResponse
	GetStatusCode() *int32
	SetBody(v *GetPeriodicTaskResponseBody) *GetPeriodicTaskResponse
	GetBody() *GetPeriodicTaskResponseBody
}

type GetPeriodicTaskResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPeriodicTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPeriodicTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPeriodicTaskResponse) GoString() string {
	return s.String()
}

func (s *GetPeriodicTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPeriodicTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPeriodicTaskResponse) GetBody() *GetPeriodicTaskResponseBody {
	return s.Body
}

func (s *GetPeriodicTaskResponse) SetHeaders(v map[string]*string) *GetPeriodicTaskResponse {
	s.Headers = v
	return s
}

func (s *GetPeriodicTaskResponse) SetStatusCode(v int32) *GetPeriodicTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPeriodicTaskResponse) SetBody(v *GetPeriodicTaskResponseBody) *GetPeriodicTaskResponse {
	s.Body = v
	return s
}

func (s *GetPeriodicTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
