// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGenerationTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetGenerationTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetGenerationTaskResponse
	GetStatusCode() *int32
	SetBody(v *GetGenerationTaskResponseBody) *GetGenerationTaskResponse
	GetBody() *GetGenerationTaskResponseBody
}

type GetGenerationTaskResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetGenerationTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetGenerationTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GetGenerationTaskResponse) GoString() string {
	return s.String()
}

func (s *GetGenerationTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetGenerationTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetGenerationTaskResponse) GetBody() *GetGenerationTaskResponseBody {
	return s.Body
}

func (s *GetGenerationTaskResponse) SetHeaders(v map[string]*string) *GetGenerationTaskResponse {
	s.Headers = v
	return s
}

func (s *GetGenerationTaskResponse) SetStatusCode(v int32) *GetGenerationTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetGenerationTaskResponse) SetBody(v *GetGenerationTaskResponseBody) *GetGenerationTaskResponse {
	s.Body = v
	return s
}

func (s *GetGenerationTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
