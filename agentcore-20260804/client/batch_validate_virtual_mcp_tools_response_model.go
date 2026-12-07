// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchValidateVirtualMcpToolsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchValidateVirtualMcpToolsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchValidateVirtualMcpToolsResponse
	GetStatusCode() *int32
	SetBody(v *BatchValidateVirtualMcpToolsResponseBody) *BatchValidateVirtualMcpToolsResponse
	GetBody() *BatchValidateVirtualMcpToolsResponseBody
}

type BatchValidateVirtualMcpToolsResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchValidateVirtualMcpToolsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchValidateVirtualMcpToolsResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsResponse) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchValidateVirtualMcpToolsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchValidateVirtualMcpToolsResponse) GetBody() *BatchValidateVirtualMcpToolsResponseBody {
	return s.Body
}

func (s *BatchValidateVirtualMcpToolsResponse) SetHeaders(v map[string]*string) *BatchValidateVirtualMcpToolsResponse {
	s.Headers = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponse) SetStatusCode(v int32) *BatchValidateVirtualMcpToolsResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponse) SetBody(v *BatchValidateVirtualMcpToolsResponseBody) *BatchValidateVirtualMcpToolsResponse {
	s.Body = v
	return s
}

func (s *BatchValidateVirtualMcpToolsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
