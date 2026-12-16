// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListReferenceFilesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListReferenceFilesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListReferenceFilesResponse
	GetStatusCode() *int32
	SetBody(v *ListReferenceFilesResponseBody) *ListReferenceFilesResponse
	GetBody() *ListReferenceFilesResponseBody
}

type ListReferenceFilesResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListReferenceFilesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListReferenceFilesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListReferenceFilesResponse) GoString() string {
	return s.String()
}

func (s *ListReferenceFilesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListReferenceFilesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListReferenceFilesResponse) GetBody() *ListReferenceFilesResponseBody {
	return s.Body
}

func (s *ListReferenceFilesResponse) SetHeaders(v map[string]*string) *ListReferenceFilesResponse {
	s.Headers = v
	return s
}

func (s *ListReferenceFilesResponse) SetStatusCode(v int32) *ListReferenceFilesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListReferenceFilesResponse) SetBody(v *ListReferenceFilesResponseBody) *ListReferenceFilesResponse {
	s.Body = v
	return s
}

func (s *ListReferenceFilesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
