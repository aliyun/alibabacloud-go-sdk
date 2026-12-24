// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCreateTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpCreateTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpCreateTaskResponse
	GetStatusCode() *int32
	SetBody(v *SddpCreateTaskResponseBody) *SddpCreateTaskResponse
	GetBody() *SddpCreateTaskResponseBody
}

type SddpCreateTaskResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpCreateTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpCreateTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpCreateTaskResponse) GoString() string {
	return s.String()
}

func (s *SddpCreateTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpCreateTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpCreateTaskResponse) GetBody() *SddpCreateTaskResponseBody {
	return s.Body
}

func (s *SddpCreateTaskResponse) SetHeaders(v map[string]*string) *SddpCreateTaskResponse {
	s.Headers = v
	return s
}

func (s *SddpCreateTaskResponse) SetStatusCode(v int32) *SddpCreateTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpCreateTaskResponse) SetBody(v *SddpCreateTaskResponseBody) *SddpCreateTaskResponse {
	s.Body = v
	return s
}

func (s *SddpCreateTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
