// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEndpointConnectorsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEndpointConnectorsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEndpointConnectorsResponse
	GetStatusCode() *int32
	SetBody(v *ListEndpointConnectorsResponseBody) *ListEndpointConnectorsResponse
	GetBody() *ListEndpointConnectorsResponseBody
}

type ListEndpointConnectorsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEndpointConnectorsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEndpointConnectorsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointConnectorsResponse) GoString() string {
	return s.String()
}

func (s *ListEndpointConnectorsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEndpointConnectorsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEndpointConnectorsResponse) GetBody() *ListEndpointConnectorsResponseBody {
	return s.Body
}

func (s *ListEndpointConnectorsResponse) SetHeaders(v map[string]*string) *ListEndpointConnectorsResponse {
	s.Headers = v
	return s
}

func (s *ListEndpointConnectorsResponse) SetStatusCode(v int32) *ListEndpointConnectorsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEndpointConnectorsResponse) SetBody(v *ListEndpointConnectorsResponseBody) *ListEndpointConnectorsResponse {
	s.Body = v
	return s
}

func (s *ListEndpointConnectorsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
