// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEmbodiedOperatorTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetEmbodiedOperatorTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetEmbodiedOperatorTaskResponse
	GetStatusCode() *int32
	SetBody(v *GetEmbodiedOperatorTaskResponseBody) *GetEmbodiedOperatorTaskResponse
	GetBody() *GetEmbodiedOperatorTaskResponseBody
}

type GetEmbodiedOperatorTaskResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetEmbodiedOperatorTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetEmbodiedOperatorTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEmbodiedOperatorTaskResponse) GoString() string {
	return s.String()
}

func (s *GetEmbodiedOperatorTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetEmbodiedOperatorTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetEmbodiedOperatorTaskResponse) GetBody() *GetEmbodiedOperatorTaskResponseBody {
	return s.Body
}

func (s *GetEmbodiedOperatorTaskResponse) SetHeaders(v map[string]*string) *GetEmbodiedOperatorTaskResponse {
	s.Headers = v
	return s
}

func (s *GetEmbodiedOperatorTaskResponse) SetStatusCode(v int32) *GetEmbodiedOperatorTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponse) SetBody(v *GetEmbodiedOperatorTaskResponseBody) *GetEmbodiedOperatorTaskResponse {
	s.Body = v
	return s
}

func (s *GetEmbodiedOperatorTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
