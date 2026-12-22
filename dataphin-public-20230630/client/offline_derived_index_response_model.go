// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineDerivedIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OfflineDerivedIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OfflineDerivedIndexResponse
	GetStatusCode() *int32
	SetBody(v *OfflineDerivedIndexResponseBody) *OfflineDerivedIndexResponse
	GetBody() *OfflineDerivedIndexResponseBody
}

type OfflineDerivedIndexResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OfflineDerivedIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OfflineDerivedIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s OfflineDerivedIndexResponse) GoString() string {
	return s.String()
}

func (s *OfflineDerivedIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OfflineDerivedIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OfflineDerivedIndexResponse) GetBody() *OfflineDerivedIndexResponseBody {
	return s.Body
}

func (s *OfflineDerivedIndexResponse) SetHeaders(v map[string]*string) *OfflineDerivedIndexResponse {
	s.Headers = v
	return s
}

func (s *OfflineDerivedIndexResponse) SetStatusCode(v int32) *OfflineDerivedIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *OfflineDerivedIndexResponse) SetBody(v *OfflineDerivedIndexResponseBody) *OfflineDerivedIndexResponse {
	s.Body = v
	return s
}

func (s *OfflineDerivedIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
