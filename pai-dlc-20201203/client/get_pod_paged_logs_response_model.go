// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodPagedLogsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPodPagedLogsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPodPagedLogsResponse
	GetStatusCode() *int32
	SetBody(v *GetPodPagedLogsResponseBody) *GetPodPagedLogsResponse
	GetBody() *GetPodPagedLogsResponseBody
}

type GetPodPagedLogsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPodPagedLogsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPodPagedLogsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPodPagedLogsResponse) GoString() string {
	return s.String()
}

func (s *GetPodPagedLogsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPodPagedLogsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPodPagedLogsResponse) GetBody() *GetPodPagedLogsResponseBody {
	return s.Body
}

func (s *GetPodPagedLogsResponse) SetHeaders(v map[string]*string) *GetPodPagedLogsResponse {
	s.Headers = v
	return s
}

func (s *GetPodPagedLogsResponse) SetStatusCode(v int32) *GetPodPagedLogsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPodPagedLogsResponse) SetBody(v *GetPodPagedLogsResponseBody) *GetPodPagedLogsResponse {
	s.Body = v
	return s
}

func (s *GetPodPagedLogsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
