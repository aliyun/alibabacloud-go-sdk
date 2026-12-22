// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OfflineAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OfflineAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *OfflineAtomicIndexResponseBody) *OfflineAtomicIndexResponse
	GetBody() *OfflineAtomicIndexResponseBody
}

type OfflineAtomicIndexResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OfflineAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OfflineAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s OfflineAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *OfflineAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OfflineAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OfflineAtomicIndexResponse) GetBody() *OfflineAtomicIndexResponseBody {
	return s.Body
}

func (s *OfflineAtomicIndexResponse) SetHeaders(v map[string]*string) *OfflineAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *OfflineAtomicIndexResponse) SetStatusCode(v int32) *OfflineAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *OfflineAtomicIndexResponse) SetBody(v *OfflineAtomicIndexResponseBody) *OfflineAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *OfflineAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
