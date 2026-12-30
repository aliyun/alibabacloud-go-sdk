// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetClickDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetClickDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetClickDetailResponse
	GetStatusCode() *int32
	SetBody(v *GetClickDetailResponseBody) *GetClickDetailResponse
	GetBody() *GetClickDetailResponseBody
}

type GetClickDetailResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetClickDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetClickDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s GetClickDetailResponse) GoString() string {
	return s.String()
}

func (s *GetClickDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetClickDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetClickDetailResponse) GetBody() *GetClickDetailResponseBody {
	return s.Body
}

func (s *GetClickDetailResponse) SetHeaders(v map[string]*string) *GetClickDetailResponse {
	s.Headers = v
	return s
}

func (s *GetClickDetailResponse) SetStatusCode(v int32) *GetClickDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *GetClickDetailResponse) SetBody(v *GetClickDetailResponseBody) *GetClickDetailResponse {
	s.Body = v
	return s
}

func (s *GetClickDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
