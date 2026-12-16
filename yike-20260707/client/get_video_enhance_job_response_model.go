// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoEnhanceJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetVideoEnhanceJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetVideoEnhanceJobResponse
	GetStatusCode() *int32
	SetBody(v *GetVideoEnhanceJobResponseBody) *GetVideoEnhanceJobResponse
	GetBody() *GetVideoEnhanceJobResponseBody
}

type GetVideoEnhanceJobResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetVideoEnhanceJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetVideoEnhanceJobResponse) String() string {
	return dara.Prettify(s)
}

func (s GetVideoEnhanceJobResponse) GoString() string {
	return s.String()
}

func (s *GetVideoEnhanceJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetVideoEnhanceJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetVideoEnhanceJobResponse) GetBody() *GetVideoEnhanceJobResponseBody {
	return s.Body
}

func (s *GetVideoEnhanceJobResponse) SetHeaders(v map[string]*string) *GetVideoEnhanceJobResponse {
	s.Headers = v
	return s
}

func (s *GetVideoEnhanceJobResponse) SetStatusCode(v int32) *GetVideoEnhanceJobResponse {
	s.StatusCode = &v
	return s
}

func (s *GetVideoEnhanceJobResponse) SetBody(v *GetVideoEnhanceJobResponseBody) *GetVideoEnhanceJobResponse {
	s.Body = v
	return s
}

func (s *GetVideoEnhanceJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
