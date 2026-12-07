// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVirtualMcpToolValidationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetVirtualMcpToolValidationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetVirtualMcpToolValidationResponse
	GetStatusCode() *int32
	SetBody(v *GetVirtualMcpToolValidationResponseBody) *GetVirtualMcpToolValidationResponse
	GetBody() *GetVirtualMcpToolValidationResponseBody
}

type GetVirtualMcpToolValidationResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetVirtualMcpToolValidationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetVirtualMcpToolValidationResponse) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationResponse) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetVirtualMcpToolValidationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetVirtualMcpToolValidationResponse) GetBody() *GetVirtualMcpToolValidationResponseBody {
	return s.Body
}

func (s *GetVirtualMcpToolValidationResponse) SetHeaders(v map[string]*string) *GetVirtualMcpToolValidationResponse {
	s.Headers = v
	return s
}

func (s *GetVirtualMcpToolValidationResponse) SetStatusCode(v int32) *GetVirtualMcpToolValidationResponse {
	s.StatusCode = &v
	return s
}

func (s *GetVirtualMcpToolValidationResponse) SetBody(v *GetVirtualMcpToolValidationResponseBody) *GetVirtualMcpToolValidationResponse {
	s.Body = v
	return s
}

func (s *GetVirtualMcpToolValidationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
