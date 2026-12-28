// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestartJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RestartJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RestartJobResponse
	GetStatusCode() *int32
	SetBody(v *RestartJobResponseBody) *RestartJobResponse
	GetBody() *RestartJobResponseBody
}

type RestartJobResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RestartJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RestartJobResponse) String() string {
	return dara.Prettify(s)
}

func (s RestartJobResponse) GoString() string {
	return s.String()
}

func (s *RestartJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RestartJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RestartJobResponse) GetBody() *RestartJobResponseBody {
	return s.Body
}

func (s *RestartJobResponse) SetHeaders(v map[string]*string) *RestartJobResponse {
	s.Headers = v
	return s
}

func (s *RestartJobResponse) SetStatusCode(v int32) *RestartJobResponse {
	s.StatusCode = &v
	return s
}

func (s *RestartJobResponse) SetBody(v *RestartJobResponseBody) *RestartJobResponse {
	s.Body = v
	return s
}

func (s *RestartJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
