// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateNetworkMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateNetworkMappingResponse
	GetStatusCode() *int32
	SetBody(v *CreateNetworkMappingResponseBody) *CreateNetworkMappingResponse
	GetBody() *CreateNetworkMappingResponseBody
}

type CreateNetworkMappingResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateNetworkMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateNetworkMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkMappingResponse) GoString() string {
	return s.String()
}

func (s *CreateNetworkMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateNetworkMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateNetworkMappingResponse) GetBody() *CreateNetworkMappingResponseBody {
	return s.Body
}

func (s *CreateNetworkMappingResponse) SetHeaders(v map[string]*string) *CreateNetworkMappingResponse {
	s.Headers = v
	return s
}

func (s *CreateNetworkMappingResponse) SetStatusCode(v int32) *CreateNetworkMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateNetworkMappingResponse) SetBody(v *CreateNetworkMappingResponseBody) *CreateNetworkMappingResponse {
	s.Body = v
	return s
}

func (s *CreateNetworkMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
