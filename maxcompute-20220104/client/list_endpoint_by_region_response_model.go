// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEndpointByRegionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEndpointByRegionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEndpointByRegionResponse
	GetStatusCode() *int32
	SetBody(v *ListEndpointByRegionResponseBody) *ListEndpointByRegionResponse
	GetBody() *ListEndpointByRegionResponseBody
}

type ListEndpointByRegionResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEndpointByRegionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEndpointByRegionResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointByRegionResponse) GoString() string {
	return s.String()
}

func (s *ListEndpointByRegionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEndpointByRegionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEndpointByRegionResponse) GetBody() *ListEndpointByRegionResponseBody {
	return s.Body
}

func (s *ListEndpointByRegionResponse) SetHeaders(v map[string]*string) *ListEndpointByRegionResponse {
	s.Headers = v
	return s
}

func (s *ListEndpointByRegionResponse) SetStatusCode(v int32) *ListEndpointByRegionResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEndpointByRegionResponse) SetBody(v *ListEndpointByRegionResponseBody) *ListEndpointByRegionResponse {
	s.Body = v
	return s
}

func (s *ListEndpointByRegionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
