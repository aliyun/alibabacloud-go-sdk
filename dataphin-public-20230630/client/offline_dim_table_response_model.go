// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineDimTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OfflineDimTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OfflineDimTableResponse
	GetStatusCode() *int32
	SetBody(v *OfflineDimTableResponseBody) *OfflineDimTableResponse
	GetBody() *OfflineDimTableResponseBody
}

type OfflineDimTableResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OfflineDimTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OfflineDimTableResponse) String() string {
	return dara.Prettify(s)
}

func (s OfflineDimTableResponse) GoString() string {
	return s.String()
}

func (s *OfflineDimTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OfflineDimTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OfflineDimTableResponse) GetBody() *OfflineDimTableResponseBody {
	return s.Body
}

func (s *OfflineDimTableResponse) SetHeaders(v map[string]*string) *OfflineDimTableResponse {
	s.Headers = v
	return s
}

func (s *OfflineDimTableResponse) SetStatusCode(v int32) *OfflineDimTableResponse {
	s.StatusCode = &v
	return s
}

func (s *OfflineDimTableResponse) SetBody(v *OfflineDimTableResponseBody) *OfflineDimTableResponse {
	s.Body = v
	return s
}

func (s *OfflineDimTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
