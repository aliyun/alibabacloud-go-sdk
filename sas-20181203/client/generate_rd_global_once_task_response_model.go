// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateRdGlobalOnceTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GenerateRdGlobalOnceTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GenerateRdGlobalOnceTaskResponse
	GetStatusCode() *int32
	SetBody(v *GenerateRdGlobalOnceTaskResponseBody) *GenerateRdGlobalOnceTaskResponse
	GetBody() *GenerateRdGlobalOnceTaskResponseBody
}

type GenerateRdGlobalOnceTaskResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GenerateRdGlobalOnceTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GenerateRdGlobalOnceTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GenerateRdGlobalOnceTaskResponse) GoString() string {
	return s.String()
}

func (s *GenerateRdGlobalOnceTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GenerateRdGlobalOnceTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GenerateRdGlobalOnceTaskResponse) GetBody() *GenerateRdGlobalOnceTaskResponseBody {
	return s.Body
}

func (s *GenerateRdGlobalOnceTaskResponse) SetHeaders(v map[string]*string) *GenerateRdGlobalOnceTaskResponse {
	s.Headers = v
	return s
}

func (s *GenerateRdGlobalOnceTaskResponse) SetStatusCode(v int32) *GenerateRdGlobalOnceTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GenerateRdGlobalOnceTaskResponse) SetBody(v *GenerateRdGlobalOnceTaskResponseBody) *GenerateRdGlobalOnceTaskResponse {
	s.Body = v
	return s
}

func (s *GenerateRdGlobalOnceTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
