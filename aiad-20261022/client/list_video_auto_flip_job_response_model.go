// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVideoAutoFlipJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListVideoAutoFlipJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListVideoAutoFlipJobResponse
	GetStatusCode() *int32
	SetBody(v *ListVideoAutoFlipJobResponseBody) *ListVideoAutoFlipJobResponse
	GetBody() *ListVideoAutoFlipJobResponseBody
}

type ListVideoAutoFlipJobResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListVideoAutoFlipJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListVideoAutoFlipJobResponse) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobResponse) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListVideoAutoFlipJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListVideoAutoFlipJobResponse) GetBody() *ListVideoAutoFlipJobResponseBody {
	return s.Body
}

func (s *ListVideoAutoFlipJobResponse) SetHeaders(v map[string]*string) *ListVideoAutoFlipJobResponse {
	s.Headers = v
	return s
}

func (s *ListVideoAutoFlipJobResponse) SetStatusCode(v int32) *ListVideoAutoFlipJobResponse {
	s.StatusCode = &v
	return s
}

func (s *ListVideoAutoFlipJobResponse) SetBody(v *ListVideoAutoFlipJobResponseBody) *ListVideoAutoFlipJobResponse {
	s.Body = v
	return s
}

func (s *ListVideoAutoFlipJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
