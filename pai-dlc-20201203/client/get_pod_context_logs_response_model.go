// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodContextLogsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPodContextLogsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPodContextLogsResponse
	GetStatusCode() *int32
	SetBody(v *GetPodContextLogsResponseBody) *GetPodContextLogsResponse
	GetBody() *GetPodContextLogsResponseBody
}

type GetPodContextLogsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPodContextLogsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPodContextLogsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPodContextLogsResponse) GoString() string {
	return s.String()
}

func (s *GetPodContextLogsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPodContextLogsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPodContextLogsResponse) GetBody() *GetPodContextLogsResponseBody {
	return s.Body
}

func (s *GetPodContextLogsResponse) SetHeaders(v map[string]*string) *GetPodContextLogsResponse {
	s.Headers = v
	return s
}

func (s *GetPodContextLogsResponse) SetStatusCode(v int32) *GetPodContextLogsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPodContextLogsResponse) SetBody(v *GetPodContextLogsResponseBody) *GetPodContextLogsResponse {
	s.Body = v
	return s
}

func (s *GetPodContextLogsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
