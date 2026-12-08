// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceSearchResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FaceSearchResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FaceSearchResponse
	GetStatusCode() *int32
	SetBody(v *FaceSearchResponseBody) *FaceSearchResponse
	GetBody() *FaceSearchResponseBody
}

type FaceSearchResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FaceSearchResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FaceSearchResponse) String() string {
	return dara.Prettify(s)
}

func (s FaceSearchResponse) GoString() string {
	return s.String()
}

func (s *FaceSearchResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FaceSearchResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FaceSearchResponse) GetBody() *FaceSearchResponseBody {
	return s.Body
}

func (s *FaceSearchResponse) SetHeaders(v map[string]*string) *FaceSearchResponse {
	s.Headers = v
	return s
}

func (s *FaceSearchResponse) SetStatusCode(v int32) *FaceSearchResponse {
	s.StatusCode = &v
	return s
}

func (s *FaceSearchResponse) SetBody(v *FaceSearchResponseBody) *FaceSearchResponse {
	s.Body = v
	return s
}

func (s *FaceSearchResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
