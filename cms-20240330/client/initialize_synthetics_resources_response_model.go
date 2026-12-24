// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitializeSyntheticsResourcesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InitializeSyntheticsResourcesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InitializeSyntheticsResourcesResponse
	GetStatusCode() *int32
	SetBody(v *InitializeSyntheticsResourcesResponseBody) *InitializeSyntheticsResourcesResponse
	GetBody() *InitializeSyntheticsResourcesResponseBody
}

type InitializeSyntheticsResourcesResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *InitializeSyntheticsResourcesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s InitializeSyntheticsResourcesResponse) String() string {
	return dara.Prettify(s)
}

func (s InitializeSyntheticsResourcesResponse) GoString() string {
	return s.String()
}

func (s *InitializeSyntheticsResourcesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InitializeSyntheticsResourcesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InitializeSyntheticsResourcesResponse) GetBody() *InitializeSyntheticsResourcesResponseBody {
	return s.Body
}

func (s *InitializeSyntheticsResourcesResponse) SetHeaders(v map[string]*string) *InitializeSyntheticsResourcesResponse {
	s.Headers = v
	return s
}

func (s *InitializeSyntheticsResourcesResponse) SetStatusCode(v int32) *InitializeSyntheticsResourcesResponse {
	s.StatusCode = &v
	return s
}

func (s *InitializeSyntheticsResourcesResponse) SetBody(v *InitializeSyntheticsResourcesResponseBody) *InitializeSyntheticsResourcesResponse {
	s.Body = v
	return s
}

func (s *InitializeSyntheticsResourcesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
