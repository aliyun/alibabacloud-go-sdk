// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheValuesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEventMetaCacheValuesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEventMetaCacheValuesResponse
	GetStatusCode() *int32
	SetBody(v *ListEventMetaCacheValuesResponseBody) *ListEventMetaCacheValuesResponse
	GetBody() *ListEventMetaCacheValuesResponseBody
}

type ListEventMetaCacheValuesResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEventMetaCacheValuesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEventMetaCacheValuesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheValuesResponse) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheValuesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEventMetaCacheValuesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEventMetaCacheValuesResponse) GetBody() *ListEventMetaCacheValuesResponseBody {
	return s.Body
}

func (s *ListEventMetaCacheValuesResponse) SetHeaders(v map[string]*string) *ListEventMetaCacheValuesResponse {
	s.Headers = v
	return s
}

func (s *ListEventMetaCacheValuesResponse) SetStatusCode(v int32) *ListEventMetaCacheValuesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEventMetaCacheValuesResponse) SetBody(v *ListEventMetaCacheValuesResponseBody) *ListEventMetaCacheValuesResponse {
	s.Body = v
	return s
}

func (s *ListEventMetaCacheValuesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
