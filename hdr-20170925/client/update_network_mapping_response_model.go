// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNetworkMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateNetworkMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateNetworkMappingResponse
	GetStatusCode() *int32
	SetBody(v *UpdateNetworkMappingResponseBody) *UpdateNetworkMappingResponse
	GetBody() *UpdateNetworkMappingResponseBody
}

type UpdateNetworkMappingResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateNetworkMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateNetworkMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateNetworkMappingResponse) GoString() string {
	return s.String()
}

func (s *UpdateNetworkMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateNetworkMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateNetworkMappingResponse) GetBody() *UpdateNetworkMappingResponseBody {
	return s.Body
}

func (s *UpdateNetworkMappingResponse) SetHeaders(v map[string]*string) *UpdateNetworkMappingResponse {
	s.Headers = v
	return s
}

func (s *UpdateNetworkMappingResponse) SetStatusCode(v int32) *UpdateNetworkMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateNetworkMappingResponse) SetBody(v *UpdateNetworkMappingResponseBody) *UpdateNetworkMappingResponse {
	s.Body = v
	return s
}

func (s *UpdateNetworkMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
