// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAIResourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAIResourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAIResourceResponse
	GetStatusCode() *int32
	SetBody(v *CreateAIResourceResponseBody) *CreateAIResourceResponse
	GetBody() *CreateAIResourceResponseBody
}

type CreateAIResourceResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAIResourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAIResourceResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAIResourceResponse) GoString() string {
	return s.String()
}

func (s *CreateAIResourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAIResourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAIResourceResponse) GetBody() *CreateAIResourceResponseBody {
	return s.Body
}

func (s *CreateAIResourceResponse) SetHeaders(v map[string]*string) *CreateAIResourceResponse {
	s.Headers = v
	return s
}

func (s *CreateAIResourceResponse) SetStatusCode(v int32) *CreateAIResourceResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAIResourceResponse) SetBody(v *CreateAIResourceResponseBody) *CreateAIResourceResponse {
	s.Body = v
	return s
}

func (s *CreateAIResourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
