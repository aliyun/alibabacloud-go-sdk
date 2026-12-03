// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNetworkMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteNetworkMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteNetworkMappingResponse
	GetStatusCode() *int32
	SetBody(v *DeleteNetworkMappingResponseBody) *DeleteNetworkMappingResponse
	GetBody() *DeleteNetworkMappingResponseBody
}

type DeleteNetworkMappingResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteNetworkMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteNetworkMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteNetworkMappingResponse) GoString() string {
	return s.String()
}

func (s *DeleteNetworkMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteNetworkMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteNetworkMappingResponse) GetBody() *DeleteNetworkMappingResponseBody {
	return s.Body
}

func (s *DeleteNetworkMappingResponse) SetHeaders(v map[string]*string) *DeleteNetworkMappingResponse {
	s.Headers = v
	return s
}

func (s *DeleteNetworkMappingResponse) SetStatusCode(v int32) *DeleteNetworkMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteNetworkMappingResponse) SetBody(v *DeleteNetworkMappingResponseBody) *DeleteNetworkMappingResponse {
	s.Body = v
	return s
}

func (s *DeleteNetworkMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
