// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineFactTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OfflineFactTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OfflineFactTableResponse
	GetStatusCode() *int32
	SetBody(v *OfflineFactTableResponseBody) *OfflineFactTableResponse
	GetBody() *OfflineFactTableResponseBody
}

type OfflineFactTableResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OfflineFactTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OfflineFactTableResponse) String() string {
	return dara.Prettify(s)
}

func (s OfflineFactTableResponse) GoString() string {
	return s.String()
}

func (s *OfflineFactTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OfflineFactTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OfflineFactTableResponse) GetBody() *OfflineFactTableResponseBody {
	return s.Body
}

func (s *OfflineFactTableResponse) SetHeaders(v map[string]*string) *OfflineFactTableResponse {
	s.Headers = v
	return s
}

func (s *OfflineFactTableResponse) SetStatusCode(v int32) *OfflineFactTableResponse {
	s.StatusCode = &v
	return s
}

func (s *OfflineFactTableResponse) SetBody(v *OfflineFactTableResponseBody) *OfflineFactTableResponse {
	s.Body = v
	return s
}

func (s *OfflineFactTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
