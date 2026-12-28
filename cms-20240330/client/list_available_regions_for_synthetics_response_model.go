// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableRegionsForSyntheticsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAvailableRegionsForSyntheticsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAvailableRegionsForSyntheticsResponse
	GetStatusCode() *int32
	SetBody(v *ListAvailableRegionsForSyntheticsResponseBody) *ListAvailableRegionsForSyntheticsResponse
	GetBody() *ListAvailableRegionsForSyntheticsResponseBody
}

type ListAvailableRegionsForSyntheticsResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAvailableRegionsForSyntheticsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAvailableRegionsForSyntheticsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableRegionsForSyntheticsResponse) GoString() string {
	return s.String()
}

func (s *ListAvailableRegionsForSyntheticsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAvailableRegionsForSyntheticsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAvailableRegionsForSyntheticsResponse) GetBody() *ListAvailableRegionsForSyntheticsResponseBody {
	return s.Body
}

func (s *ListAvailableRegionsForSyntheticsResponse) SetHeaders(v map[string]*string) *ListAvailableRegionsForSyntheticsResponse {
	s.Headers = v
	return s
}

func (s *ListAvailableRegionsForSyntheticsResponse) SetStatusCode(v int32) *ListAvailableRegionsForSyntheticsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAvailableRegionsForSyntheticsResponse) SetBody(v *ListAvailableRegionsForSyntheticsResponseBody) *ListAvailableRegionsForSyntheticsResponse {
	s.Body = v
	return s
}

func (s *ListAvailableRegionsForSyntheticsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
