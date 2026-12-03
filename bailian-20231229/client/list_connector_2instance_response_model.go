// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConnector2InstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListConnector2InstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListConnector2InstanceResponse
	GetStatusCode() *int32
	SetBody(v *ListConnector2InstanceResponseBody) *ListConnector2InstanceResponse
	GetBody() *ListConnector2InstanceResponseBody
}

type ListConnector2InstanceResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListConnector2InstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListConnector2InstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s ListConnector2InstanceResponse) GoString() string {
	return s.String()
}

func (s *ListConnector2InstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListConnector2InstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListConnector2InstanceResponse) GetBody() *ListConnector2InstanceResponseBody {
	return s.Body
}

func (s *ListConnector2InstanceResponse) SetHeaders(v map[string]*string) *ListConnector2InstanceResponse {
	s.Headers = v
	return s
}

func (s *ListConnector2InstanceResponse) SetStatusCode(v int32) *ListConnector2InstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *ListConnector2InstanceResponse) SetBody(v *ListConnector2InstanceResponseBody) *ListConnector2InstanceResponse {
	s.Body = v
	return s
}

func (s *ListConnector2InstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
