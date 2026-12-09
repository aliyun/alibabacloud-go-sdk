// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLTrainingProgressResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRLTrainingProgressResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRLTrainingProgressResponse
	GetStatusCode() *int32
	SetBody(v *GetRLTrainingProgressResponseBody) *GetRLTrainingProgressResponse
	GetBody() *GetRLTrainingProgressResponseBody
}

type GetRLTrainingProgressResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRLTrainingProgressResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRLTrainingProgressResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRLTrainingProgressResponse) GoString() string {
	return s.String()
}

func (s *GetRLTrainingProgressResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRLTrainingProgressResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRLTrainingProgressResponse) GetBody() *GetRLTrainingProgressResponseBody {
	return s.Body
}

func (s *GetRLTrainingProgressResponse) SetHeaders(v map[string]*string) *GetRLTrainingProgressResponse {
	s.Headers = v
	return s
}

func (s *GetRLTrainingProgressResponse) SetStatusCode(v int32) *GetRLTrainingProgressResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRLTrainingProgressResponse) SetBody(v *GetRLTrainingProgressResponseBody) *GetRLTrainingProgressResponse {
	s.Body = v
	return s
}

func (s *GetRLTrainingProgressResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
