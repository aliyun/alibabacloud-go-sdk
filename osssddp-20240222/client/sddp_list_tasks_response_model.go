// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListTasksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpListTasksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpListTasksResponse
	GetStatusCode() *int32
	SetBody(v *SddpListTasksResponseBody) *SddpListTasksResponse
	GetBody() *SddpListTasksResponseBody
}

type SddpListTasksResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpListTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpListTasksResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpListTasksResponse) GoString() string {
	return s.String()
}

func (s *SddpListTasksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpListTasksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpListTasksResponse) GetBody() *SddpListTasksResponseBody {
	return s.Body
}

func (s *SddpListTasksResponse) SetHeaders(v map[string]*string) *SddpListTasksResponse {
	s.Headers = v
	return s
}

func (s *SddpListTasksResponse) SetStatusCode(v int32) *SddpListTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpListTasksResponse) SetBody(v *SddpListTasksResponseBody) *SddpListTasksResponse {
	s.Body = v
	return s
}

func (s *SddpListTasksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
