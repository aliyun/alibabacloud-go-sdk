// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBdrcAgentServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetBdrcAgentServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetBdrcAgentServiceResponse
	GetStatusCode() *int32
	SetBody(v *GetBdrcAgentServiceResponseBody) *GetBdrcAgentServiceResponse
	GetBody() *GetBdrcAgentServiceResponseBody
}

type GetBdrcAgentServiceResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetBdrcAgentServiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetBdrcAgentServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s GetBdrcAgentServiceResponse) GoString() string {
	return s.String()
}

func (s *GetBdrcAgentServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetBdrcAgentServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetBdrcAgentServiceResponse) GetBody() *GetBdrcAgentServiceResponseBody {
	return s.Body
}

func (s *GetBdrcAgentServiceResponse) SetHeaders(v map[string]*string) *GetBdrcAgentServiceResponse {
	s.Headers = v
	return s
}

func (s *GetBdrcAgentServiceResponse) SetStatusCode(v int32) *GetBdrcAgentServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *GetBdrcAgentServiceResponse) SetBody(v *GetBdrcAgentServiceResponseBody) *GetBdrcAgentServiceResponse {
	s.Body = v
	return s
}

func (s *GetBdrcAgentServiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
