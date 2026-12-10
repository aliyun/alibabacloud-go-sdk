// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventLabelCacheKeysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEventLabelCacheKeysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEventLabelCacheKeysResponse
	GetStatusCode() *int32
	SetBody(v *ListEventLabelCacheKeysResponseBody) *ListEventLabelCacheKeysResponse
	GetBody() *ListEventLabelCacheKeysResponseBody
}

type ListEventLabelCacheKeysResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEventLabelCacheKeysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEventLabelCacheKeysResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEventLabelCacheKeysResponse) GoString() string {
	return s.String()
}

func (s *ListEventLabelCacheKeysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEventLabelCacheKeysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEventLabelCacheKeysResponse) GetBody() *ListEventLabelCacheKeysResponseBody {
	return s.Body
}

func (s *ListEventLabelCacheKeysResponse) SetHeaders(v map[string]*string) *ListEventLabelCacheKeysResponse {
	s.Headers = v
	return s
}

func (s *ListEventLabelCacheKeysResponse) SetStatusCode(v int32) *ListEventLabelCacheKeysResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEventLabelCacheKeysResponse) SetBody(v *ListEventLabelCacheKeysResponseBody) *ListEventLabelCacheKeysResponse {
	s.Body = v
	return s
}

func (s *ListEventLabelCacheKeysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
