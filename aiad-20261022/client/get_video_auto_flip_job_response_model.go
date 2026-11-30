// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoAutoFlipJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetVideoAutoFlipJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetVideoAutoFlipJobResponse
	GetStatusCode() *int32
	SetBody(v *GetVideoAutoFlipJobResponseBody) *GetVideoAutoFlipJobResponse
	GetBody() *GetVideoAutoFlipJobResponseBody
}

type GetVideoAutoFlipJobResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetVideoAutoFlipJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetVideoAutoFlipJobResponse) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobResponse) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetVideoAutoFlipJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetVideoAutoFlipJobResponse) GetBody() *GetVideoAutoFlipJobResponseBody {
	return s.Body
}

func (s *GetVideoAutoFlipJobResponse) SetHeaders(v map[string]*string) *GetVideoAutoFlipJobResponse {
	s.Headers = v
	return s
}

func (s *GetVideoAutoFlipJobResponse) SetStatusCode(v int32) *GetVideoAutoFlipJobResponse {
	s.StatusCode = &v
	return s
}

func (s *GetVideoAutoFlipJobResponse) SetBody(v *GetVideoAutoFlipJobResponseBody) *GetVideoAutoFlipJobResponse {
	s.Body = v
	return s
}

func (s *GetVideoAutoFlipJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
