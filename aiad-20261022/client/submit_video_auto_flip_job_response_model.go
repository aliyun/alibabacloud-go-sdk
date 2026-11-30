// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoAutoFlipJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitVideoAutoFlipJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitVideoAutoFlipJobResponse
	GetStatusCode() *int32
	SetBody(v *SubmitVideoAutoFlipJobResponseBody) *SubmitVideoAutoFlipJobResponse
	GetBody() *SubmitVideoAutoFlipJobResponseBody
}

type SubmitVideoAutoFlipJobResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitVideoAutoFlipJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitVideoAutoFlipJobResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoAutoFlipJobResponse) GoString() string {
	return s.String()
}

func (s *SubmitVideoAutoFlipJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitVideoAutoFlipJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitVideoAutoFlipJobResponse) GetBody() *SubmitVideoAutoFlipJobResponseBody {
	return s.Body
}

func (s *SubmitVideoAutoFlipJobResponse) SetHeaders(v map[string]*string) *SubmitVideoAutoFlipJobResponse {
	s.Headers = v
	return s
}

func (s *SubmitVideoAutoFlipJobResponse) SetStatusCode(v int32) *SubmitVideoAutoFlipJobResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitVideoAutoFlipJobResponse) SetBody(v *SubmitVideoAutoFlipJobResponseBody) *SubmitVideoAutoFlipJobResponse {
	s.Body = v
	return s
}

func (s *SubmitVideoAutoFlipJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
