// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableReplicationRegionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAvailableReplicationRegionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAvailableReplicationRegionsResponse
	GetStatusCode() *int32
	SetBody(v *ListAvailableReplicationRegionsResponseBody) *ListAvailableReplicationRegionsResponse
	GetBody() *ListAvailableReplicationRegionsResponseBody
}

type ListAvailableReplicationRegionsResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAvailableReplicationRegionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAvailableReplicationRegionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableReplicationRegionsResponse) GoString() string {
	return s.String()
}

func (s *ListAvailableReplicationRegionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAvailableReplicationRegionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAvailableReplicationRegionsResponse) GetBody() *ListAvailableReplicationRegionsResponseBody {
	return s.Body
}

func (s *ListAvailableReplicationRegionsResponse) SetHeaders(v map[string]*string) *ListAvailableReplicationRegionsResponse {
	s.Headers = v
	return s
}

func (s *ListAvailableReplicationRegionsResponse) SetStatusCode(v int32) *ListAvailableReplicationRegionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAvailableReplicationRegionsResponse) SetBody(v *ListAvailableReplicationRegionsResponseBody) *ListAvailableReplicationRegionsResponse {
	s.Body = v
	return s
}

func (s *ListAvailableReplicationRegionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
