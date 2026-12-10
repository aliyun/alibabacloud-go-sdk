// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteManagedCollectorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteManagedCollectorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteManagedCollectorResponse
	GetStatusCode() *int32
	SetBody(v *DeleteManagedCollectorResponseBody) *DeleteManagedCollectorResponse
	GetBody() *DeleteManagedCollectorResponseBody
}

type DeleteManagedCollectorResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteManagedCollectorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteManagedCollectorResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteManagedCollectorResponse) GoString() string {
	return s.String()
}

func (s *DeleteManagedCollectorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteManagedCollectorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteManagedCollectorResponse) GetBody() *DeleteManagedCollectorResponseBody {
	return s.Body
}

func (s *DeleteManagedCollectorResponse) SetHeaders(v map[string]*string) *DeleteManagedCollectorResponse {
	s.Headers = v
	return s
}

func (s *DeleteManagedCollectorResponse) SetStatusCode(v int32) *DeleteManagedCollectorResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteManagedCollectorResponse) SetBody(v *DeleteManagedCollectorResponseBody) *DeleteManagedCollectorResponse {
	s.Body = v
	return s
}

func (s *DeleteManagedCollectorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
