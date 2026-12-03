// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoRemakeRenderJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitVideoRemakeRenderJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitVideoRemakeRenderJobResponse
	GetStatusCode() *int32
	SetBody(v *SubmitVideoRemakeRenderJobResponseBody) *SubmitVideoRemakeRenderJobResponse
	GetBody() *SubmitVideoRemakeRenderJobResponseBody
}

type SubmitVideoRemakeRenderJobResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitVideoRemakeRenderJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitVideoRemakeRenderJobResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoRemakeRenderJobResponse) GoString() string {
	return s.String()
}

func (s *SubmitVideoRemakeRenderJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitVideoRemakeRenderJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitVideoRemakeRenderJobResponse) GetBody() *SubmitVideoRemakeRenderJobResponseBody {
	return s.Body
}

func (s *SubmitVideoRemakeRenderJobResponse) SetHeaders(v map[string]*string) *SubmitVideoRemakeRenderJobResponse {
	s.Headers = v
	return s
}

func (s *SubmitVideoRemakeRenderJobResponse) SetStatusCode(v int32) *SubmitVideoRemakeRenderJobResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitVideoRemakeRenderJobResponse) SetBody(v *SubmitVideoRemakeRenderJobResponseBody) *SubmitVideoRemakeRenderJobResponse {
	s.Body = v
	return s
}

func (s *SubmitVideoRemakeRenderJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
