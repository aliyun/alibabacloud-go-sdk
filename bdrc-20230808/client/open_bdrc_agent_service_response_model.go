// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenBdrcAgentServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OpenBdrcAgentServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OpenBdrcAgentServiceResponse
	GetStatusCode() *int32
	SetBody(v *OpenBdrcAgentServiceResponseBody) *OpenBdrcAgentServiceResponse
	GetBody() *OpenBdrcAgentServiceResponseBody
}

type OpenBdrcAgentServiceResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OpenBdrcAgentServiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OpenBdrcAgentServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s OpenBdrcAgentServiceResponse) GoString() string {
	return s.String()
}

func (s *OpenBdrcAgentServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OpenBdrcAgentServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OpenBdrcAgentServiceResponse) GetBody() *OpenBdrcAgentServiceResponseBody {
	return s.Body
}

func (s *OpenBdrcAgentServiceResponse) SetHeaders(v map[string]*string) *OpenBdrcAgentServiceResponse {
	s.Headers = v
	return s
}

func (s *OpenBdrcAgentServiceResponse) SetStatusCode(v int32) *OpenBdrcAgentServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *OpenBdrcAgentServiceResponse) SetBody(v *OpenBdrcAgentServiceResponseBody) *OpenBdrcAgentServiceResponse {
	s.Body = v
	return s
}

func (s *OpenBdrcAgentServiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
