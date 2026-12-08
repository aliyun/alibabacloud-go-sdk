// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceQualityCheckResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FaceQualityCheckResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FaceQualityCheckResponse
	GetStatusCode() *int32
	SetBody(v *FaceQualityCheckResponseBody) *FaceQualityCheckResponse
	GetBody() *FaceQualityCheckResponseBody
}

type FaceQualityCheckResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FaceQualityCheckResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FaceQualityCheckResponse) String() string {
	return dara.Prettify(s)
}

func (s FaceQualityCheckResponse) GoString() string {
	return s.String()
}

func (s *FaceQualityCheckResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FaceQualityCheckResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FaceQualityCheckResponse) GetBody() *FaceQualityCheckResponseBody {
	return s.Body
}

func (s *FaceQualityCheckResponse) SetHeaders(v map[string]*string) *FaceQualityCheckResponse {
	s.Headers = v
	return s
}

func (s *FaceQualityCheckResponse) SetStatusCode(v int32) *FaceQualityCheckResponse {
	s.StatusCode = &v
	return s
}

func (s *FaceQualityCheckResponse) SetBody(v *FaceQualityCheckResponseBody) *FaceQualityCheckResponse {
	s.Body = v
	return s
}

func (s *FaceQualityCheckResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
