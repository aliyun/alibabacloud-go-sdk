// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpGetTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpGetTaskResponse
	GetStatusCode() *int32
	SetBody(v *SddpGetTaskResponseBody) *SddpGetTaskResponse
	GetBody() *SddpGetTaskResponseBody
}

type SddpGetTaskResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpGetTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpGetTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTaskResponse) GoString() string {
	return s.String()
}

func (s *SddpGetTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpGetTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpGetTaskResponse) GetBody() *SddpGetTaskResponseBody {
	return s.Body
}

func (s *SddpGetTaskResponse) SetHeaders(v map[string]*string) *SddpGetTaskResponse {
	s.Headers = v
	return s
}

func (s *SddpGetTaskResponse) SetStatusCode(v int32) *SddpGetTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpGetTaskResponse) SetBody(v *SddpGetTaskResponseBody) *SddpGetTaskResponse {
	s.Body = v
	return s
}

func (s *SddpGetTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
