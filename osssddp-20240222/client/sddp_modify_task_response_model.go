// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpModifyTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpModifyTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpModifyTaskResponse
	GetStatusCode() *int32
	SetBody(v *SddpModifyTaskResponseBody) *SddpModifyTaskResponse
	GetBody() *SddpModifyTaskResponseBody
}

type SddpModifyTaskResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpModifyTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpModifyTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpModifyTaskResponse) GoString() string {
	return s.String()
}

func (s *SddpModifyTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpModifyTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpModifyTaskResponse) GetBody() *SddpModifyTaskResponseBody {
	return s.Body
}

func (s *SddpModifyTaskResponse) SetHeaders(v map[string]*string) *SddpModifyTaskResponse {
	s.Headers = v
	return s
}

func (s *SddpModifyTaskResponse) SetStatusCode(v int32) *SddpModifyTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpModifyTaskResponse) SetBody(v *SddpModifyTaskResponseBody) *SddpModifyTaskResponse {
	s.Body = v
	return s
}

func (s *SddpModifyTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
