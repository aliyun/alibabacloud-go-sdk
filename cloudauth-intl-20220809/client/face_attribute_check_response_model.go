// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceAttributeCheckResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FaceAttributeCheckResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FaceAttributeCheckResponse
	GetStatusCode() *int32
	SetBody(v *FaceAttributeCheckResponseBody) *FaceAttributeCheckResponse
	GetBody() *FaceAttributeCheckResponseBody
}

type FaceAttributeCheckResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FaceAttributeCheckResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FaceAttributeCheckResponse) String() string {
	return dara.Prettify(s)
}

func (s FaceAttributeCheckResponse) GoString() string {
	return s.String()
}

func (s *FaceAttributeCheckResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FaceAttributeCheckResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FaceAttributeCheckResponse) GetBody() *FaceAttributeCheckResponseBody {
	return s.Body
}

func (s *FaceAttributeCheckResponse) SetHeaders(v map[string]*string) *FaceAttributeCheckResponse {
	s.Headers = v
	return s
}

func (s *FaceAttributeCheckResponse) SetStatusCode(v int32) *FaceAttributeCheckResponse {
	s.StatusCode = &v
	return s
}

func (s *FaceAttributeCheckResponse) SetBody(v *FaceAttributeCheckResponseBody) *FaceAttributeCheckResponse {
	s.Body = v
	return s
}

func (s *FaceAttributeCheckResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
