// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpDeleteTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpDeleteTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpDeleteTaskResponse
	GetStatusCode() *int32
	SetBody(v *SddpDeleteTaskResponseBody) *SddpDeleteTaskResponse
	GetBody() *SddpDeleteTaskResponseBody
}

type SddpDeleteTaskResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpDeleteTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpDeleteTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpDeleteTaskResponse) GoString() string {
	return s.String()
}

func (s *SddpDeleteTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpDeleteTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpDeleteTaskResponse) GetBody() *SddpDeleteTaskResponseBody {
	return s.Body
}

func (s *SddpDeleteTaskResponse) SetHeaders(v map[string]*string) *SddpDeleteTaskResponse {
	s.Headers = v
	return s
}

func (s *SddpDeleteTaskResponse) SetStatusCode(v int32) *SddpDeleteTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpDeleteTaskResponse) SetBody(v *SddpDeleteTaskResponseBody) *SddpDeleteTaskResponse {
	s.Body = v
	return s
}

func (s *SddpDeleteTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
