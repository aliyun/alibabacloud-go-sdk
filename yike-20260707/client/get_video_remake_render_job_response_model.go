// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoRemakeRenderJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetVideoRemakeRenderJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetVideoRemakeRenderJobResponse
	GetStatusCode() *int32
	SetBody(v *GetVideoRemakeRenderJobResponseBody) *GetVideoRemakeRenderJobResponse
	GetBody() *GetVideoRemakeRenderJobResponseBody
}

type GetVideoRemakeRenderJobResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetVideoRemakeRenderJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetVideoRemakeRenderJobResponse) String() string {
	return dara.Prettify(s)
}

func (s GetVideoRemakeRenderJobResponse) GoString() string {
	return s.String()
}

func (s *GetVideoRemakeRenderJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetVideoRemakeRenderJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetVideoRemakeRenderJobResponse) GetBody() *GetVideoRemakeRenderJobResponseBody {
	return s.Body
}

func (s *GetVideoRemakeRenderJobResponse) SetHeaders(v map[string]*string) *GetVideoRemakeRenderJobResponse {
	s.Headers = v
	return s
}

func (s *GetVideoRemakeRenderJobResponse) SetStatusCode(v int32) *GetVideoRemakeRenderJobResponse {
	s.StatusCode = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponse) SetBody(v *GetVideoRemakeRenderJobResponseBody) *GetVideoRemakeRenderJobResponse {
	s.Body = v
	return s
}

func (s *GetVideoRemakeRenderJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
