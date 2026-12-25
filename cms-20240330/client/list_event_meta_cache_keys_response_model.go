// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheKeysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEventMetaCacheKeysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEventMetaCacheKeysResponse
	GetStatusCode() *int32
	SetBody(v *ListEventMetaCacheKeysResponseBody) *ListEventMetaCacheKeysResponse
	GetBody() *ListEventMetaCacheKeysResponseBody
}

type ListEventMetaCacheKeysResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEventMetaCacheKeysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEventMetaCacheKeysResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheKeysResponse) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheKeysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEventMetaCacheKeysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEventMetaCacheKeysResponse) GetBody() *ListEventMetaCacheKeysResponseBody {
	return s.Body
}

func (s *ListEventMetaCacheKeysResponse) SetHeaders(v map[string]*string) *ListEventMetaCacheKeysResponse {
	s.Headers = v
	return s
}

func (s *ListEventMetaCacheKeysResponse) SetStatusCode(v int32) *ListEventMetaCacheKeysResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEventMetaCacheKeysResponse) SetBody(v *ListEventMetaCacheKeysResponseBody) *ListEventMetaCacheKeysResponse {
	s.Body = v
	return s
}

func (s *ListEventMetaCacheKeysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
