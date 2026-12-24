// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheAllKeysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEventMetaCacheAllKeysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEventMetaCacheAllKeysResponse
	GetStatusCode() *int32
	SetBody(v *ListEventMetaCacheAllKeysResponseBody) *ListEventMetaCacheAllKeysResponse
	GetBody() *ListEventMetaCacheAllKeysResponseBody
}

type ListEventMetaCacheAllKeysResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEventMetaCacheAllKeysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEventMetaCacheAllKeysResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheAllKeysResponse) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheAllKeysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEventMetaCacheAllKeysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEventMetaCacheAllKeysResponse) GetBody() *ListEventMetaCacheAllKeysResponseBody {
	return s.Body
}

func (s *ListEventMetaCacheAllKeysResponse) SetHeaders(v map[string]*string) *ListEventMetaCacheAllKeysResponse {
	s.Headers = v
	return s
}

func (s *ListEventMetaCacheAllKeysResponse) SetStatusCode(v int32) *ListEventMetaCacheAllKeysResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEventMetaCacheAllKeysResponse) SetBody(v *ListEventMetaCacheAllKeysResponseBody) *ListEventMetaCacheAllKeysResponse {
	s.Body = v
	return s
}

func (s *ListEventMetaCacheAllKeysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
